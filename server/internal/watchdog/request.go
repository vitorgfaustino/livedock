package watchdog

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	requestSchema = 1
	maxRequest    = 4096
)

type stopRequest struct {
	Schema int    `json:"schema"`
	ID     string `json:"id"`
	Action string `json:"action"`
	Unit   string `json:"unit"`
}

type stopResult struct {
	Schema        int    `json:"schema"`
	ID            string `json:"id"`
	Status        string `json:"status"`
	LockWritten   bool   `json:"lock_written"`
	MarkerWritten bool   `json:"marker_written"`
	StopConfirmed bool   `json:"stop_confirmed"`
}

func newRequestID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func validRequestID(value string) bool {
	if len(value) != 32 {
		return false
	}
	for _, r := range value {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

type Commander interface {
	Stop(context.Context) error
	Active(context.Context) (bool, error)
}

type LocalCommander struct {
	Config Config
}

func (c LocalCommander) Stop(ctx context.Context) error {
	id, err := newRequestID()
	if err != nil {
		return err
	}
	request := stopRequest{Schema: requestSchema, ID: id, Action: "stop", Unit: Unit}
	if err := writeJSONAtomic(c.Config.RequestPath(), request, 0o644); err != nil {
		return err
	}
	defer os.Remove(c.Config.RequestPath())
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		var result stopResult
		if err := readJSONFile(c.Config.ResultPath(), &result, maxRequest); err == nil {
			if result.Schema == requestSchema && result.ID == id {
				_ = os.Remove(c.Config.ResultPath())
				if result.Status == "ok" {
					return nil
				}
				return errors.New("privileged stop helper reported failure")
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return errors.New("privileged stop helper did not answer")
		case <-ticker.C:
		}
	}
}

func (c LocalCommander) Active(ctx context.Context) (bool, error) {
	path, err := checkedRootBinary("/usr/bin/systemctl")
	if err != nil {
		return false, err
	}
	command := exec.CommandContext(ctx, path, "show", "-p", "ActiveState", "--value", Unit)
	output, err := command.CombinedOutput()
	state := strings.TrimSpace(string(output))
	if err != nil {
		return false, fmt.Errorf("systemctl show failed: %w", err)
	}
	switch state {
	case "active", "activating", "reloading":
		return true, nil
	case "inactive", "failed", "unknown", "deactivating":
		return false, nil
	default:
		return false, fmt.Errorf("systemctl returned an unknown state")
	}
}

func checkedRootBinary(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("systemctl is not a regular file")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != 0 || info.Mode().Perm()&0o022 != 0 {
		return "", errors.New("systemctl owner or mode is unsafe")
	}
	return path, nil
}

// ApplyStopRequest is the privileged, one-shot helper. It accepts only the
// fixed stop request for the installed MediaMTX unit and never executes a
// command provided by a request.
func ApplyStopRequest(cfg Config) error {
	if os.Geteuid() != 0 {
		return errors.New("stop helper must run as root")
	}
	request, err := readStopRequest(cfg.RequestPath())
	if err != nil {
		return err
	}
	_ = os.Remove(cfg.RequestPath())
	hostID, hostErr := hostIdentity()
	lock := ContainmentLock{HostID: hostID, Since: time.Now().UTC(), RequestID: request.ID}
	lockErr := errors.New("host identity unavailable")
	if hostErr == nil {
		lockErr = cfg.WriteLock(lock)
	}
	markerErr := cfg.WriteMarkerSince(lock.Since)
	status := "failed"
	stopConfirmed := false
	path, pathErr := checkedRootBinary("/usr/bin/systemctl")
	if pathErr == nil {
		command := exec.Command(path, "stop", Unit)
		command.Env = []string{"PATH=/usr/bin:/bin", "LANG=C"}
		if err := command.Run(); err == nil {
			state, stateErr := serviceActive(context.Background(), Unit)
			if stateErr == nil && !state {
				status = "ok"
				stopConfirmed = true
			}
		}
	}
	if stopConfirmed {
		lock.StopConfirmed = true
		lockErr = errors.Join(lockErr, cfg.WriteLock(lock))
	}
	result := stopResult{Schema: requestSchema, ID: request.ID, Status: status,
		LockWritten: lockErr == nil, MarkerWritten: markerErr == nil, StopConfirmed: stopConfirmed}
	if err := writeJSONAtomic(cfg.ResultPath(), result, 0o644); err != nil {
		return err
	}
	if status != "ok" || !result.LockWritten || !result.MarkerWritten {
		return errors.New("containment lock or MediaMTX stop was not confirmed")
	}
	return nil
}

func readStopRequest(path string) (stopRequest, error) {
	var request stopRequest
	if err := readJSONFile(path, &request, maxRequest); err != nil {
		return stopRequest{}, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return stopRequest{}, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return stopRequest{}, errors.New("request ownership is unavailable")
	}
	uid, _, err := lookupServiceUser()
	if err != nil || int(stat.Uid) != uid {
		return stopRequest{}, errors.New("request owner is not the watchdog account")
	}
	if err := validateStopRequest(request); err != nil {
		return stopRequest{}, err
	}
	return request, nil
}

func validateStopRequest(request stopRequest) error {
	if request.Schema != requestSchema || request.Action != "stop" || request.Unit != Unit ||
		!validRequestID(request.ID) {
		return errors.New("request is not an approved stop operation")
	}
	return nil
}

func requestPathForTest(dir string) string {
	return filepath.Join(dir, "stop-request")
}

func resultPathForTest(dir string) string {
	return filepath.Join(dir, "stop-result")
}
