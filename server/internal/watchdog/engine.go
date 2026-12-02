package watchdog

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/livedock/livedock/server/internal/database"
)

type Reader interface {
	Counts(context.Context) (database.MediaRevocationCounts, error)
}

type Engine struct {
	cfg       Config
	state     PersistentState
	hostID    string
	reader    Reader
	commander Commander
	logger    *slog.Logger
	now       func() time.Time

	lastTick       time.Time
	effective      time.Duration
	effectiveSince time.Time
	lastReadOK     time.Time
	lastStopTry    time.Time
	lastStateSave  time.Time
	lastError      string
	stateValid     bool
	stopConfirmed  bool
	startupDBError error
	lastCritical   int
	lastRoutine    int
	lastOldest     time.Time
}

type Options struct {
	Config         Config
	State          PersistentState
	HostID         string
	Reader         Reader
	Commander      Commander
	Logger         *slog.Logger
	Now            func() time.Time
	StartupDBError error
}

func NewEngine(options Options) *Engine {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Logger == nil {
		options.Logger = slog.Default()
	}
	return &Engine{
		cfg: options.Config, state: options.State, hostID: options.HostID,
		reader: options.Reader, commander: options.Commander, logger: options.Logger, now: options.Now,
		stateValid:     options.State.Schema == stateSchema && options.State.HostID == options.HostID,
		startupDBError: options.StartupDBError,
	}
}

func (e *Engine) Run(ctx context.Context) error {
	if err := ensureRuntime(e.cfg); err != nil {
		return err
	}
	if e.cfg.AllowRootRun == false && os.Geteuid() == 0 {
		return errors.New("run the watchdog as the dedicated service account")
	}
	if !e.cfg.Installed() {
		return ErrNotInstalled
	}
	if err := e.initialState(); err != nil {
		e.lastError = "state_invalid"
		e.stateValid = false
		_ = e.contain(ctx, "state_invalid", time.Time{})
	}
	if e.startupDBError != nil {
		e.lastError = "database_unavailable"
		if err := e.contain(ctx, "database_unavailable", time.Time{}); err != nil {
			e.logger.Error("watchdog could not contain after a database startup failure", "error", err)
		}
	}
	ticker := time.NewTicker(e.cfg.interval())
	defer ticker.Stop()
	for {
		if err := e.step(ctx); err != nil {
			e.logger.Warn("watchdog evaluation incomplete", "error", err)
		}
		select {
		case <-ctx.Done():
			_ = os.Remove(e.cfg.StatusPath())
			return nil
		case <-ticker.C:
		}
	}
}

func (e *Engine) initialState() error {
	if e.hostID == "" {
		hostID, err := hostIdentity()
		if err != nil {
			return err
		}
		e.hostID = hostID
	}
	state, err := e.cfg.LoadState(e.hostID, e.cfg.Tolerance)
	if err != nil {
		return err
	}
	e.state = state
	e.stateValid = true
	e.stopConfirmed = state.StopConfirmed
	if e.cfg.MarkerExists() {
		lock, lockErr := e.cfg.LoadLock(e.hostID)
		if lockErr == nil {
			e.stopConfirmed = lock.StopConfirmed
		}
		if state.Mode != "contained" || lockErr != nil {
			e.state.Mode = "contained"
			e.state.Reason = "recovered_lock"
			if lockErr == nil {
				e.state.ContainmentSince = lock.Since
			} else {
				e.state.ContainmentSince = time.Now().UTC()
			}
			e.state.StopConfirmed = lockErr == nil && lock.StopConfirmed
			_ = e.cfg.SaveState(e.state)
		}
	}
	if !state.EffectiveOldest.IsZero() || !state.TriggerOldest.IsZero() {
		e.effectiveSince = state.EffectiveOldest
		if e.effectiveSince.IsZero() {
			e.effectiveSince = state.TriggerOldest
		}
		e.effective = time.Duration(state.MaxAgeSeconds) * time.Second
		e.lastTick = time.Now()
	}
	return nil
}

func (e *Engine) step(ctx context.Context) error {
	now := e.now()
	stepErr := e.evaluate(ctx, now)
	e.writeStatus(now)
	if e.stateValid {
		e.maybePersist(now, stepErr)
	}
	return stepErr
}

