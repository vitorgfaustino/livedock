package nativeops

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

func fixtureState(t *testing.T) (root, data, key, db string) {
	t.Helper()
	root = t.TempDir()
	data = filepath.Join(root, "data")
	key = filepath.Join(root, "server-config", "master.key")
	db = filepath.Join(data, "livedock.db")
	for _, dir := range []string{"data/updates/.upload", "server-config", "gateway-config", "watchdog"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"server-config/server.env", "gateway-config/mediamtx.yml", "watchdog/installed", "watchdog/state.json"} {
		write(t, filepath.Join(root, name), "fixture")
	}
	write(t, key, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	cipher, err := security.LoadCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	store, err := database.Open(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	origin, err := cipher.Seal([]byte("rtsp://camera.example.com/live"), security.SourceAAD("fixture-camera", "url"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateCamera(t.Context(), model.Camera{ID: "fixture-camera", Name: "Fixture", Path: "livedock-fixture", Enabled: true},
		model.EncryptedSource{URL: origin}); err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: "fixture-user", Username: "fixture", PasswordHash: "fixture-digest", Role: "viewer"}
	if err := store.CreateUser(t.Context(), user); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := store.CreateDevice(t.Context(), model.Device{ID: "fixture-device", UserID: user.ID, Name: "Fixture",
		APITokenHash: "fixture-access", APIExpiresAt: now.Add(time.Hour), RefreshTokenHash: "fixture-refresh",
		RefreshExpiresAt: now.Add(time.Hour), PlaybackUser: "dev#fixture", PlaybackPasswordHash: "fixture-playback",
		PlaybackExpiresAt: now.Add(time.Hour), CreatedAt: now, LastSeenAt: now}); err != nil {
		t.Fatal(err)
	}
	return root, data, key, db
}

func write(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCheckpointIntegrityAndLaterRevocation(t *testing.T) {
	const host = "synthetic-installation"
	root, _, key, db := fixtureState(t)
	if err := SealDatabase(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	if err := createCheckpoint(t.Context(), root, "0.1.0-alpha.9", "0.1.0-alpha.9", "1.21.4", "", host, uint32(os.Geteuid())); err != nil {
		t.Fatal(err)
	}
	live := t.TempDir()
	current := filepath.Join(live, "livedock.db")
	data, err := os.ReadFile(db)
	if err != nil {
		t.Fatal(err)
	}
	write(t, current, string(data))
	if equal, err := sameDatabase(t.Context(), current, db); err != nil || !equal {
		t.Fatalf("identical fixture comparison: equal=%v, err=%v", equal, err)
	}
	if _, err := verifyCheckpoint(t.Context(), root, live, "", host); err != nil {
		t.Fatal(err)
	}
	store, err := database.Open(t.Context(), current)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ResetMediaGrants(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if err := SealDatabase(t.Context(), current); err != nil {
		t.Fatal(err)
	}
	if _, err := verifyCheckpoint(t.Context(), root, live, "", host); err != nil {
		t.Fatalf("changed storage bytes must not invalidate equal logical state: %v", err)
	}
	store, err = database.Open(t.Context(), current)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RevokeDevice(t.Context(), "fixture-device"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if err := SealDatabase(t.Context(), current); err != nil {
		t.Fatal(err)
	}
	if _, err := verifyCheckpoint(t.Context(), root, live, "", host); err == nil {
		t.Fatal("accepted a checkpoint which predates a device revocation")
	}
	if _, err := verifyCheckpoint(t.Context(), root, "", "", host); err != nil {
		t.Fatalf("old checkpoint may still be inspected offline: %v", err)
	}
	if err := os.Chmod(key, 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := verifyCheckpoint(t.Context(), root, "", "", host); err == nil {
		t.Fatal("ignored permissions mismatch")
	}
}

func TestCheckDataRejectsWrongKeyAndIncompatibleSchema(t *testing.T) {
	_, data, key, db := fixtureState(t)
	write(t, key, base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	if err := CheckData(t.Context(), data, key, false); err == nil {
		t.Fatal("accepted incorrect master key")
	}
	store, err := database.Open(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.DB().Exec("INSERT INTO schema_migrations VALUES (10, 1)"); err != nil {
		t.Fatal(err)
	}
	if err := checkIntegrity(t.Context(), store.DB()); err == nil {
		t.Fatal("accepted incompatible schema")
	}
}

func TestAPKQuarantinePreservesReferencedArtifacts(t *testing.T) {
	_, data, key, db := fixtureState(t)
	files := filepath.Join(data, "updates")
	published := "synthetic published APK"
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(published)))
	file := filepath.Join(files, hash+".apk")
	write(t, file, published)
	orphanTmp := filepath.Join(files, "draft")
	write(t, orphanTmp, "synthetic unreferenced APK")
	_, orphanHash, err := fingerprint(orphanTmp)
	if err != nil {
		t.Fatal(err)
	}
	orphan := filepath.Join(files, orphanHash+".apk")
	if err := os.Rename(orphanTmp, orphan); err != nil {
		t.Fatal(err)
	}
	part := filepath.Join(files, ".upload", "upload-123.part")
	write(t, part, "interrupted synthetic upload")
	write(t, filepath.Join(files, ".upload", "upload-111.part"), "recent synthetic upload")
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(part, old, old); err != nil {
		t.Fatal(err)
	}
	store, err := database.Open(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"published", "withdrawn", "archived"} {
		if _, err := store.DB().Exec(`INSERT INTO android_updates
			(id, channel, package_name, version_name, version_code, sha256, size_bytes,
			min_sdk, target_sdk, file_name, status, uploaded_by, uploaded_at)
			VALUES ('fixture-update', 'default', 'app.livedock.android', '0.1', 3, ?, ?, 26, 35, ?, ?, 'fixture-user', 1)
			ON CONFLICT (id) DO UPDATE SET status = excluded.status`, hash, len(published), filepath.Base(file), status); err != nil {
			t.Fatal(err)
		}
		report, err := InspectAPKs(t.Context(), data, "")
		if err != nil || report.Orphans != 1 || report.Uploads != 1 || report.Unknown != 1 {
			t.Fatalf("incorrect %s report: %+v %v", status, report, err)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if err := SealDatabase(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	if err := CheckData(t.Context(), data, key, true); err != nil {
		t.Fatal(err)
	}
	q := t.TempDir()
	if _, err := InspectAPKs(t.Context(), data, q); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{file, filepath.Join(q, filepath.Base(orphan)), filepath.Join(q, filepath.Base(part))} {
		if _, err := os.Stat(name); err != nil {
			t.Fatal(err)
		}
	}
}
