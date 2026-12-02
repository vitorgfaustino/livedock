package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"
)

type OriginValidator struct {
	allowed []*net.IPNet
	denied  []*net.IPNet
	resolve func(context.Context, string) ([]net.IP, error)
}

func NewOriginValidator(cidrs []string, denied ...string) (*OriginValidator, error) {
	v := &OriginValidator{resolve: resolveHost}
	for _, value := range cidrs {
		_, network, err := net.ParseCIDR(value)
		if err != nil {
			return nil, fmt.Errorf("invalid allowed origin CIDR %q: %w", value, err)
		}
		v.allowed = append(v.allowed, network)
	}
	for _, value := range denied {
		_, network, err := net.ParseCIDR(value)
		if err != nil {
			return nil, errors.New("invalid denied origin CIDR")
		}
		v.denied = append(v.denied, network)
	}
	return v, nil
}

// Validate accepts only rtsp:// URLs without userinfo. Private camera networks
// are allowed; loopback, link-local, multicast and other special-use addresses
// require an explicit administrator allowlist entry.
func (v *OriginValidator) Validate(ctx context.Context, raw string) (*url.URL, error) {
	if strings.TrimSpace(raw) != raw || raw == "" {
		return nil, errors.New("origin URL is empty or has surrounding whitespace")
	}
	for _, r := range raw {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return nil, errors.New("origin URL contains whitespace or control characters")
		}
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("origin URL is invalid")
	}
	if u.Scheme != "rtsp" {
		return nil, errors.New("origin scheme must be rtsp")
	}
	if u.Opaque != "" || u.User != nil {
		return nil, errors.New("origin URL must not contain userinfo")
	}
	if u.Hostname() == "" {
		return nil, errors.New("origin URL must contain a host")
	}
	if u.Fragment != "" {
		return nil, errors.New("origin URL must not contain a fragment")
	}
	if u.Path == "" || u.Path == "/" {
		return nil, errors.New("origin URL must contain a stream path")
	}
	if port := u.Port(); port != "" {
		if _, err := net.LookupPort("tcp", port); err != nil {
			return nil, errors.New("origin port is invalid")
		}
	}
	if _, err := v.Pin(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Pin returns a numeric destination for MediaMTX. All DNS answers must pass
// policy before any address is selected. The stored origin keeps its hostname.
func (v *OriginValidator) Pin(ctx context.Context, u *url.URL) (*url.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	ips, err := v.resolve(ctx, u.Hostname())
	if err != nil || len(ips) == 0 {
		return nil, errors.New("origin host cannot be resolved")
	}
	local, err := net.InterfaceAddrs()
	if err != nil {
		return nil, errors.New("cannot determine local origin addresses")
	}
	addresses := make([]string, 0, len(ips))
	for _, ip := range ips {
		for _, network := range v.denied {
			if network.Contains(ip) {
				return nil, errors.New("origin address is denied")
			}
		}
		if !v.explicitlyAllowed(ip) && (v.blocked(ip) || isLocalAddress(ip, local)) {
			return nil, errors.New("origin address is blocked; an explicit allowed CIDR is required")
		}
		addresses = append(addresses, ip.String())
	}
	sort.Strings(addresses)
	port := u.Port()
	if port == "" {
		port = "554"
	}
	pinned := *u
	pinned.Host = net.JoinHostPort(addresses[0], port)
	if u.Port() == "" && net.ParseIP(u.Hostname()) != nil {
		pinned.Host = u.Host
	}
	return &pinned, nil
}

func isLocalAddress(ip net.IP, addresses []net.Addr) bool {
	for _, address := range addresses {
		if network, ok := address.(*net.IPNet); ok && network.IP.Equal(ip) {
			return true
		}
	}
	return false
}

func resolveHost(ctx context.Context, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	out := make([]net.IP, 0, len(addresses))
	for _, address := range addresses {
		out = append(out, address.IP)
	}
	return out, nil
}

func (v *OriginValidator) explicitlyAllowed(ip net.IP) bool {
	for _, network := range v.allowed {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func (v *OriginValidator) blocked(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		switch {
		case v4[0] == 0:
			return true
		case v4[0] >= 240:
			return true
		case v4[0] == 255 && v4[1] == 255 && v4[2] == 255 && v4[3] == 255:
			return true
		}
		return false
	}
	// IPv6 special-purpose ranges not covered by the net.IP helpers.
	if ip.Equal(net.IPv6unspecified) {
		return true
	}
	if len(ip) == net.IPv6len && ip[0] == 0x20 && ip[1] == 0x01 && ip[2] == 0x0d && ip[3] == 0xb8 {
		return true // documentation prefix
	}
	return false
}

func SanitizeOrigin(u *url.URL) string {
	if u == nil {
		return ""
	}
	copy := *u
	copy.User = nil
	return copy.String()
}

func BuildSourceURL(u *url.URL, username, password string) string {
	copy := *u
	copy.User = nil
	if username != "" {
		if password == "" {
			copy.User = url.User(username)
		} else {
			copy.User = url.UserPassword(username, password)
		}
	}
	return copy.String()
}

func ValidateOriginCredential(value string, max int) error {
	if len(value) > max {
		return fmt.Errorf("credential exceeds %d bytes", max)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return errors.New("credential contains control characters")
		}
	}
	return nil
}
