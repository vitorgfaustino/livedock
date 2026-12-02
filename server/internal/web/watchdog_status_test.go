package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/config"
)

func writeWatchdogStatus(t *testing.T, path string, status map[string]any) {
	t.Helper()
	payload, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWatchdogPanelNeverClaimsStaleOrCorruptSupervision(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "status.json")
	server := &Server{cfg: config.Config{WatchdogStatus: path}}
	now := time.Now()
	base := map[string]any{
		"schema": 1, "watchdog": "running", "mode": "clear", "tolerance_seconds": 30,
		"critical_pending": 0, "routine_pending": 0, "last_check": now,
		"stop_confirmed": true, "lock_present": false, "lock_valid": false,
		"manual_resume_required": false, "state_valid": true,
	}
	writeWatchdogStatus(t, path, base)
	view := server.watchdogView(now)
	if !view.Available || view.State != "Operacional" {
		t.Fatalf("fresh clear status: %+v", view)
	}
	contained := map[string]any{}
	for k, v := range base {
		contained[k] = v
	}
	contained["mode"] = "contained"
	contained["containment_since"] = now
	contained["manual_resume_required"] = true
	writeWatchdogStatus(t, path, contained)
	view = server.watchdogView(now)
	if view.State != "Interrompido por segurança" || !view.ManualResume {
		t.Fatalf("contained status: %+v", view)
	}
	stale := map[string]any{}
	for k, v := range base {
		stale[k] = v
	}
	stale["last_check"] = now.Add(-11 * time.Second)
	writeWatchdogStatus(t, path, stale)
	view = server.watchdogView(now)
	if view.Available || view.State != "Indisponível" {
		t.Fatalf("stale status trusted: %+v", view)
	}
	if err := os.WriteFile(path, []byte(`{"schema":1} invalid`), 0o644); err != nil {
		t.Fatal(err)
	}
	view = server.watchdogView(now)
	if view.Available {
		t.Fatal("corrupt status trusted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	view = server.watchdogView(now)
	if view.Available || view.Message == "" {
		t.Fatalf("missing status: %+v", view)
	}
}

func TestWatchdogPanelShowsCriticalTolerance(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "status.json")
	now := time.Now()
	status := map[string]any{
		"schema": 1, "watchdog": "running", "mode": "clear", "tolerance_seconds": 30,
		"critical_pending": 1, "routine_pending": 0, "oldest_age_seconds": 31,
		"last_check": now, "stop_confirmed": false, "manual_resume_required": false, "state_valid": true,
	}
	writeWatchdogStatus(t, path, status)
	server := &Server{cfg: config.Config{WatchdogStatus: path}}
	view := server.watchdogView(now)
	if view.State != "Tolerância excedida" || !view.Available {
		t.Fatalf("tolerance view: %+v", view)
	}
}
