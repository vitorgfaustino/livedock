package database

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/model"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(context.Background(), filepath.Join(t.TempDir(), "livedock.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestStoreUserCameraPermissions(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)

	admin := model.User{ID: "admin1", Username: "Admin", PasswordHash: "hash", Role: "admin"}
	if err := store.CreateUser(ctx, admin); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetUserByUsername(ctx, "admin"); err != nil {
		t.Fatalf("case-insensitive lookup failed: %v", err)
	}
	if err := store.CreateUser(ctx, admin); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}

	camera := model.Camera{ID: "cam1", Name: "Camera", Path: "livedock-cam1", Enabled: true}
	source := model.EncryptedSource{CameraID: "cam1", URL: []byte("ciphertext")}
	if err := store.CreateCamera(ctx, camera, source); err != nil {
		t.Fatal(err)
	}
	items, err := store.ListCamerasWithSources(ctx)
	if err != nil || len(items) != 1 {
		t.Fatalf("unexpected cameras: %v %v", items, err)
	}

	viewer := model.User{ID: "viewer1", Username: "viewer", PasswordHash: "hash", Role: "viewer"}
	if err := store.CreateUser(ctx, viewer); err != nil {
		t.Fatal(err)
	}
	if err := store.SetPermissions(ctx, viewer.ID, []string{camera.ID}); err != nil {
		t.Fatal(err)
	}
	allowed, err := store.UserCanRead(ctx, viewer.ID, camera.ID)
	if err != nil || !allowed {
		t.Fatalf("permission not stored: %v %v", allowed, err)
	}
	permitted, err := store.ListPermittedCameras(ctx, viewer.ID)
	if err != nil || len(permitted) != 1 {
		t.Fatalf("unexpected permitted cameras: %v %v", permitted, err)
	}

	if err := store.DeleteCamera(ctx, camera.ID); err != nil {
		t.Fatal(err)
	}
	allowed, _ = store.UserCanRead(ctx, viewer.ID, camera.ID)
	if allowed {
		t.Fatal("permission survived camera deletion")
	}
}

func TestStoreSessionExpiryAndCascade(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	user := model.User{ID: "u1", Username: "user", PasswordHash: "hash", Role: "viewer"}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	session := model.Session{
		TokenHash: "token", UserID: user.ID, CSRFToken: "csrf",
		CreatedAt: now, ExpiresAt: now.Add(time.Hour), LastSeenAt: now,
	}
	if err := store.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetSession(ctx, "token")
	if err != nil || got.UserID != user.ID {
		t.Fatalf("session not stored: %v %v", got, err)
	}
	if err := store.DeleteSessionsByUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetSession(ctx, "token"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("session survived deletion: %v", err)
	}
}

func TestResetUserPasswordRevokesSessionsAndPreservesData(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	admin := model.User{ID: "admin1", Username: "admin", PasswordHash: "old-hash", Role: "admin"}
	if err := store.CreateUser(ctx, admin); err != nil {
		t.Fatal(err)
	}
	camera := model.Camera{ID: "cam1", Name: "Camera", Path: "livedock-cam1", Enabled: true}
	if err := store.CreateCamera(ctx, camera, model.EncryptedSource{CameraID: camera.ID, URL: []byte("ciphertext")}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	session := model.Session{TokenHash: "token", UserID: admin.ID, CSRFToken: "csrf", CreatedAt: now, ExpiresAt: now.Add(time.Hour), LastSeenAt: now}
	if err := store.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}

	if err := store.ResetUserPassword(ctx, admin.ID, "new-hash"); err != nil {
		t.Fatal(err)
	}
	updated, err := store.GetUserByID(ctx, admin.ID)
	if err != nil || updated.PasswordHash != "new-hash" {
		t.Fatalf("password not reset: %v %v", updated, err)
	}
	if _, err := store.GetSession(ctx, "token"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("session survived password reset: %v", err)
	}
	if cameras, err := store.ListCameras(ctx); err != nil || len(cameras) != 1 {
		t.Fatalf("camera data was not preserved: %v %v", cameras, err)
	}
}

