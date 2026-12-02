package database

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/model"
)

func TestMediaScopeDeduplicatesAndKeepsOldestAcrossConcurrentChanges(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	user := model.User{ID: "fixture", Username: "Fixture", PasswordHash: "first-hash", Role: "viewer"}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := store.ResetUserPassword(ctx, user.ID, "second-hash"); err != nil {
		t.Fatal(err)
	}
	items, err := store.PendingMediaRevocations(ctx)
	if err != nil || len(items) != 1 || items[0].Kind != "account" || items[0].Subject != "fixture" {
		t.Fatalf("first password change not recorded: %v %v", items, err)
	}
	first := items[0]
	var wg sync.WaitGroup
	for _, hash := range []string{"third-hash", "fourth-hash", "fifth-hash"} {
		wg.Go(func() {
			if err := store.ResetUserPassword(ctx, user.ID, hash); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	items, err = store.PendingMediaRevocations(ctx)
	if err != nil || len(items) != 1 || !items[0].Oldest.Equal(first.Oldest) || items[0].Revision != first.Revision+3 {
		t.Fatalf("concurrent revocation lost or duplicated: %v %v", items, err)
	}
	n, err := store.SaveMediaRevocationResults(ctx, time.Now(), []MediaRevocationResult{{MediaRevocation: first, Result: "confirmed_absent"}})
	if err != nil || n != 0 {
		t.Fatalf("old observation confirmed a new revocation: %d %v", n, err)
	}
}

func TestMediaMigrationUpgradesSevenWithoutChangingExistingPermissions(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	legacy := &Store{db: db}
	if _, err := db.Exec(`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.version > 7 {
			break
		}
		if _, err := db.Exec(m.sql); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations VALUES (?, unixepoch())`, m.version); err != nil {
			t.Fatal(err)
		}
	}
	user := model.User{ID: "fixture", Username: "fixture", PasswordHash: "hash", Role: "viewer"}
	camera := model.Camera{ID: "one", Name: "fixture", Path: "livedock-one", Enabled: true}
	if err := legacy.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := legacy.CreateCamera(ctx, camera, model.EncryptedSource{URL: []byte("fixture")}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.SetPermissions(ctx, user.ID, []string{camera.ID}); err != nil {
		t.Fatal(err)
	}
	if err := legacy.SetGatewayPathHash(ctx, camera.Path, "fixture"); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if ok, err := store.UserCanRead(ctx, user.ID, camera.ID); err != nil || !ok {
		t.Fatalf("permissions changed on upgrade: %v %v", ok, err)
	}
	if got, err := store.IntegrityCheck(ctx); err != nil || got != "ok" {
		t.Fatalf("integrity after upgrade: %q %v", got, err)
	}
	items, err := store.PendingMediaRevocations(ctx)
	if err != nil || len(items) != 1 || items[0].Kind != "web_restart" {
		t.Fatalf("legacy playback watermark missing: %v %v", items, err)
	}
}

func TestDeviceCredentialRotationIsRoutineAndRevocationIsCritical(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	user := model.User{ID: "viewer", Username: "viewer", PasswordHash: "hash", Role: "viewer"}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	device := model.Device{
		ID: "device", UserID: user.ID, Name: "fixture", APITokenHash: "api",
		APIExpiresAt: now.Add(time.Hour), RefreshTokenHash: "refresh",
		RefreshExpiresAt: now.Add(time.Hour), PlaybackUser: "dev#device",
		PlaybackPasswordHash: "old", PlaybackExpiresAt: now.Add(time.Hour),
		CreatedAt: now, LastSeenAt: now,
	}
	if err := store.CreateDevice(ctx, device); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateDevicePlaybackCredential(ctx, device.ID, "new", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	counts, err := store.MediaRevocationCounts(ctx)
	if err != nil || counts.Critical != 0 || counts.Routine != 1 {
		t.Fatalf("credential rotation severity: %+v %v", counts, err)
	}
	if err := store.RevokeDevice(ctx, device.ID); err != nil {
		t.Fatal(err)
	}
	counts, err = store.MediaRevocationCounts(ctx)
	if err != nil || counts.Critical != 1 || counts.Routine != 1 {
		t.Fatalf("device revocation severity: %+v %v", counts, err)
	}
	items, err := store.PendingMediaRevocations(ctx)
	if err != nil || len(items) != 2 {
		t.Fatalf("pending items: %+v %v", items, err)
	}
	for _, item := range items {
		if item.Kind == "device_credential" && item.Severity != "routine" {
			t.Fatalf("credential rotation severity: %+v", item)
		}
		if item.Kind == "device" && item.Severity != "critical" {
			t.Fatalf("device revocation severity: %+v", item)
		}
	}
}

func TestRoutineCapacityCannotBlockCriticalScope(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now().UnixMilli()
	for i := 0; i < 8192; i++ {
		if _, err := store.DB().ExecContext(ctx, `INSERT INTO media_revocations(kind, subject, path, oldest, cutoff, severity)
            VALUES ('web_grant', ?, '', ?, ?, 'routine')`, fmt.Sprintf("pb_%d", i), now, now); err != nil {
			t.Fatalf("routine insert %d: %v", i, err)
		}
	}
	if _, err := store.DB().ExecContext(ctx, `INSERT INTO media_revocations(kind, subject, path, oldest, cutoff, severity)
        VALUES ('web_grant', 'overflow', '', ?, ?, 'routine')`, now, now); err == nil {
		t.Fatal("routine capacity was not bounded")
	}
	if _, err := store.DB().ExecContext(ctx, `INSERT INTO media_revocations(kind, subject, path, oldest, cutoff, severity)
        VALUES ('permission', 'viewer', 'livedock-one', ?, ?, 'critical')`, now, now); err != nil {
		t.Fatalf("critical scope blocked by routine capacity: %v", err)
	}
}

func TestWatchdogMigrationReclassifiesSchemaEightWebScopes(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	legacy := &Store{db: db}
	if _, err := db.Exec(`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.version > 8 {
			break
		}
		if _, err := db.Exec(m.sql); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations VALUES (?, unixepoch())`, m.version); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UnixMilli()
	if _, err := db.Exec(`INSERT INTO media_revocations(kind, subject, path, oldest, cutoff, last_result)
        VALUES ('web_grant', 'pb_legacy', 'livedock-one', ?, ?, 'pending')`, now, now); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	counts, err := store.MediaRevocationCounts(ctx)
	if err != nil || counts.Critical != 0 || counts.Routine != 1 {
		t.Fatalf("schema 8 Web scope was not reclassified: %+v %v", counts, err)
	}
}
