package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is loaded from environment variables. Secrets are never logged.
type Config struct {
	ListenAddr          string
	DatabasePath        string
	MasterKeyPath       string
	PublicRTSPBase      string
	MediaMTXAPIURL      string
	MediaMTXAPIUser     string
	MediaMTXAPIPass     string
	MediaMTXHLSURL      string
	MediaMTXWHEPURL     string
	SecureCookies       bool
	SessionTTL          time.Duration
	AuthExpire          time.Duration
	PlaybackGrantTTL    time.Duration
	PlaybackSessionTTL  time.Duration
	DeviceAccessTTL     time.Duration
	DeviceRefreshTTL    time.Duration
	DevicePlaybackTTL   time.Duration
	AllowedOriginCIDRs  []string
	DeniedOriginCIDRs   []string
	TrustedProxies      []string
	LogFile             string
	MediaMTXLogFile     string
	UpdatesDir          string
	WatchdogStatus      string
	AndroidPackage      string
	UpdateMaxBytes      int64
	UpdateMaxTotalBytes int64
	UpdateConcurrency   int
	Version             string
}

func Load(version string) (Config, error) {
	c := Config{
		ListenAddr:         env("LIVEDOCK_LISTEN", "127.0.0.1:8080"),
		DatabasePath:       env("LIVEDOCK_DB", "/var/lib/livedock/livedock.db"),
		MasterKeyPath:      env("LIVEDOCK_MASTER_KEY", "/etc/livedock/master.key"),
		PublicRTSPBase:     strings.TrimRight(env("LIVEDOCK_PUBLIC_RTSP_BASE", "rtsp://127.0.0.1:8554"), "/"),
		MediaMTXAPIURL:     strings.TrimRight(env("LIVEDOCK_MEDIAMTX_API", "http://127.0.0.1:9997"), "/"),
		MediaMTXAPIUser:    env("LIVEDOCK_MEDIAMTX_USER", "livedock-server"),
		MediaMTXAPIPass:    os.Getenv("LIVEDOCK_MEDIAMTX_PASSWORD"),
		MediaMTXHLSURL:     strings.TrimRight(env("LIVEDOCK_MEDIAMTX_HLS", "http://127.0.0.1:8888"), "/"),
		MediaMTXWHEPURL:    strings.TrimRight(env("LIVEDOCK_MEDIAMTX_WHEP", "http://127.0.0.1:8889"), "/"),
		AllowedOriginCIDRs: splitCSV(os.Getenv("LIVEDOCK_ORIGIN_ALLOWED_CIDRS")),
		DeniedOriginCIDRs:  splitCSV(os.Getenv("LIVEDOCK_ORIGIN_DENIED_CIDRS")),
		TrustedProxies:     splitCSV(os.Getenv("LIVEDOCK_TRUSTED_PROXIES")),
		LogFile:            env("LIVEDOCK_LOG_FILE", "/var/log/livedock/livedock-server.log"),
		MediaMTXLogFile:    env("LIVEDOCK_MEDIAMTX_LOG_FILE", "/var/log/mediamtx/mediamtx.log"),
		UpdatesDir:         env("LIVEDOCK_UPDATES_DIR", "/var/lib/livedock/updates"),
		WatchdogStatus:     env("LIVEDOCK_WATCHDOG_STATUS", "/run/livedock-watchdog/status.json"),
		AndroidPackage:     env("LIVEDOCK_ANDROID_PACKAGE", "app.livedock.android"),
		Version:            version,
	}
	var err error
	c.SecureCookies, err = envBool("LIVEDOCK_SECURE_COOKIES", false)
	if err != nil {
		return c, err
	}
	c.SessionTTL, err = envDuration("LIVEDOCK_SESSION_TTL", 12*time.Hour)
	if err != nil {
		return c, err
	}
	c.AuthExpire, err = envDuration("LIVEDOCK_AUTH_EXPIRE", 30*time.Minute)
	if err != nil {
		return c, err
	}
	c.PlaybackGrantTTL, err = envDuration("LIVEDOCK_PLAYBACK_GRANT_TTL", 2*time.Minute)
	if err != nil {
		return c, err
	}
	c.PlaybackSessionTTL, err = envDuration("LIVEDOCK_PLAYBACK_SESSION_TTL", 5*time.Minute)
	if err != nil {
		return c, err
	}
	c.DeviceAccessTTL, err = envDuration("LIVEDOCK_DEVICE_ACCESS_TTL", 30*time.Minute)
	if err != nil {
		return c, err
	}
	c.DeviceRefreshTTL, err = envDuration("LIVEDOCK_DEVICE_REFRESH_TTL", 30*24*time.Hour)
	if err != nil {
		return c, err
	}
	c.DevicePlaybackTTL, err = envDuration("LIVEDOCK_DEVICE_PLAYBACK_TTL", 30*24*time.Hour)
	if err != nil {
		return c, err
	}
	c.UpdateMaxBytes, err = envBytes("LIVEDOCK_UPDATE_MAX_BYTES", 128<<20)
	if err != nil {
		return c, err
	}
	c.UpdateMaxTotalBytes, err = envBytes("LIVEDOCK_UPDATES_MAX_TOTAL_BYTES", 2<<30)
	if err != nil {
		return c, err
	}
	c.UpdateConcurrency, err = envInt("LIVEDOCK_UPDATE_CONCURRENCY", 2)
	if err != nil {
		return c, err
	}
	if c.MediaMTXAPIPass == "" {
		return c, errors.New("LIVEDOCK_MEDIAMTX_PASSWORD is required")
	}
	for name, rawURL := range map[string]string{
		"LIVEDOCK_MEDIAMTX_API":  c.MediaMTXAPIURL,
		"LIVEDOCK_MEDIAMTX_HLS":  c.MediaMTXHLSURL,
		"LIVEDOCK_MEDIAMTX_WHEP": c.MediaMTXWHEPURL,
	} {
		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.Hostname() == "" || parsed.User != nil || parsed.ForceQuery ||
			parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "" {
			return c, fmt.Errorf("invalid %s URL", name)
		}
	}
	host, _, err := net.SplitHostPort(c.ListenAddr)
	if err != nil {
		return c, fmt.Errorf("invalid LIVEDOCK_LISTEN: %w", err)
	}
	if !isLoopbackHost(host) && !c.SecureCookies {
		return c, errors.New("non-loopback LIVEDOCK_LISTEN requires LIVEDOCK_SECURE_COOKIES=true behind HTTPS")
	}
	if c.SessionTTL <= 0 || c.AuthExpire < 0 {
		return c, errors.New("session/auth durations must be positive")
	}
	if c.PlaybackGrantTTL < 15*time.Second || c.PlaybackGrantTTL > 15*time.Minute {
		return c, errors.New("LIVEDOCK_PLAYBACK_GRANT_TTL must be between 15s and 15m")
	}
	if c.PlaybackSessionTTL < 30*time.Second || c.PlaybackSessionTTL > 30*time.Minute {
		return c, errors.New("LIVEDOCK_PLAYBACK_SESSION_TTL must be between 30s and 30m")
	}
	if c.DeviceAccessTTL < 5*time.Minute || c.DeviceAccessTTL > 24*time.Hour {
		return c, errors.New("LIVEDOCK_DEVICE_ACCESS_TTL must be between 5m and 24h")
	}
	if c.DeviceRefreshTTL < time.Hour || c.DeviceRefreshTTL > 90*24*time.Hour {
		return c, errors.New("LIVEDOCK_DEVICE_REFRESH_TTL must be between 1h and 2160h")
	}
	if c.DevicePlaybackTTL < time.Hour || c.DevicePlaybackTTL > 90*24*time.Hour {
		return c, errors.New("LIVEDOCK_DEVICE_PLAYBACK_TTL must be between 1h and 2160h")
	}
	if c.DeviceRefreshTTL < c.DeviceAccessTTL {
		return c, errors.New("LIVEDOCK_DEVICE_REFRESH_TTL must not be shorter than LIVEDOCK_DEVICE_ACCESS_TTL")
	}
	if c.UpdatesDir == "" || !filepath.IsAbs(c.UpdatesDir) {
		return c, errors.New("LIVEDOCK_UPDATES_DIR must be an absolute path")
	}
	if c.AndroidPackage == "" || len(c.AndroidPackage) > 255 {
		return c, errors.New("LIVEDOCK_ANDROID_PACKAGE must be a non-empty package name")
	}
	if c.UpdateMaxBytes < 1<<20 || c.UpdateMaxBytes > 1<<30 {
		return c, errors.New("LIVEDOCK_UPDATE_MAX_BYTES must be between 1 MiB and 1 GiB")
	}
	if c.UpdateMaxTotalBytes < 128<<20 || c.UpdateMaxTotalBytes > 1<<40 {
		return c, errors.New("LIVEDOCK_UPDATES_MAX_TOTAL_BYTES must be between 128 MiB and 1 TiB")
	}
	if c.UpdateMaxTotalBytes < c.UpdateMaxBytes {
		return c, errors.New("LIVEDOCK_UPDATES_MAX_TOTAL_BYTES must not be smaller than LIVEDOCK_UPDATE_MAX_BYTES")
	}
	if c.UpdateConcurrency < 1 || c.UpdateConcurrency > 4 {
		return c, errors.New("LIVEDOCK_UPDATE_CONCURRENCY must be between 1 and 4")
	}
	return c, nil
}

func (c Config) Redacted() string {
	return fmt.Sprintf("listen=%s db=%s updates=%s android_package=%s mediamtx=%s hls=%s whep=%s secure_cookies=%t",
		c.ListenAddr, c.DatabasePath, c.UpdatesDir, c.AndroidPackage, c.MediaMTXAPIURL, c.MediaMTXHLSURL, c.MediaMTXWHEPURL, c.SecureCookies)
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

func envInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

func envBytes(key string, fallback int64) (int64, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

func splitCSV(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
