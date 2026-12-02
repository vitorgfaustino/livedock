package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/releaseauth"
	"golang.org/x/term"
)

const githubAPI = "https://api.github.com/repos/" + releaseauth.PublicRepository

var bearerToken = regexp.MustCompile(`^[A-Za-z0-9._~+/-]+=*$`)

func downloadRelease(ctx context.Context, opts options, kit bootstrap, dst string) error {
	base := githubAPI
	if opts.mirror != "" {
		u, err := url.Parse(opts.mirror)
		if err != nil || !validHTTPS(u) || u.RawQuery != "" || u.ForceQuery ||
			u.RawPath != "" || strings.ContainsAny(u.Path, "\\%?#") {
			return errors.New("--mirror requires an HTTPS directory without credentials, query or fragment")
		}
		base = u.String()
	}
	pin, err := os.ReadFile(kit.pin)
	if err != nil {
		return err
	}
	trust := releaseauth.VerifyOptions{
		TrustedKeysDir: filepath.Dir(kit.key), RevokedKeysFile: kit.revoked,
		ExpectedKeySHA256: strings.ToLower(strings.TrimSpace(string(pin))),
	}
	roots := x509.NewCertPool()
	ca, err := os.ReadFile("/etc/ssl/certs/ca-certificates.crt")
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		return errors.New("system CA bundle unavailable; install the ca-certificates package")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DisableCompression = true
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots}
	defer transport.CloseIdleConnections()
	source := assetSource{
		client: &http.Client{Transport: transport, Timeout: 10 * time.Minute,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		base: base, github: opts.mirror == "",
	}
	if opts.private {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return errors.New("--private requires an interactive terminal")
		}
		fmt.Fprint(os.Stderr, "Read-only download token: ")
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		defer clear(value)
		if err != nil || len(value) > 4096 || !bearerToken.Match(value) {
			return errors.New("could not read a valid bearer token")
		}
		source.token = string(value)
	}
	if source.github {
		if err := source.selectRelease(ctx, opts.release); err != nil {
			return err
		}
	}
	fmt.Printf("REQUESTED=%s SOURCE=HTTPS ARCH=%s\n", opts.release, runtime.GOARCH)
	return releaseauth.FetchNative(dst, runtime.GOARCH, opts.release, trust,
		func(name string) (io.ReadCloser, error) { return source.openAsset(ctx, name) })
}

type assetSource struct {
	client *http.Client
	base   string
	github bool
	token  string
	assets map[string]int64
}

func (source *assetSource) selectRelease(ctx context.Context, version string) error {
	tag := "v" + version
	endpoint, err := url.JoinPath(source.base, "releases", "tags", tag)
	if err != nil {
		return errors.New("invalid release endpoint")
	}
	resp, err := source.request(ctx, endpoint, "application/vnd.github+json", source.token)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("requested release is unavailable (HTTP %d)", resp.StatusCode)
	}
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return errors.New("incomplete or oversized release metadata")
	}
	var release struct {
		Tag    string `json:"tag_name"`
		Draft  *bool  `json:"draft"`
		Assets []struct {
			ID    int64  `json:"id"`
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &release); err != nil || release.Tag != tag || release.Draft == nil || *release.Draft {
		return errors.New("expected a published release for the requested tag")
	}
	source.assets = make(map[string]int64)
	for _, asset := range release.Assets {
		if asset.ID <= 0 || asset.Name == "" || asset.State != "uploaded" {
			continue
		}
		if _, exists := source.assets[asset.Name]; exists {
			return errors.New("duplicate asset in release metadata")
		}
		source.assets[asset.Name] = asset.ID
	}
	return nil
}

func (source *assetSource) openAsset(ctx context.Context, name string) (io.ReadCloser, error) {
	if name == "." || name == ".." || strings.ContainsAny(name, "/\\%?#\r\n") {
		return nil, errors.New("invalid release asset name")
	}
	parts := []string{name}
	if source.github {
		id, exists := source.assets[name]
		if !exists {
			return nil, errors.New("required asset is missing from the published release")
		}
		parts = []string{"releases", "assets", strconv.FormatInt(id, 10)}
	}
	endpoint, err := url.JoinPath(source.base, parts...)
	if err != nil {
		return nil, errors.New("invalid asset endpoint")
	}
	resp, err := source.request(ctx, endpoint, "application/octet-stream", source.token)
	if err != nil {
		return nil, err
	}
	if source.github && resp.StatusCode == http.StatusFound {
		location, err := resp.Location()
		resp.Body.Close()
		if err != nil || !githubAssetRedirect(location) {
			return nil, errors.New("unexpected GitHub asset redirect")
		}
		resp, err = source.request(ctx, location.String(), "application/octet-stream", "")
		if err != nil {
			return nil, err
		}
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Encoding") != "" {
		resp.Body.Close()
		return nil, fmt.Errorf("asset request failed (HTTP %d or unexpected content encoding)", resp.StatusCode)
	}
	return resp.Body, nil
}

func validHTTPS(u *url.URL) bool {
	return u != nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == "" && u.Opaque == ""
}

func githubAssetRedirect(u *url.URL) bool {
	return validHTTPS(u) && (u.Port() == "" || u.Port() == "443") &&
		(u.Hostname() == "release-assets.githubusercontent.com" || u.Hostname() == "objects.githubusercontent.com")
}

func (source *assetSource) request(ctx context.Context, endpoint, accept, token string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil || !validHTTPS(req.URL) {
		return nil, errors.New("invalid HTTPS request")
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "livedock-install")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := source.client.Do(req)
	if err != nil {
		// HTTP errors can contain an asset's temporary signed CDN URL.
		return nil, errors.New("HTTPS request failed or was interrupted")
	}
	return resp, nil
}
