package gateway

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
)

func TestControlHealthRecordsOnlyTransitions(t *testing.T) {
	api := &fakeAPI{pingError: errors.New("fixture transport error")}
	var logs bytes.Buffer
	rec := NewReconciler(nil, api, nil, slog.New(slog.NewTextHandler(&logs, nil)), nil)
	now := time.Now()
	if got := rec.ControlStatus(); !got.CheckedAt.IsZero() {
		t.Fatal("control state should start unverified")
	}
	rec.probeControl(t.Context(), now)
	rec.probeControl(t.Context(), now.Add(time.Minute))
	got := rec.ControlStatus()
	if got.Available || !got.UnavailableSince.Equal(now) || got.CheckedAt.Sub(now) != time.Minute {
		t.Fatalf("incorrect outage sample: %+v", got)
	}
	api.pingError = nil
	rec.probeControl(t.Context(), now.Add(2*time.Minute))
	if got := rec.ControlStatus(); !got.Available || !got.UnavailableSince.IsZero() {
		t.Fatalf("recovery not registered: %+v", got)
	}
	if strings.Count(logs.String(), "control API unavailable") != 1 ||
		strings.Count(logs.String(), "control API recovered") != 1 || strings.Contains(logs.String(), "fixture transport error") {
		t.Fatalf("unexpected transition log: %s", &logs)
	}
}

func TestControlProbeRequiresAuthenticatedInfoAndHonorsDeadline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		if r.URL.Path != "/v3/info" || u != "api" || p != "fixture" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Authorization") != "" {
			_, _ = w.Write([]byte(`{"version":"v1.21.4","started":"2026-01-01T00:00:00Z"}`))
		}
	}))
	defer server.Close()
	if err := NewClient(server.URL, "api", "incorrect").Ping(t.Context()); err == nil {
		t.Fatal("unauthenticated check passed")
	}
	if err := NewClient(server.URL, "api", "fixture").Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer slow.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Millisecond)
	defer cancel()
	if err := NewClient(slow.URL, "api", "fixture").Ping(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected bounded deadline, got %v", err)
	}
}

func TestPendingMediaSurvivesLongOutageAndRestart(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "state.db")
	store, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: "viewer", Username: "viewer", PasswordHash: "fixture", Role: "viewer"}
	cam := model.Camera{ID: "one", Name: "Fixture", Path: "livedock-one", Enabled: true}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateCamera(ctx, cam, model.EncryptedSource{URL: []byte("fixture")}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetPermissions(ctx, user.ID, []string{cam.ID}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetPermissions(ctx, user.ID, nil); err != nil {
		t.Fatal(err)
	}
	items, err := store.PendingMediaRevocations(ctx)
	if err != nil || len(items) != 1 {
		t.Fatalf("want one durable revocation: %v %v", items, err)
	}
	revocation := items[0]
	old := revocation.Cutoff.Add(-time.Second)
	newer := revocation.Cutoff.Add(time.Second)
	logger := slog.New(slog.DiscardHandler)
	api := &fakeAPI{byProtocol: map[string][]Session{
		"rtspsessions": {
			{ID: "old-main", User: "VIEWER", Path: cam.Path, Created: old},
			{ID: "old-sub", User: "viewer", Path: cam.Path + "-sub", Created: old},
			{ID: "early-new", User: "viewer", Path: cam.Path, Created: old},
			{ID: "new", User: "viewer", Path: cam.Path, Created: newer},
			{ID: "different-camera", User: "viewer", Path: "livedock-two", Created: old},
			{ID: "different-user", User: "other", Path: cam.Path, Created: old},
		},
	}}
	rec := NewReconciler(store, api, nil, logger, nil)
	now := revocation.Cutoff.Add(10 * time.Minute)
	if err := rec.processMedia(ctx, now, false, false); err != nil {
		t.Fatal(err)
	}
	if len(api.kicked) != 0 {
		t.Fatal("outage pass attempted kicks")
	}
	if allowed, err := store.AdmitMediaRead(ctx, "denied", user, nil, cam, cam.Path); allowed || err != nil {
		t.Fatalf("new read allowed during revocation: %v %v", allowed, err)
	}
	if err := store.SetPermissions(ctx, user.ID, []string{cam.ID}); err != nil {
		t.Fatal(err)
	}
	if ok, err := store.AdmitMediaRead(ctx, "early-new", user, nil, cam, cam.Path); err != nil || !ok {
		t.Fatalf("re-authorized read not recorded: %v %v", ok, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	rec = NewReconciler(reopened, api, nil, logger, nil)
	if n, oldest, err := reopened.MediaRevocationSummary(ctx); err != nil || n != 1 || !oldest.Equal(revocation.Oldest) {
		t.Fatalf("pending state lost on reopen: %d %v %v", n, oldest, err)
	}
	api.keepKicked = true
	if err := rec.processMedia(ctx, now, true, false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(api.kicked, []string{"old-main", "old-sub"}) {
		t.Fatalf("unexpected selective kicks: %v", api.kicked)
	}
	api.listError = ErrNotFound
	if err := rec.processMedia(ctx, now.Add(5*time.Second), true, false); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := reopened.MediaRevocationSummary(ctx); n != 1 {
		t.Fatal("kick response or missing list endpoint cleared the pending scope")
	}
	api.listError = nil
	api.keepKicked = false
	for pass := 2; pass <= 4; pass++ {
		if err := rec.processMedia(ctx, now.Add(time.Duration(pass)*controlInterval), true, false); err != nil {
			t.Fatal(err)
		}
		if n, _, _ := reopened.MediaRevocationSummary(ctx); (n == 0) != (pass == 4) {
			t.Fatalf("unexpected pending count after pass %d: %d", pass, n)
		}
	}
	if len(api.byProtocol["rtspsessions"]) != 4 {
		t.Fatal("unrelated or reauthorized sessions were lost")
	}
}

func TestRetiredBrowserGrantKicksOnlyHLSAndWHEP(t *testing.T) {
	ctx := t.Context()
	store, err := database.Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	user := model.User{ID: "viewer", Username: "viewer", PasswordHash: "fixture", Role: "admin"}
	cam := model.Camera{ID: "one", Name: "Fixture", Path: "livedock-one", Enabled: true}
	now := time.Now()
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateCamera(ctx, cam, model.EncryptedSource{URL: []byte("fixture")}); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"first", "second"} {
		if err := store.CreateSession(ctx, model.Session{TokenHash: s, UserID: user.ID, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
		if ok, err := store.RegisterMediaGrant(ctx, "pb_"+s, s, user.ID, cam.ID, cam.Path); err != nil || !ok {
			t.Fatalf("could not register %s: %v %v", s, ok, err)
		}
	}
	if err := store.DeleteSession(ctx, "first"); err != nil {
		t.Fatal(err)
	}
	api := &fakeAPI{byProtocol: map[string][]Session{
		"rtspsessions":   {{ID: "another-transport", User: "pb_first", Path: cam.Path}},
		"hlssessions":    {{ID: "retired-hls", User: "pb_first", Path: cam.Path}, {ID: "valid-hls", User: "pb_second", Path: cam.Path}},
		"webrtcsessions": {{ID: "retired-whep", User: "pb_first", Path: cam.Path}, {ID: "valid-whep", User: "pb_second", Path: cam.Path}},
	}}
	rec := NewReconciler(store, api, nil, slog.New(slog.DiscardHandler), nil)
	if err := rec.processMedia(ctx, now.Add(time.Minute), true, false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(api.kicked, []string{"retired-hls", "retired-whep"}) {
		t.Fatalf("unexpected kicks: %v", api.kicked)
	}
}
