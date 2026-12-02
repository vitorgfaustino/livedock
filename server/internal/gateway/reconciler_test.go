package gateway

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

type fakeAPI struct {
	paths      map[string]Path
	sessions   []Session
	byProtocol map[string][]Session
	pingError  error
	listError  error
	kickError  error
	keepKicked bool
	added      []string
	patched    []string
	deleted    []string
	kicked     []string
}

func (f *fakeAPI) Ping(ctx context.Context) error { return f.pingError }
func (f *fakeAPI) ListPaths(context.Context) ([]Path, error) {
	out := make([]Path, 0, len(f.paths))
	for _, path := range f.paths {
		out = append(out, path)
	}
	return out, nil
}
func (f *fakeAPI) ListPathStates(context.Context) ([]PathState, error) {
	return nil, nil
}
func (f *fakeAPI) AddPath(_ context.Context, name string, config PathConfig) error {
	f.paths[name] = Path{Name: name, Source: config.Source, SourceOnDemand: config.SourceOnDemand}
	f.added = append(f.added, name)
	return nil
}
func (f *fakeAPI) PatchPath(_ context.Context, name string, config PathConfig) error {
	f.paths[name] = Path{Name: name, Source: config.Source, SourceOnDemand: config.SourceOnDemand}
	f.patched = append(f.patched, name)
	return nil
}
func (f *fakeAPI) DeletePath(_ context.Context, name string) error {
	delete(f.paths, name)
	f.deleted = append(f.deleted, name)
	return nil
}
func (f *fakeAPI) ListSessions(_ context.Context, protocol string) ([]Session, error) {
	if f.listError != nil {
		return nil, f.listError
	}
	if f.byProtocol != nil {
		return append([]Session(nil), f.byProtocol[protocol]...), nil
	}
	if protocol != "rtspsessions" {
		return nil, nil
	}
	return f.sessions, nil
}
func (f *fakeAPI) KickSession(_ context.Context, protocol string, id string) error {
	f.kicked = append(f.kicked, id)
	if f.kickError != nil {
		return f.kickError
	}
	if f.byProtocol != nil && !f.keepKicked {
		var keep []Session
		for _, session := range f.byProtocol[protocol] {
			if id != session.ID {
				keep = append(keep, session)
			}
		}
		f.byProtocol[protocol] = keep
	}
	return nil
}