func (e *Engine) evaluate(ctx context.Context, now time.Time) error {
	if !e.stateValid {
		return e.contain(ctx, "state_invalid", time.Time{})
	}
	if e.state.Mode == "contained" {
		return e.enforceContainment(ctx, now)
	}
	if e.lastTick.IsZero() {
		e.lastTick = now
	}
	readCtx, cancel := context.WithTimeout(ctx, time.Second)
	counts, err := e.reader.Counts(readCtx)
	cancel()
	if err != nil {
		e.lastError = "database_unavailable"
		if e.state.EffectiveOldest.IsZero() || e.state.MaxAgeSeconds == 0 {
			return nil
		}
		if !e.lastTick.IsZero() {
			e.effective += now.Sub(e.lastTick)
		}
		if e.effective < 0 {
			e.effective = 0
		}
		if e.effective >= e.cfg.Tolerance {
			return e.contain(ctx, "unconfirmed_revocation", e.state.EffectiveOldest)
		}
		return nil
	}
	e.lastReadOK = now
	e.lastCritical, e.lastRoutine, e.lastOldest = counts.Critical, counts.Routine, counts.OldestCritical
	if e.lastError == "database_unavailable" {
		e.logger.Info("watchdog database read recovered")
		e.lastError = ""
	}
	if counts.Critical == 0 {
		hadAge := !e.state.EffectiveOldest.IsZero() || e.state.MaxAgeSeconds > 0
		e.effective = 0
		e.effectiveSince = time.Time{}
		e.state.EffectiveOldest = time.Time{}
		e.state.MaxAgeSeconds = 0
		if hadAge {
			_ = e.cfg.SaveState(e.state)
		}
		return nil
	}
	if counts.OldestCritical.IsZero() {
		e.lastError = "database_unavailable"
		return nil
	}
	if !e.effectiveSince.Equal(counts.OldestCritical) {
		e.effectiveSince = counts.OldestCritical
		wall := now.Sub(counts.OldestCritical)
		if wall < 0 {
			e.logger.Warn("watchdog observed a backward clock")
			wall = 0
		}
		if e.state.EffectiveOldest.Equal(counts.OldestCritical) {
			persisted := time.Duration(e.state.MaxAgeSeconds) * time.Second
			if persisted > wall {
				wall = persisted
			}
		}
		e.effective = wall
		e.state.EffectiveOldest = counts.OldestCritical
	} else if !e.lastTick.IsZero() {
		delta := now.Sub(e.lastTick)
		if delta > 0 {
			e.effective += delta
		}
		if delta < 0 {
			e.logger.Warn("watchdog observed a backward clock")
		}
	}
	e.lastTick = now
	e.state.MaxAgeSeconds = int64(e.effective / time.Second)
	e.state.StopConfirmed = false
	if e.effective >= e.cfg.Tolerance {
		// Re-read immediately before containment. A confirmation that happened
		// in the meantime must not stop every viewer.
		verifyCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		verify, verifyErr := e.reader.Counts(verifyCtx)
		cancel()
		if verifyErr != nil || verify.Critical == 0 {
			return nil
		}
		if !verify.OldestCritical.Equal(counts.OldestCritical) {
			e.effectiveSince = verify.OldestCritical
			e.effective = max(0, now.Sub(verify.OldestCritical))
			return nil
		}
		return e.contain(ctx, "unconfirmed_revocation", counts.OldestCritical)
	}
	return nil
}

func (e *Engine) contain(ctx context.Context, reason string, oldest time.Time) error {
	if e.state.Mode == "contained" {
		return e.enforceContainment(ctx, e.now())
	}
	now := e.now()
	e.state.Mode = "contained"
	e.state.HostID = e.hostID
	e.state.ToleranceSeconds = int(e.cfg.Tolerance / time.Second)
	e.state.Reason = reason
	e.state.ContainmentSince = now
	e.state.LastTrigger = now
	e.state.TriggerOldest = oldest
	e.state.EffectiveOldest = oldest
	e.state.MaxAgeSeconds = int64(e.effective / time.Second)
	e.state.StopConfirmed = false
	e.stateValid = true
	if err := e.cfg.SaveState(e.state); err != nil {
		e.lastError = "state_write_failed"
		e.logger.Error("watchdog could not persist containment intent", "error", err)
	}
	e.logger.Warn("watchdog containment requested", "reason", reason)
	return e.stopOnce(ctx)
}

