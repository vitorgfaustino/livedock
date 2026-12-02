package watchdog

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

const (
	Unit             = "mediamtx.service"
	ServerUnit       = "livedock-server.service"
	WatchdogUnit     = "livedock-watchdog.service"
	ApplyPathUnit    = "livedock-watchdog-apply.path"
	defaultTolerance = 30 * time.Second
	minTolerance     = 15 * time.Second
	maxTolerance     = 10 * time.Minute
	DefaultInterval  = 2 * time.Second
	StatusStaleAfter = 10 * time.Second
	stateSchema      = 1
	statusSchema     = 1
)

type Config struct {
	DBPath       string
	StateDir     string
	RuntimeDir   string
	Tolerance    time.Duration
	Interval     time.Duration
	APIAddr      string
	AllowRootRun bool
}

func LoadConfig() (Config, error) {
	cfg := Config{
		DBPath:     env("LIVEDOCK_WATCHDOG_DB", "/var/lib/livedock/livedock.db"),
		StateDir:   env("LIVEDOCK_WATCHDOG_STATE_DIR", "/var/lib/livedock-watchdog"),
		RuntimeDir: env("LIVEDOCK_WATCHDOG_RUNTIME_DIR", "/run/livedock-watchdog"),
		APIAddr:    env("LIVEDOCK_WATCHDOG_API_ADDR", "127.0.0.1:9997"),
		Interval:   DefaultInterval,
	}
	var err error
	cfg.Tolerance, err = parseTolerance(env("LIVEDOCK_WATCHDOG_TOLERANCE", "30s"))
	if err != nil {
		return Config{}, err
	}
	for name, path := range map[string]string{"database": cfg.DBPath, "state": cfg.StateDir, "runtime": cfg.RuntimeDir} {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return Config{}, fmt.Errorf("LIVEDOCK_WATCHDOG_%s must be an absolute clean path", name)
		}
	}
	if host, port, err := net.SplitHostPort(cfg.APIAddr); err != nil || host == "" || port == "" {
		return Config{}, errors.New("LIVEDOCK_WATCHDOG_API_ADDR must be host:port")
	}
	return cfg, nil
}

func parseTolerance(value string) (time.Duration, error) {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, errors.New("LIVEDOCK_WATCHDOG_TOLERANCE must be a duration")
	}
	if duration < minTolerance || duration > maxTolerance {
		return 0, fmt.Errorf("LIVEDOCK_WATCHDOG_TOLERANCE must be between %s and %s", minTolerance, maxTolerance)
	}
	return duration, nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func (c Config) StatusPath() string    { return filepath.Join(c.RuntimeDir, "status.json") }
func (c Config) StatePath() string     { return filepath.Join(c.StateDir, "state.json") }
func (c Config) InstalledPath() string { return filepath.Join(c.StateDir, "installed") }
func (c Config) MarkerPath() string    { return filepath.Join(c.StateDir, "containment") }
func (c Config) RequestPath() string   { return filepath.Join(c.RuntimeDir, "stop-request") }
func (c Config) ResultPath() string    { return filepath.Join(c.RuntimeDir, "stop-result") }

func (c Config) interval() time.Duration {
	if c.Interval >= time.Second && c.Interval <= 30*time.Second {
		return c.Interval
	}
	return DefaultInterval
}
