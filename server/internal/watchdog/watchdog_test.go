package watchdog

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/database"
)

type fakeReader struct {
	counts []database.MediaRevocationCounts
	errs   []error
	calls  int
}

func (f *fakeReader) Counts(context.Context) (database.MediaRevocationCounts, error) {
	index := f.calls
	f.calls++
	if index < len(f.errs) && f.errs[index] != nil {
		return database.MediaRevocationCounts{}, f.errs[index]
	}
	if index < len(f.counts) {
		return f.counts[index], nil
	}
	if len(f.counts) == 0 {
		return database.MediaRevocationCounts{}, nil
	}
	return f.counts[len(f.counts)-1], nil
}

type fakeCommander struct {
	active bool
	stops  int
	onStop func()
}

func (f *fakeCommander) Stop(context.Context) error {
	f.stops++
	if f.onStop != nil {
		f.onStop()
	}
	f.active = false
	return nil
}

func (f *fakeCommander) Active(context.Context) (bool, error) { return f.active, nil }

func testConfig(t *testing.T) Config {
	t.Helper()
	root := t.TempDir()
	cfg := Config{
		DBPath: filepath.Join(root, "state.db"), StateDir: filepath.Join(root, "state"),
		RuntimeDir: filepath.Join(root, "run"), Tolerance: 30 * time.Second,
		Interval: time.Second, APIAddr: "127.0.0.1:9997", AllowRootRun: true,
	}
	if err := os.MkdirAll(cfg.StateDir, 0o770); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cfg.RuntimeDir, 0o775); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(cfg.InstalledPath(), []byte("test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func newTestEngine(t *testing.T, cfg Config, reader Reader, commander Commander, now func() time.Time) *Engine {
	t.Helper()
	state := PersistentState{Schema: stateSchema, HostID: "fixture-host", Mode: "clear", ToleranceSeconds: 30}
	return NewEngine(Options{
		Config: cfg, State: state, HostID: "fixture-host", Reader: reader, Commander: commander,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: now,
	})
}

func TestNoPendingScopesPreservesPlayback(t *testing.T) {
	cfg := testConfig(t)
	reader := &fakeReader{counts: []database.MediaRevocationCounts{{}}}
	commander := &fakeCommander{active: true}
	now := time.Now()
	engine := newTestEngine(t, cfg, reader, commander, func() time.Time { return now })
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commander.stops != 0 || engine.state.Mode != "clear" {
		t.Fatal("watchdog contained without a pending revocation")
	}
	status, err := cfg.LoadStatus()
	if err != nil || status.CriticalPending != 0 || status.ManualResume {
		t.Fatalf("unexpected status: %+v %v", status, err)
	}
}

func TestContainmentFollowsOldestCriticalAgeAndPersistsState(t *testing.T) {
	cfg := testConfig(t)
	now := time.Now()
	oldest := now.Add(-10 * time.Second)
	reader := &fakeReader{counts: []database.MediaRevocationCounts{{Total: 1, Critical: 1, OldestCritical: oldest}}}
	commander := &fakeCommander{active: true}
	commander.onStop = func() {
		lock := ContainmentLock{HostID: "fixture-host", Since: now, StopConfirmed: true}
		if err := cfg.WriteLock(lock); err != nil {
			t.Fatal(err)
		}
		if err := cfg.WriteMarkerSince(lock.Since); err != nil {
			t.Fatal(err)
		}
	}
	engine := newTestEngine(t, cfg, reader, commander, func() time.Time { return now })
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commander.stops != 0 {
		t.Fatal("contained before tolerance")
	}
	now = now.Add(21 * time.Second)
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commander.stops != 1 || engine.state.Mode != "contained" || !cfg.MarkerExists() {
		t.Fatalf("expected one containment: stops=%d mode=%s marker=%v", commander.stops, engine.state.Mode, cfg.MarkerExists())
	}
	state, err := cfg.LoadState("fixture-host", cfg.Tolerance)
	if err != nil || state.Mode != "contained" || state.TriggerOldest.IsZero() || !state.StopConfirmed {
		t.Fatalf("containment was not persisted: %+v %v", state, err)
	}
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commander.stops != 1 {
		t.Fatal("containment was not idempotent")
	}
}

func TestConfirmationBeforeContainmentPreventsGlobalStop(t *testing.T) {
	cfg := testConfig(t)
	now := time.Now()
	oldest := now.Add(-31 * time.Second)
	reader := &fakeReader{counts: []database.MediaRevocationCounts{
		{Total: 1, Critical: 1, OldestCritical: oldest},
		{},
	}}
	commander := &fakeCommander{active: true}
	engine := newTestEngine(t, cfg, reader, commander, func() time.Time { return now })
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commander.stops != 0 || engine.state.Mode != "clear" {
		t.Fatal("watchdog ignored a confirmation race")
	}
}

func TestReadFailureKeepsKnownPendingAge(t *testing.T) {
	cfg := testConfig(t)
	now := time.Now()
	oldest := now.Add(-20 * time.Second)
	reader := &fakeReader{
		counts: []database.MediaRevocationCounts{{Total: 1, Critical: 1, OldestCritical: oldest}},
		errs:   []error{nil, errors.New("locked")},
	}
	commander := &fakeCommander{active: true}
	commander.onStop = func() {
		lock := ContainmentLock{HostID: "fixture-host", Since: now, StopConfirmed: true}
		if err := cfg.WriteLock(lock); err != nil {
			t.Fatal(err)
		}
		if err := cfg.WriteMarkerSince(lock.Since); err != nil {
			t.Fatal(err)
		}
	}
	engine := newTestEngine(t, cfg, reader, commander, func() time.Time { return now })
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	now = now.Add(11 * time.Second)
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commander.stops != 1 || engine.state.Mode != "contained" {
		t.Fatal("unknown database state did not retain the known pending age")
	}
}

func TestRoutineScopesDoNotTriggerGlobalContainment(t *testing.T) {
	cfg := testConfig(t)
	now := time.Now()
	reader := &fakeReader{counts: []database.MediaRevocationCounts{{
		Total: 3, Critical: 0, Routine: 3, OldestCritical: now.Add(-2 * time.Minute),
	}}}
	commander := &fakeCommander{active: true}
	engine := newTestEngine(t, cfg, reader, commander, func() time.Time { return now })
	if err := engine.step(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commander.stops != 0 {
		t.Fatal("routine browser or device credential closure stopped all media")
	}
}

func TestToleranceConfigurationBounds(t *testing.T) {
	for _, value := range []string{"14s", "0s", "-1s", "11m", "invalid"} {
		if _, err := parseTolerance(value); err == nil {
			t.Fatalf("invalid tolerance accepted: %s", value)
		}
	}
	for _, value := range []string{"15s", "30s", "10m"} {
		if _, err := parseTolerance(value); err != nil {
			t.Fatalf("valid tolerance rejected: %s: %v", value, err)
		}
	}
}

func TestStopRequestAcceptsOnlyFixedUnit(t *testing.T) {
	valid := stopRequest{Schema: requestSchema, ID: "0123456789abcdef0123456789abcdef", Action: "stop", Unit: Unit}
	if err := validateStopRequest(valid); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*stopRequest){
		func(r *stopRequest) { r.Unit = "sshd.service" },
		func(r *stopRequest) { r.Action = "start" },
		func(r *stopRequest) { r.ID = "not-a-request-id" },
		func(r *stopRequest) { r.Schema = 2 },
	} {
		invalid := valid
		mutate(&invalid)
		if err := validateStopRequest(invalid); err == nil {
			t.Fatalf("unsafe stop request accepted: %+v", invalid)
		}
	}
	if err := readJSONFile(filepath.Join(t.TempDir(), "missing"), &stopRequest{}, 1024); err == nil {
		t.Fatal("missing request accepted")
	}
}

func TestStateFileRejectsSymlinkAndTrailingData(t *testing.T) {
	cfg := testConfig(t)
	state := PersistentState{Schema: stateSchema, HostID: "fixture-host", Mode: "clear", ToleranceSeconds: 30}
	if err := cfg.SaveState(state); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "state.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	var loaded PersistentState
	if err := readJSONFile(link, &loaded, 1024); err == nil {
		t.Fatal("symlink state accepted")
	}
	if err := os.WriteFile(cfg.StatePath(), []byte(`{"schema":1} trailing`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.LoadState("fixture-host", cfg.Tolerance); err == nil {
		t.Fatal("trailing state data accepted")
	}
}

func TestStatusStalenessAndPersistence(t *testing.T) {
	cfg := testConfig(t)
	now := time.Now()
	status := Status{
		Schema: statusSchema, Watchdog: "running", PID: 1, HostID: "fixture-host",
		Mode: "clear", ToleranceSeconds: 30, LastCheck: now,
	}
	if status.Stale(now.Add(5 * time.Second)) {
		t.Fatal("fresh status considered stale")
	}
	if !status.Stale(now.Add(11 * time.Second)) {
		t.Fatal("stale status accepted")
	}
	if err := cfg.SaveStatus(status); err != nil {
		t.Fatal(err)
	}
	loaded, err := cfg.LoadStatus()
	if err != nil || loaded.Mode != "clear" {
		t.Fatalf("status round trip: %+v %v", loaded, err)
	}
}

type fakeResumeOps struct {
	active map[string]bool
	starts []string
	stops  []string
}

func (f *fakeResumeOps) Active(_ context.Context, unit string) (bool, error) {
	return f.active[unit], nil
}
func (f *fakeResumeOps) Start(_ context.Context, unit string) error {
	f.starts = append(f.starts, unit)
	f.active[unit] = true
	return nil
}
func (f *fakeResumeOps) Stop(_ context.Context, unit string) error {
	f.stops = append(f.stops, unit)
	f.active[unit] = false
	return nil
}
func (*fakeResumeOps) ServerHealth(context.Context) error { return nil }
func (*fakeResumeOps) ControlAPI(context.Context, string, time.Duration) error {
	return nil
}

func TestManualResumeClearsContainmentOnlyAfterChecks(t *testing.T) {
	cfg := testConfig(t)
	hostID := "fixture-host"
	state := PersistentState{Schema: stateSchema, HostID: hostID, Mode: "contained",
		ToleranceSeconds: 30, ContainmentSince: time.Now().UTC(), StopConfirmed: true}
	if err := cfg.SaveState(state); err != nil {
		t.Fatal(err)
	}
	if err := cfg.WriteLock(ContainmentLock{HostID: hostID, Since: state.ContainmentSince, StopConfirmed: true}); err != nil {
		t.Fatal(err)
	}
	if err := cfg.WriteMarkerSince(state.ContainmentSince); err != nil {
		t.Fatal(err)
	}
	ops := &fakeResumeOps{active: map[string]bool{ServerUnit: true}}
	reader := &fakeReader{counts: []database.MediaRevocationCounts{{}}}
	open := func() (Reader, func(), error) { return reader, func() {}, nil }
	if err := cfg.SaveStatus(Status{Schema: statusSchema, Watchdog: "running", Mode: "clear", ToleranceSeconds: 30, LastCheck: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := resumeWith(t.Context(), cfg, open, ops, hostID, true, false, "fixture", io.Discard); err != nil {
		t.Fatal(err)
	}
	if cfg.MarkerExists() {
		t.Fatal("containment marker survived manual resume")
	}
	state, err := cfg.LoadState(hostID, cfg.Tolerance)
	if err != nil || state.Mode != "clear" {
		t.Fatalf("resume state: %+v %v", state, err)
	}
	if len(ops.starts) != 3 || ops.starts[0] != Unit || ops.starts[1] != WatchdogUnit || ops.starts[2] != ApplyPathUnit {
		t.Fatalf("unexpected starts: %v", ops.starts)
	}
}

func TestFailedResumeRecontainsWithoutRestartLoop(t *testing.T) {
	cfg := testConfig(t)
	hostID := "fixture-host"
	ops := &fakeResumeOps{active: map[string]bool{ServerUnit: true}}
	reader := &fakeReader{counts: []database.MediaRevocationCounts{{Total: 1, Critical: 1}}}
	open := func() (Reader, func(), error) { return reader, func() {}, nil }
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	err := resumeWith(ctx, cfg, open, ops, hostID, true, true, "fixture", io.Discard)
	if err == nil {
		t.Fatal("resume with unconfirmed revocations succeeded")
	}
	if !cfg.MarkerExists() {
		t.Fatal("failed resume did not persist containment")
	}
	state, stateErr := cfg.LoadState(hostID, cfg.Tolerance)
	if stateErr != nil || state.Mode != "contained" || !state.StopConfirmed {
		t.Fatalf("failed resume state: %+v %v", state, stateErr)
	}
	if len(ops.starts) != 1 {
		t.Fatalf("resume retried automatically: %v", ops.starts)
	}
}

func TestContainmentLockIsSeparateAndValidated(t *testing.T) {
	cfg := testConfig(t)
	lock := ContainmentLock{HostID: "fixture-host", Since: time.Now().UTC(), StopConfirmed: true, RequestID: "0123456789abcdef0123456789abcdef"}
	if err := cfg.WriteLock(lock); err != nil {
		t.Fatal(err)
	}
	loaded, err := cfg.LoadLock("fixture-host")
	if err != nil || !loaded.StopConfirmed {
		t.Fatalf("lock round trip: %+v %v", loaded, err)
	}
	if _, err := cfg.LoadLock("other-host"); err == nil {
		t.Fatal("lock accepted for another host")
	}
	if err := cfg.WriteMarkerSince(lock.Since); err != nil {
		t.Fatal(err)
	}
	if !cfg.MarkerExists() {
		t.Fatal("marker not written")
	}
	if err := cfg.RemoveLock(); err != nil {
		t.Fatal(err)
	}
	if cfg.MarkerExists() {
		t.Fatal("marker survived RemoveLock")
	}
	if _, err := cfg.LoadLock("fixture-host"); err == nil {
		t.Fatal("lock survived RemoveLock")
	}
}

func TestRootMarkerWithoutLockEntersContainment(t *testing.T) {
	cfg := testConfig(t)
	state := PersistentState{Schema: stateSchema, HostID: "fixture-host", Mode: "clear", ToleranceSeconds: 30}
	if err := cfg.SaveState(state); err != nil {
		t.Fatal(err)
	}
	if err := cfg.WriteMarkerSince(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	engine := newTestEngine(t, cfg, &fakeReader{}, &fakeCommander{}, time.Now)
	engine.state = state
	engine.hostID = "fixture-host"
	if err := engine.initialState(); err != nil {
		t.Fatal(err)
	}
	if engine.state.Mode != "contained" || engine.stopConfirmed {
		t.Fatalf("root marker did not force containment intent: %+v", engine.state)
	}
}
