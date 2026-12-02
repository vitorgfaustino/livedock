package watchdog

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/livedock/livedock/server/internal/database"
)

type resumeOps interface {
	Active(context.Context, string) (bool, error)
	Start(context.Context, string) error
	Stop(context.Context, string) error
	ServerHealth(context.Context) error
	ControlAPI(context.Context, string, time.Duration) error
}

type localResumeOps struct{}

func (localResumeOps) Active(ctx context.Context, unit string) (bool, error) {
	return serviceActive(ctx, unit)
}
func (localResumeOps) Start(ctx context.Context, unit string) error {
	return runSystemctl(ctx, "start", unit)
}
func (localResumeOps) Stop(ctx context.Context, unit string) error {
	return runSystemctl(ctx, "stop", unit)
}
func (localResumeOps) ServerHealth(ctx context.Context) error { return serverHealth(ctx) }
func (localResumeOps) ControlAPI(ctx context.Context, address string, timeout time.Duration) error {
	return waitControlAPI(ctx, address, timeout)
}

func Resume(ctx context.Context, cfg Config, confirm bool, recoverState bool, reason string, out io.Writer) error {
	if os.Geteuid() != 0 {
		return errors.New("manual resume requires root")
	}
	if !confirm {
		return errors.New("manual resume requires --confirm")
	}
	if _, err := cfg.ReadInstallMarker(); err != nil {
		return err
	}
	hostID, err := hostIdentity()
	if err != nil {
		return err
	}
	if active, err := (localResumeOps{}).Active(ctx, WatchdogUnit); err != nil {
		return err
	} else if active {
		return errors.New("stop livedock-watchdog.service before manual resume")
	}
	state, stateErr := cfg.LoadState(hostID, cfg.Tolerance)
	if stateErr != nil && !recoverState {
		return fmt.Errorf("state is unusable; use --recover only after manual verification: %w", stateErr)
	}
	marker := cfg.MarkerExists()
	if marker {
		if _, err := cfg.LoadLock(hostID); err != nil {
			return fmt.Errorf("privileged containment lock is invalid: %w", err)
		}
	}
	if stateErr == nil && state.Mode == "clear" && !marker && !recoverState {
		return errors.New("media is not contained")
	}
	if stateErr == nil && state.HostID != hostID {
		return errors.New("state belongs to another host")
	}
	if active, err := (localResumeOps{}).Active(ctx, ServerUnit); err != nil {
		return err
	} else if !active {
		return errors.New("livedock-server.service is not active")
	}
	return resumeWith(ctx, cfg, func() (Reader, func(), error) {
		reader, err := OpenReader(ctx, cfg)
		if err != nil {
			return nil, func() {}, fmt.Errorf("open authorization database: %w", err)
		}
		if err := reader.Check(ctx); err != nil {
			reader.Close()
			return nil, func() {}, err
		}
		return reader, func() { reader.Close() }, nil
	}, localResumeOps{}, hostID, confirm, recoverState, reason, out)
}