func (e *Engine) enforceContainment(ctx context.Context, now time.Time) error {
	marker := e.cfg.MarkerExists()
	lock, lockErr := e.cfg.LoadLock(e.hostID)
	active, err := e.commander.Active(ctx)
	if err != nil {
		e.lastError = "media_status_unavailable"
		return err
	}
	if marker && lockErr == nil && lock.StopConfirmed && !active {
		if !e.stopConfirmed {
			e.stopConfirmed = true
			e.state.StopConfirmed = true
			e.lastError = ""
			_ = e.cfg.SaveState(e.state)
			e.logger.Warn("watchdog containment confirmed")
		}
		return nil
	}
	switch {
	case !marker:
		e.lastError = "lock_missing"
	case lockErr != nil:
		e.lastError = "lock_invalid"
	default:
		e.lastError = "stop_unconfirmed"
	}
	if now.Sub(e.lastStopTry) < 5*time.Second {
		return errors.New("containment is not confirmed by the privileged lock")
	}
	e.lastStopTry = now
	return e.stopOnce(ctx)
}

func (e *Engine) stopOnce(ctx context.Context) error {
	stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	err := e.commander.Stop(stopCtx)
	cancel()
	if err != nil {
		e.lastError = "stop_failed"
		e.logger.Error("watchdog could not request media stop", "error", err)
		return err
	}
	if !e.cfg.MarkerExists() {
		e.lastError = "lock_not_written"
		return errors.New("privileged containment marker was not written")
	}
	lock, lockErr := e.cfg.LoadLock(e.hostID)
	if lockErr != nil {
		e.lastError = "lock_invalid"
		return lockErr
	}
	deadline := e.now().Add(10 * time.Second)
	for e.now().Before(deadline) {
		active, activeErr := e.commander.Active(ctx)
		if activeErr == nil && !active && lock.StopConfirmed {
			e.stopConfirmed = true
			e.state.StopConfirmed = true
			e.lastError = ""
			_ = e.cfg.SaveState(e.state)
			e.logger.Warn("watchdog containment confirmed by privileged lock")
			return nil
		}
		if activeErr == nil && !active {
			return errors.New("containment lock exists without stop confirmation")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	e.lastError = "stop_unconfirmed"
	e.logger.Error("watchdog stop command did not confirm media interruption")
	return errors.New("media interruption not confirmed")
}

func (e *Engine) maybePersist(now time.Time, stepErr error) {
	if stepErr != nil && e.lastError != "" {
		_ = e.cfg.SaveState(e.state)
		return
	}
	if now.Sub(e.lastStateSave) >= 10*time.Second && (e.state.Mode == "contained" || e.state.MaxAgeSeconds > 0) {
		e.state.StopConfirmed = e.stopConfirmed
		_ = e.cfg.SaveState(e.state)
		e.lastStateSave = now
	}
}

func (e *Engine) writeStatus(now time.Time) {
	status := Status{
		Watchdog:         "running",
		PID:              os.Getpid(),
		HostID:           e.hostID,
		Mode:             e.state.Mode,
		ToleranceSeconds: int(e.cfg.Tolerance / time.Second),
		CriticalPending:  0,
		RoutinePending:   0,
		LastCheck:        now.UTC(),
		StopConfirmed:    e.stopConfirmed,
		LockPresent:      e.cfg.MarkerExists(),
		LockValid:        false,
		ManualResume:     e.state.Mode == "contained" || !e.stateValid || e.lastError == "stop_unconfirmed",
		StateValid:       e.stateValid,
		LastError:        e.lastError,
		Reason:           e.state.Reason,
	}
	if !e.stateValid {
		status.Mode = "contained"
	}
	if status.LockPresent {
		if _, err := e.cfg.LoadLock(e.hostID); err == nil {
			status.LockValid = true
		}
	}
	readCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	counts, err := e.reader.Counts(readCtx)
	cancel()
	if err == nil {
		e.lastCritical, e.lastRoutine, e.lastOldest = counts.Critical, counts.Routine, counts.OldestCritical
	}
	if err == nil || !e.lastOldest.IsZero() {
		status.CriticalPending = e.lastCritical
		status.RoutinePending = e.lastRoutine
		if !e.lastOldest.IsZero() {
			oldest := e.lastOldest.UTC()
			status.OldestCritical = &oldest
			age := e.effective
			if age <= 0 {
				age = max(0, now.Sub(e.lastOldest))
			}
			status.OldestAgeSeconds = age.Seconds()
		}
	}
	if !e.state.LastTrigger.IsZero() {
		trigger := e.state.LastTrigger.UTC()
		status.LastTrigger = &trigger
	}
	if !e.state.ContainmentSince.IsZero() {
		since := e.state.ContainmentSince.UTC()
		status.ContainmentSince = &since
	}
	if err := e.cfg.SaveStatus(status); err != nil {
		e.logger.Warn("watchdog status write failed", "error", err)
	}
}

func ensureRuntime(cfg Config) error {
	for _, path := range []string{cfg.StateDir, cfg.RuntimeDir} {
		if err := os.MkdirAll(path, 0o750); err != nil {
			return fmt.Errorf("create watchdog directory: %w", err)
		}
		if err := ensureLocalDirectory(path); err != nil {
			return err
		}
	}
	return nil
}

func InitState(cfg Config, version string) error {
	if os.Geteuid() != 0 {
		return errors.New("watchdog init requires root")
	}
	if cfg.Installed() {
		return errors.New("watchdog state already installed; use recover")
	}
	for _, path := range []string{cfg.InstalledPath(), cfg.StatePath(), cfg.MarkerPath(), cfg.LockPath()} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return errors.New("existing watchdog state requires administrative recovery")
		}
	}
	hostID, err := hostIdentity()
	if err != nil {
		return err
	}
	if err := ensureRuntime(cfg); err != nil {
		return err
	}
	if uid, gid, lookupErr := lookupServiceUser(); lookupErr == nil {
		_ = uid
		if err := os.Chown(cfg.StateDir, 0, gid); err != nil {
			return err
		}
		if err := os.Chmod(cfg.StateDir, os.ModeSticky|0o770); err != nil {
			return err
		}
		if err := os.Chown(cfg.RuntimeDir, 0, gid); err != nil {
			return err
		}
		if err := os.Chmod(cfg.RuntimeDir, 0o775); err != nil {
			return err
		}
	}
	state := PersistentState{
		Schema: stateSchema, HostID: hostID, Mode: "clear",
		ToleranceSeconds: int(cfg.Tolerance / time.Second),
	}
	if err := cfg.SaveState(state); err != nil {
		return err
	}
	if err := cfg.WriteInstallMarker(version); err != nil {
		return err
	}
	return nil
}

func GuardStart(cfg Config) error {
	if os.Geteuid() != 0 {
		return errors.New("media guard requires root")
	}
	if !cfg.Installed() {
		return ErrNotInstalled
	}
	hostID, err := hostIdentity()
	if err != nil {
		return err
	}
	if cfg.MarkerExists() {
		if _, err := cfg.LoadLock(hostID); err != nil {
			return fmt.Errorf("privileged containment lock is invalid: %w", err)
		}
		return errors.New("media is blocked by the operational watchdog")
	}
	state, err := cfg.LoadState(hostID, cfg.Tolerance)
	if err != nil {
		return err
	}
	if state.Mode != "clear" {
		return errors.New("media is blocked by the operational watchdog")
	}
	return nil
}

func StateSummary(cfg Config) (map[string]any, error) {
	hostID, err := hostIdentity()
	if err != nil {
		return nil, err
	}
	state, err := cfg.LoadState(hostID, cfg.Tolerance)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"schema": state.Schema, "mode": state.Mode, "host_id": state.HostID,
		"tolerance_seconds": state.ToleranceSeconds, "reason": state.Reason,
		"containment_since": state.ContainmentSince, "last_trigger": state.LastTrigger,
		"stop_confirmed": state.StopConfirmed,
	}, nil
}