func TestOpenReadOnlyDoesNotMigrateOrCreate(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "livedock.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser(ctx, model.User{ID: "u1", Username: "admin", PasswordHash: "hash", Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	store.Close()

	readOnly, err := OpenReadOnly(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close()
	if _, err := readOnly.GetUserByUsername(ctx, "admin"); err != nil {
		t.Fatalf("read-only lookup failed: %v", err)
	}
	if err := readOnly.CreateUser(ctx, model.User{ID: "u2", Username: "other", PasswordHash: "hash", Role: "viewer"}); err == nil {
		t.Fatal("read-only store accepted a write")
	}

	if _, err := OpenReadOnly(ctx, filepath.Join(t.TempDir(), "missing.db")); err == nil {
		t.Fatal("read-only open created a missing database")
	}
}

func TestSettings(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	if _, err := store.GetSetting(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if err := store.SetSetting(ctx, "key", "value"); err != nil {
		t.Fatal(err)
	}
	value, err := store.GetSetting(ctx, "key")
	if err != nil || value != "value" {
		t.Fatalf("unexpected setting: %q %v", value, err)
	}
	if err := store.DeleteSetting(ctx, "key"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetSetting(ctx, "key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("setting survived deletion: %v", err)
	}
}

func TestStoreDeviceSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "livedock.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: "device-user", Username: "device-user", PasswordHash: "hash", Role: "viewer"}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	device := model.Device{
		ID: "device-1", UserID: user.ID, Name: "APP",
		APITokenHash: "api-hash", APIExpiresAt: now.Add(time.Hour),
		RefreshTokenHash: "refresh-hash", RefreshExpiresAt: now.Add(24 * time.Hour),
		PlaybackUser: "dev#device-1", PlaybackPasswordHash: "playback-hash",
		PlaybackExpiresAt: now.Add(48 * time.Hour),
	}
	if err := store.CreateDevice(ctx, device); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reopened.Close() })
	got, err := reopened.GetDeviceByAPITokenHash(ctx, "api-hash")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != device.ID || got.PlaybackUser != device.PlaybackUser ||
		got.RefreshTokenHash != device.RefreshTokenHash || got.RevokedAt != nil {
		t.Fatalf("device did not survive reopen: %+v", got)
	}
	if _, err := reopened.GetDeviceByRefreshTokenHash(ctx, "refresh-hash"); err != nil {
		t.Fatalf("refresh token did not survive reopen: %v", err)
	}
}