func resumeWith(ctx context.Context, cfg Config, open func() (Reader, func(), error), ops resumeOps,
	hostID string, confirm bool, recoverState bool, reason string, out io.Writer) error {
	if err := ops.ServerHealth(ctx); err != nil {
		return err
	}
	reader, closeReader, err := open()
	if err != nil {
		return err
	}
	defer closeReader()
	// A stopped MediaMTX guarantees that no pre-containment transport is
	// still delivering media. Starting it cannot restore a revoked credential:
	// every new read is checked against the current authorization database.
	if active, err := ops.Active(ctx, Unit); err != nil {
		return err
	} else if active {
		if err := stopAndWait(ctx, ops, 10*time.Second); err != nil {
			return err
		}
	}
	state := PersistentState{
		Schema: stateSchema, HostID: hostID, Mode: "clear",
		ToleranceSeconds: int(cfg.Tolerance / time.Second),
	}
	if err := cfg.SaveState(state); err != nil {
		return fmt.Errorf("persist clear state: %w", err)
	}
	if err := cfg.RemoveLock(); err != nil {
		return fmt.Errorf("remove containment lock: %w", err)
	}
	if err := ops.Start(ctx, Unit); err != nil {
		return recontain(ctx, cfg, ops, hostID, "media_start_failed", err)
	}
	if err := waitService(ctx, ops, Unit, true, 10*time.Second); err != nil {
		return recontain(ctx, cfg, ops, hostID, "media_start_unconfirmed", err)
	}
	if err := ops.ControlAPI(ctx, cfg.APIAddr, 10*time.Second); err != nil {
		return recontain(ctx, cfg, ops, hostID, "control_api_unavailable", err)
	}
	if err := waitCountsZero(ctx, reader, 60*time.Second); err != nil {
		return recontain(ctx, cfg, ops, hostID, "revocations_not_confirmed", err)
	}
	if err := ops.Start(ctx, WatchdogUnit); err != nil {
		return recontain(ctx, cfg, ops, hostID, "watchdog_start_failed", err)
	}
	if err := waitService(ctx, ops, WatchdogUnit, true, 10*time.Second); err != nil {
		return recontain(ctx, cfg, ops, hostID, "watchdog_start_unconfirmed", err)
	}
	if err := ops.Start(ctx, ApplyPathUnit); err != nil {
		return recontain(ctx, cfg, ops, hostID, "apply_path_start_failed", err)
	}
	if err := waitService(ctx, ops, ApplyPathUnit, true, 10*time.Second); err != nil {
		return recontain(ctx, cfg, ops, hostID, "apply_path_unconfirmed", err)
	}
	if err := waitStatusClear(ctx, cfg, 10*time.Second); err != nil {
		return recontain(ctx, cfg, ops, hostID, "watchdog_status_not_clear", err)
	}
	slog.Info("manual media resume completed", "reason", reason)
	fmt.Fprintf(out, "Media resumed. Verify authorized playback and refusal of a revoked identity.\n")
	return nil
}

func stopAndWait(ctx context.Context, ops resumeOps, timeout time.Duration) error {
	if err := ops.Stop(ctx, Unit); err != nil {
		return fmt.Errorf("stop media: %w", err)
	}
	return waitService(ctx, ops, Unit, false, timeout)
}

func recontain(ctx context.Context, cfg Config, ops resumeOps, hostID, reason string, cause error) error {
	slog.Error("manual media resume failed; returning to containment", "reason", reason)
	stopErr := stopAndWait(ctx, ops, 10*time.Second)
	state := PersistentState{
		Schema: stateSchema, HostID: hostID, Mode: "contained",
		ToleranceSeconds: int(cfg.Tolerance / time.Second), Reason: reason,
		ContainmentSince: time.Now().UTC(), StopConfirmed: stopErr == nil,
	}
	lock := ContainmentLock{HostID: hostID, Since: state.ContainmentSince, StopConfirmed: stopErr == nil}
	lockErr := cfg.WriteLock(lock)
	markerErr := cfg.WriteMarkerSince(lock.Since)
	stateErr := cfg.SaveState(state)
	if stateErr != nil || lockErr != nil || markerErr != nil {
		return fmt.Errorf("resume failed and containment persistence also failed: %v; state=%v; lock=%v; marker=%v", cause, stateErr, lockErr, markerErr)
	}
	if stopErr != nil {
		return fmt.Errorf("resume failed and media stop was not confirmed: %v; %v", cause, stopErr)
	}
	return fmt.Errorf("resume failed; media remains contained: %w", cause)
}

func serverHealth(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080/healthz", nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("Server health check: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Server health check returned HTTP %d", response.StatusCode)
	}
	return nil
}

func waitControlAPI(ctx context.Context, address string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 500*time.Millisecond)
		if err == nil {
			connection.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return errors.New("Control API did not accept a loopback connection")
}

func waitStatusClear(ctx context.Context, cfg Config, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		status, err := cfg.LoadStatus()
		if err == nil && status.Mode == "clear" && !status.Stale(time.Now()) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return errors.New("watchdog did not publish a recent clear status")
}

func waitCountsZero(ctx context.Context, reader Reader, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last database.MediaRevocationCounts
	for time.Now().Before(deadline) {
		queryCtx, cancel := context.WithTimeout(ctx, time.Second)
		counts, err := reader.Counts(queryCtx)
		cancel()
		if err == nil {
			last = counts
			if counts.Total == 0 {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("pending revocation scopes remain (critical=%d routine=%d)", last.Critical, last.Routine)
}