func TestReconcilerAddsUpdatesAndRemovesManagedPaths(t *testing.T) {
	ctx := context.Background()
	store, err := database.Open(ctx, filepath.Join(t.TempDir(), "livedock.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	keyPath := filepath.Join(t.TempDir(), "master.key")
	if err := os.WriteFile(keyPath, []byte("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="), 0o600); err != nil {
		t.Fatal(err)
	}
	cipher, err := security.LoadCipher(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	encrypt := func(cameraID, field, value string) []byte {
		sealed, err := cipher.Seal([]byte(value), security.SourceAAD(cameraID, field))
		if err != nil {
			t.Fatal(err)
		}
		return sealed
	}
	camera := model.Camera{ID: "cam1", Name: "Camera", Path: "livedock-cam1", Enabled: true}
	source := model.EncryptedSource{
		CameraID: camera.ID,
		URL:      encrypt(camera.ID, "url", "rtsp://192.168.1.10:554/live"),
	}
	if err := store.CreateCamera(ctx, camera, source); err != nil {
		t.Fatal(err)
	}
	api := &fakeAPI{paths: map[string]Path{
		"manual":          {Name: "manual", Source: "rtsp://manual/live"},
		"livedock-orphan": {Name: "livedock-orphan", Source: "rtsp://orphan/live"},
	}}
	origins, err := security.NewOriginValidator(nil)
	if err != nil {
		t.Fatal(err)
	}
	reconciler := NewReconciler(store, api, cipher, slog.New(slog.NewTextHandler(io.Discard, nil)), origins)
	if err := reconciler.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if len(api.added) != 1 || api.added[0] != "livedock-cam1" {
		t.Fatalf("unexpected added: %v", api.added)
	}
	if len(api.deleted) != 1 || api.deleted[0] != "livedock-orphan" {
		t.Fatalf("unexpected deleted: %v", api.deleted)
	}
	if _, ok := api.paths["manual"]; !ok {
		t.Fatal("manual path was removed")
	}
	// A second reconciliation must be idempotent.
	if err := reconciler.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if len(api.added) != 1 {
		t.Fatalf("path added twice: %v", api.added)
	}
	// Changing the source patches only the managed path.
	updated := model.EncryptedSource{
		CameraID: camera.ID,
		URL:      encrypt(camera.ID, "url", "rtsp://192.168.1.11:554/live"),
	}
	if err := store.UpsertSource(ctx, updated); err != nil {
		t.Fatal(err)
	}
	if err := reconciler.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if len(api.patched) != 1 || api.patched[0] != "livedock-cam1" {
		t.Fatalf("unexpected patched: %v", api.patched)
	}
	// Disabling removes the managed path.
	if err := store.SetCameraEnabled(ctx, camera.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := reconciler.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := api.paths["livedock-cam1"]; ok {
		t.Fatal("disabled camera path remains")
	}
}

func TestReconcilerPublishesMainAndSubPaths(t *testing.T) {
	ctx := context.Background()
	store, err := database.Open(ctx, filepath.Join(t.TempDir(), "livedock.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	keyPath := filepath.Join(t.TempDir(), "master.key")
	if err := os.WriteFile(keyPath, []byte("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="), 0o600); err != nil {
		t.Fatal(err)
	}
	cipher, err := security.LoadCipher(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	encrypt := func(field, value string) []byte {
		sealed, err := cipher.Seal([]byte(value), security.SourceAAD("cam-sub", field))
		if err != nil {
			t.Fatal(err)
		}
		return sealed
	}
	camera := model.Camera{ID: "cam-sub", Name: "Duplex", Path: "livedock-cam-sub", Enabled: true}
	main := &model.EncryptedStream{
		CameraID: camera.ID, Role: model.StreamMain, Enabled: true,
		URL: encrypt("url", "rtsp://192.0.2.10:554/main"),
	}
	sub := &model.EncryptedStream{
		CameraID: camera.ID, Role: model.StreamSub, Enabled: true,
		URL: encrypt("sub_url", "rtsp://192.0.2.10:554/sub"),
	}
	if err := store.CreateCameraWithStreams(ctx, camera, main, sub); err != nil {
		t.Fatal(err)
	}
	api := &fakeAPI{paths: map[string]Path{}}
	origins, err := security.NewOriginValidator(nil)
	if err != nil {
		t.Fatal(err)
	}
	reconciler := NewReconciler(store, api, cipher, slog.New(slog.NewTextHandler(io.Discard, nil)), origins)
	if err := reconciler.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	mainPath, subPath := model.StreamPaths(camera.Path, true, true)
	if api.paths[mainPath].Source != "rtsp://192.0.2.10:554/main" {
		t.Fatalf("MAIN path missing: %v", api.paths)
	}
	if api.paths[subPath].Source != "rtsp://192.0.2.10:554/sub" {
		t.Fatalf("SUB path missing: %v", api.paths)
	}
	if len(api.added) != 2 {
		t.Fatalf("expected two paths, got %v", api.added)
	}

	// Removing SUB deletes only the -sub path and keeps MAIN alive.
	if err := store.DeleteCameraStream(ctx, camera.ID, model.StreamSub); err != nil {
		t.Fatal(err)
	}
	if err := reconciler.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := api.paths[subPath]; ok {
		t.Fatal("SUB path survived stream removal")
	}
	if _, ok := api.paths[mainPath]; !ok {
		t.Fatal("MAIN path disappeared")
	}
}

func TestSessionAuditKicksOnlyUnauthorizedCurrentSessions(t *testing.T) {
	api := &fakeAPI{sessions: []Session{
		{ID: "revoked", User: "blocked", Path: "livedock-1"},
		{ID: "valid", User: "allowed", Path: "livedock-1"},
		{ID: "anonymous", User: "", Path: "livedock-1"},
	}}
	reconciler := NewReconciler(nil, api, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	reconciler.SetSessionValidator(func(_ context.Context, _ string, session Session) (bool, error) {
		return session.User == "allowed", nil
	})
	reconciler.scanMedia(context.Background(), nil, nil, nil, true)
	if len(api.kicked) != 1 || api.kicked[0] != "revoked" {
		t.Fatalf("unexpected kicks: %v", api.kicked)
	}
}

func TestSessionAuditDoesNotKickWhenAuthorizationLookupFails(t *testing.T) {
	api := &fakeAPI{sessions: []Session{{ID: "session", User: "viewer", Path: "livedock-1"}}}
	reconciler := NewReconciler(nil, api, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	reconciler.SetSessionValidator(func(context.Context, string, Session) (bool, error) {
		return false, errors.New("database unavailable")
	})
	reconciler.scanMedia(context.Background(), nil, nil, nil, true)
	if len(api.kicked) != 0 {
		t.Fatalf("session was kicked after an authorization error: %v", api.kicked)
	}
}