func TestLegacyCameraBecomesMainStream(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	camera := model.Camera{ID: "legacy", Name: "Legacy", Path: "livedock-legacy", Enabled: true}
	if err := store.CreateCamera(ctx, camera, model.EncryptedSource{CameraID: camera.ID, URL: []byte("main")}); err != nil {
		t.Fatal(err)
	}
	main, sub, err := store.GetCameraStreams(ctx, camera.ID)
	if err != nil || main == nil || sub != nil {
		t.Fatalf("legacy source not migrated as MAIN: %v %v %v", main, sub, err)
	}
	if !main.Enabled || string(main.URL) != "main" {
		t.Fatalf("unexpected MAIN stream: %+v", main)
	}
	if err := store.UpsertCameraStream(ctx, model.EncryptedStream{
		CameraID: camera.ID, Role: model.StreamSub, Enabled: true, URL: []byte("sub"),
	}); err != nil {
		t.Fatal(err)
	}
	gotCamera, role, err := store.GetCameraByStreamPath(ctx, camera.Path+"-sub")
	if err != nil || gotCamera.ID != camera.ID || role != model.StreamSub {
		t.Fatalf("sub path lookup: %v %q %v", gotCamera, role, err)
	}
	if err := store.DeleteCamera(ctx, camera.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.GetCameraStreams(ctx, camera.ID); err != nil {
		t.Fatalf("streams read after delete: %v", err)
	}
}

func TestMigrateCameraPathsAndIntegrity(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	camera := model.Camera{ID: "legacy", Name: "Legacy", Path: "camdeck-legacy", Enabled: true}
	if err := store.CreateCamera(ctx, camera, model.EncryptedSource{CameraID: camera.ID, URL: []byte("ciphertext")}); err != nil {
		t.Fatal(err)
	}
	moved, err := store.MigrateCameraPaths(ctx, "camdeck-", "livedock-")
	if err != nil {
		t.Fatal(err)
	}
	if moved["camdeck-legacy"] != "livedock-legacy" {
		t.Fatalf("unexpected mapping: %v", moved)
	}
	updated, err := store.GetCameraByID(ctx, camera.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Path != "livedock-legacy" {
		t.Fatalf("path not migrated: %q", updated.Path)
	}
	if result, err := store.IntegrityCheck(ctx); err != nil || result != "ok" {
		t.Fatalf("integrity check: %q %v", result, err)
	}
	again, err := store.MigrateCameraPaths(ctx, "camdeck-", "livedock-")
	if err != nil || len(again) != 0 {
		t.Fatalf("second migration not idempotent: %v %v", again, err)
	}
}

func TestUpdateChannelPublishWithdrawAndDeviceTelemetry(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	admin := model.User{ID: "admin-updates", Username: "admin-updates", PasswordHash: "hash", Role: "admin"}
	if err := store.CreateUser(ctx, admin); err != nil {
		t.Fatal(err)
	}
	viewer := model.User{ID: "viewer-updates", Username: "viewer-updates", PasswordHash: "hash", Role: "viewer"}
	if err := store.CreateUser(ctx, viewer); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	device := model.Device{
		ID: "device-updates", UserID: viewer.ID, Name: "tablet", AppVersion: "0.1.0-alpha.3",
		APITokenHash: "api", APIExpiresAt: now.Add(time.Hour), RefreshTokenHash: "refresh",
		RefreshExpiresAt: now.Add(time.Hour), PlaybackUser: "dev#device-updates",
		PlaybackPasswordHash: "playback", PlaybackExpiresAt: now.Add(time.Hour),
	}
	if err := store.CreateDevice(ctx, device); err != nil {
		t.Fatal(err)
	}
	create := func(id string, code int64, status string) {
		t.Helper()
		err := store.CreateAndroidUpdate(ctx, model.AndroidUpdate{
			ID: id, Channel: model.UpdateChannelDefault, PackageName: "app.livedock.android",
			VersionName: "0.1.0-alpha." + id, VersionCode: code, SHA256: strings.Repeat(id, 64)[:64],
			SizeBytes: 1234, MinSDK: 31, TargetSDK: 34,
			FileName: id + ".apk", Status: status, UploadedBy: admin.ID, UploadedAt: now,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	create("a", 3, model.UpdateStatusDraft)
	create("b", 4, model.UpdateStatusDraft)
	create("draft", 5, model.UpdateStatusDraft)
	if err := store.DeleteAndroidUpdate(ctx, "draft"); err != nil {
		t.Fatalf("delete unpublished draft: %v", err)
	}
	published, err := store.PublishAndroidUpdate(ctx, "a", now)
	if err != nil || published.Status != model.UpdateStatusPublished {
		t.Fatalf("publish a: %v %+v", err, published)
	}
	if _, err := store.PublishAndroidUpdate(ctx, "b", now); err != nil {
		t.Fatalf("publish b: %v", err)
	}
	if _, err := store.PublishAndroidUpdate(ctx, "a", now); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected downgrade conflict, got %v", err)
	}
	recommended, err := store.RecommendedAndroidUpdate(ctx, model.UpdateChannelDefault)
	if err != nil || recommended.ID != "b" {
		t.Fatalf("recommended: %v %+v", err, recommended)
	}
	if _, err := store.WithdrawAndroidUpdate(ctx, "b", now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecommendedAndroidUpdate(ctx, model.UpdateChannelDefault); !errors.Is(err, ErrNotFound) {
		t.Fatalf("withdrawn update remained recommended: %v", err)
	}
	if err := store.DeleteAndroidUpdate(ctx, "b"); !errors.Is(err, ErrConflict) {
		t.Fatalf("published version was deletable and could reuse its VersionCode: %v", err)
	}
	if _, err := store.ArchiveAndroidUpdate(ctx, "b", now); err != nil {
		t.Fatalf("archive withdrawn update: %v", err)
	}
	if err := store.DeleteAndroidUpdate(ctx, "b"); !errors.Is(err, ErrConflict) {
		t.Fatalf("archived published version was deletable: %v", err)
	}
	if err := store.SetDeviceUpdateState(ctx, device.ID, "0.1.0-alpha.2", 2, "12", 31,
		model.DeviceUpdateAvailable, now, now); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetDeviceByID(ctx, device.ID)
	if err != nil || got.InstalledVersionCode != 2 || got.UpdateStatus != model.DeviceUpdateAvailable {
		t.Fatalf("device telemetry: %v %+v", err, got)
	}
	if err := store.RecordUpdateAudit(ctx, model.UpdateAudit{
		UpdateID: "a", ActorID: admin.ID, ActorName: admin.Username,
		Action: "published", Detail: "test", CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	audit, err := store.ListUpdateAudit(ctx, 10)
	if err != nil || len(audit) != 1 || audit[0].Action != "published" {
		t.Fatalf("audit: %v %+v", err, audit)
	}
}

func TestMigration7UpgradesLegacyUpdateSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "livedock.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	admin := model.User{ID: "migration-admin", Username: "migration-admin", PasswordHash: "hash", Role: "admin"}
	if err := store.CreateUser(ctx, admin); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err := store.CreateAndroidUpdate(ctx, model.AndroidUpdate{
		ID: "legacy-update", Channel: model.UpdateChannelDefault, PackageName: "app.livedock.android",
		VersionName: "0.1.0-alpha.3", VersionCode: 3, SHA256: strings.Repeat("a", 64),
		SizeBytes: 1000, MinSDK: 31, TargetSDK: 34, FileName: strings.Repeat("a", 64) + ".apk",
		Status: model.UpdateStatusDraft, MetadataSummary: "legacy summary",
		UploadedBy: admin.ID, UploadedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	store.Close()

	// Recreate the pre-simplification version-6 shape and force migration 7.
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`ALTER TABLE android_updates RENAME COLUMN metadata_summary TO validation`,
		`ALTER TABLE android_updates ADD COLUMN cert_fingerprint TEXT NOT NULL DEFAULT ''`,
		`DELETE FROM schema_migrations WHERE version = 7`,
	} {
		if _, err := raw.ExecContext(ctx, statement); err != nil {
			raw.Close()
			t.Fatal(err)
		}
	}
	raw.Close()

	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	update, err := reopened.GetAndroidUpdate(ctx, "legacy-update")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(update.MetadataSummary, "estrutura e metadados básicos") {
		t.Fatalf("legacy summary was not replaced: %q", update.MetadataSummary)
	}
	columns, err := reopened.DB().QueryContext(ctx, `PRAGMA table_info(android_updates)`)
	if err != nil {
		t.Fatal(err)
	}
	defer columns.Close()
	hasCert := false
	for columns.Next() {
		var cid int
		var name, kind string
		var notNull int
		var defaultValue any
		var pk int
		if err := columns.Scan(&cid, &name, &kind, &notNull, &defaultValue, &pk); err != nil {
			t.Fatal(err)
		}
		if name == "cert_fingerprint" {
			hasCert = true
		}
	}
	if hasCert {
		t.Fatal("cert_fingerprint survived migration 7")
	}
}
