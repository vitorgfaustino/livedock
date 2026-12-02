package watchdog

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

func runSystemctl(ctx context.Context, args ...string) error {
	path, err := checkedRootBinary("/usr/bin/systemctl")
	if err != nil {
		return err
	}
	command := exec.CommandContext(ctx, path, args...)
	command.Env = []string{"PATH=/usr/bin:/bin", "LANG=C"}
	return command.Run()
}

func serviceActive(ctx context.Context, unit string) (bool, error) {
	path, err := checkedRootBinary("/usr/bin/systemctl")
	if err != nil {
		return false, err
	}
	command := exec.CommandContext(ctx, path, "show", "-p", "ActiveState", "--value", unit)
	output, err := command.CombinedOutput()
	state := strings.TrimSpace(string(output))
	if err != nil {
		return false, errors.New("systemctl show failed")
	}
	switch state {
	case "active", "activating", "reloading":
		return true, nil
	case "inactive", "failed", "unknown", "deactivating":
		return false, nil
	default:
		return false, errors.New("systemctl returned an unknown state")
	}
}

func waitService(ctx context.Context, ops resumeOps, unit string, want bool, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		active, err := ops.Active(ctx, unit)
		if err == nil && active == want {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return errors.New("systemd service state did not settle")
}
