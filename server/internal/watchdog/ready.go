package watchdog

import (
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func WaitReady(ctx context.Context, cfg Config, mode string) error {
	host, err := HostID()
	if err != nil {
		return err
	}
	binary, err := checkedRootBinary("/usr/bin/systemctl")
	if err != nil {
		return err
	}
	for {
		command := exec.CommandContext(ctx, binary, "show", "--property=MainPID", "--value", WatchdogUnit)
		command.Env = []string{"PATH=/usr/bin:/bin", "LANG=C"}
		out, pidErr := command.Output()
		pid, _ := strconv.Atoi(strings.TrimSpace(string(out)))
		s, statusErr := cfg.LoadStatus()
		if pidErr == nil && pid > 0 && statusErr == nil && readyStatus(s, pid, host, mode, time.Now()) &&
			runSystemctl(ctx, "is-active", "--quiet", ApplyPathUnit) == nil && serverHealth(ctx) == nil {
			if mode == "clear" {
				if err := GuardStart(cfg); err == nil {
					return nil
				}
			} else if cfg.MarkerExists() {
				lock, err := cfg.LoadLock(host)
				if err == nil && lock.StopConfirmed {
					return nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return errors.New("Server, watchdog and apply path did not reach the required state")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func readyStatus(s Status, pid int, host, mode string, now time.Time) bool {
	if s.PID != pid || s.HostID != host || s.Mode != mode || !s.StateValid || s.Stale(now) || s.LastError != "" {
		return false
	}
	if mode == "clear" {
		return !s.LockPresent && !s.ManualResume
	}
	return s.LockPresent && s.LockValid && s.StopConfirmed && s.ManualResume
}
