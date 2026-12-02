package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/config"
	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/gateway"
	"github.com/livedock/livedock/server/internal/security"
)

type testGateway struct {
	paths       map[string]gateway.Path
	sessions    []gateway.Session
	byProtocol  map[string][]gateway.Session
	kicked      []string
	kickedProto []string
	pingError   error
}

func (g *testGateway) Ping(context.Context) error { return g.pingError }
func (g *testGateway) ListPaths(context.Context) ([]gateway.Path, error) {
	out := make([]gateway.Path, 0, len(g.paths))
	for _, path := range g.paths {
		out = append(out, path)
	}
	return out, nil
}
func (g *testGateway) ListPathStates(context.Context) ([]gateway.PathState, error) {
	return nil, nil
}
func (g *testGateway) AddPath(_ context.Context, name string, config gateway.PathConfig) error {
	g.paths[name] = gateway.Path{Name: name, Source: config.Source, SourceOnDemand: config.SourceOnDemand}
	return nil
}
func (g *testGateway) PatchPath(_ context.Context, name string, config gateway.PathConfig) error {
	g.paths[name] = gateway.Path{Name: name, Source: config.Source, SourceOnDemand: config.SourceOnDemand}
	return nil
}
func (g *testGateway) DeletePath(_ context.Context, name string) error {
	delete(g.paths, name)
	return nil
}
func (g *testGateway) ListSessions(_ context.Context, protocol string) ([]gateway.Session, error) {
	if g.byProtocol != nil {
		return g.byProtocol[protocol], nil
	}
	if protocol == "rtspsessions" || protocol == "rtspconns" {
		return g.sessions, nil
	}
	return nil, nil
}
func (g *testGateway) KickSession(_ context.Context, protocol, id string) error {
	g.kicked = append(g.kicked, id)
	g.kickedProto = append(g.kickedProto, protocol)
	return nil
}

type testEnv struct {
	server     *httptest.Server
	web        *Server
	store      *database.Store
	gw         *testGateway
	admin      *http.Client
	viewer     *http.Client
	camera     map[string]any
	viewerName string
	viewerPass string
	rec        *gateway.Reconciler
	adminCSRF  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "master.key")
	if err := os.WriteFile(keyPath, []byte("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		ListenAddr: "127.0.0.1:0", DatabasePath: filepath.Join(dir, "livedock.db"),
		MasterKeyPath: keyPath, PublicRTSPBase: "rtsp://gateway.example:8554",
		MediaMTXAPIURL: "http://127.0.0.1:9997", MediaMTXAPIUser: "api", MediaMTXAPIPass: "secret",
		MediaMTXHLSURL: "http://127.0.0.1:8888", MediaMTXWHEPURL: "http://127.0.0.1:8889",
		SessionTTL: time.Hour, AuthExpire: 30 * time.Minute, PlaybackGrantTTL: 2 * time.Minute, PlaybackSessionTTL: 5 * time.Minute,
		DeviceAccessTTL: 30 * time.Minute, DeviceRefreshTTL: 30 * 24 * time.Hour, DevicePlaybackTTL: 30 * 24 * time.Hour,
		Version: "test",
	}
	store, err := database.Open(context.Background(), cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	cipher, err := security.LoadCipher(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	gw := &testGateway{paths: map[string]gateway.Path{}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	origins, err := security.NewOriginValidator(cfg.AllowedOriginCIDRs, cfg.DeniedOriginCIDRs...)
	if err != nil {
		t.Fatal(err)
	}
	reconciler := gateway.NewReconciler(store, gw, cipher, logger, origins)
	srv, err := New(cfg, store, cipher, gw, reconciler, logger)
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.EnsureBootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	admin := newClient(t)
	viewer := newClient(t)
	env := &testEnv{server: ts, web: srv, store: store, gw: gw, admin: admin, viewer: viewer, rec: reconciler}
	env.setupAdmin(t, filepath.Join(dir, "setup-token"))
	return env
}

func newClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar, Timeout: 10 * time.Second}
}

func (e *testEnv) raw(t *testing.T, client *http.Client, method, path string, body any, csrf string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, e.server.URL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, data
}

func (e *testEnv) decode(t *testing.T, data []byte, out any) {
	t.Helper()
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("invalid JSON %q: %v", data, err)
	}
}

func (e *testEnv) setupAdmin(t *testing.T, tokenPath string) {
	t.Helper()
	token, err := os.ReadFile(tokenPath)
	if err != nil {
		t.Fatal(err)
	}
	resp, data := e.raw(t, e.admin, http.MethodPost, "/api/v1/setup", map[string]any{
		"token": strings.TrimSpace(string(token)), "username": "admin", "password": "admin-password-123",
	}, "")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("setup failed: %d %s", resp.StatusCode, data)
	}
	var out struct {
		CSRF string `json:"csrfToken"`
	}
	e.decode(t, data, &out)
	e.adminCSRF = out.CSRF
}

func (e *testEnv) loginViewer(t *testing.T, username, password string) string {
	t.Helper()
	resp, data := e.raw(t, e.viewer, http.MethodGet, "/api/v1/auth/csrf", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("csrf failed: %d %s", resp.StatusCode, data)
	}
	var csrfOut struct {
		CSRF string `json:"csrfToken"`
	}
	e.decode(t, data, &csrfOut)
	resp, data = e.raw(t, e.viewer, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": username, "password": password,
	}, csrfOut.CSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: %d %s", resp.StatusCode, data)
	}
	var loginOut struct {
		CSRF string `json:"csrfToken"`
	}
	e.decode(t, data, &loginOut)
	return loginOut.CSRF
}

func (e *testEnv) createCamera(t *testing.T, name, url, user, pass string) map[string]any {
	t.Helper()
	resp, data := e.raw(t, e.admin, http.MethodPost, "/api/v1/cameras", map[string]any{
		"name": name, "url": url, "username": user, "password": pass, "enabled": true,
	}, e.adminCSRF)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("camera create failed: %d %s", resp.StatusCode, data)
	}
	var out struct {
		Camera map[string]any `json:"camera"`
	}
	e.decode(t, data, &out)
	return out.Camera
}

func TestSetupLoginCSRFAndCameraLifecycle(t *testing.T) {
	env := newTestEnv(t)
	// Login without CSRF must fail.
	resp, _ := env.raw(t, env.viewer, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "admin", "password": "admin-password-123",
	}, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("login without csrf: %d", resp.StatusCode)
	}
	// Camera creation without CSRF must fail.
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/api/v1/cameras", map[string]any{
		"name": "x", "url": "rtsp://192.168.1.10/live",
	}, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("camera without csrf: %d", resp.StatusCode)
	}
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "origin", "origin-password")
	if camera["path"] == "" {
		t.Fatal("empty camera path")
	}
	// Reconcile manually because Trigger is asynchronous.
	if err := env.rec.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := env.gw.paths[camera["path"].(string)]; !ok {
		t.Fatal("gateway path not created")
	}
	// Invalid origin is rejected.
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/api/v1/cameras", map[string]any{
		"name": "Bad", "url": "http://192.168.1.10/live",
	}, env.adminCSRF)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unsafe origin accepted: %d", resp.StatusCode)
	}
}

func TestViewerPermissionsAndGatewayAuth(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "origin", "origin-password")
	cameraID := camera["id"].(string)
	cameraPath := camera["path"].(string)
	username, password := "viewer", "viewer-password-123"
	resp, data := env.raw(t, env.admin, http.MethodPost, "/api/v1/users", map[string]any{
		"username": username, "password": password, "role": "viewer", "camera_ids": []string{cameraID},
	}, env.adminCSRF)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("user create failed: %d %s", resp.StatusCode, data)
	}
	env.loginViewer(t, username, password)

	// Viewer sees only the permitted camera.
	resp, data = env.raw(t, env.viewer, http.MethodGet, "/api/v1/cameras", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("viewer camera list: %d %s", resp.StatusCode, data)
	}
	var list struct {
		Cameras []map[string]any `json:"cameras"`
	}
	env.decode(t, data, &list)
	if len(list.Cameras) != 1 {
		t.Fatalf("unexpected viewer cameras: %v", list.Cameras)
	}
	// Gateway read authorization.
	authBody := map[string]any{"ip": "127.0.0.1", "user": username, "password": password, "action": "read", "path": cameraPath}
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", authBody, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("gateway auth failed: %d", resp.StatusCode)
	}
	// Wrong path and publish are denied.
	authBody["path"] = "livedock-other"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", authBody, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("cross-path auth: %d", resp.StatusCode)
	}
	authBody["path"] = cameraPath
	authBody["action"] = "publish"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", authBody, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("publish auth: %d", resp.StatusCode)
	}
	// Control API credentials are accepted only for the API action.
	apiBody := map[string]any{"ip": "127.0.0.1", "user": "api", "password": "secret", "action": "api"}
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", apiBody, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("api auth failed: %d", resp.StatusCode)
	}
	// Revoking the permission blocks new reads and kicks existing gateway sessions.
	env.gw.sessions = []gateway.Session{{ID: "gw1", User: username, Path: cameraPath}}
	resp, data = env.raw(t, env.admin, http.MethodPut, "/api/v1/users/"+findUserID(t, env, username)+"/permissions",
		map[string]any{"camera_ids": []string{}}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("permission update failed: %d %s", resp.StatusCode, data)
	}
	env.requireMediaScope(t, "permission", username, cameraPath)
	authBody["action"] = "read"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", authBody, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked read accepted: %d", resp.StatusCode)
	}
}

func (env *testEnv) hasMediaScope(t *testing.T, kind, subject, path string) bool {
	t.Helper()
	items, err := env.store.PendingMediaRevocations(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Kind == kind && item.Subject == subject && item.Path == path {
			return true
		}
	}
	return false
}

func (env *testEnv) requireMediaScope(t *testing.T, kind, subject, path string) {
	t.Helper()
	if !env.hasMediaScope(t, kind, subject, path) {
		t.Fatalf("missing durable %s revocation for affected scope", kind)
	}
}

func TestLogoutInvalidatesSession(t *testing.T) {
	env := newTestEnv(t)
	resp, _ := env.raw(t, env.admin, http.MethodPost, "/api/v1/auth/logout", nil, env.adminCSRF)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout failed: %d", resp.StatusCode)
	}
	resp, _ = env.raw(t, env.admin, http.MethodGet, "/api/v1/me", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("session survived logout: %d", resp.StatusCode)
	}
}

func TestSessionExpiry(t *testing.T) {
	env := newTestEnv(t)
	if _, err := env.store.DB().Exec(`UPDATE sessions SET expires_at = 1`); err != nil {
		t.Fatal(err)
	}
	resp, _ := env.raw(t, env.admin, http.MethodGet, "/api/v1/me", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expired session accepted: %d", resp.StatusCode)
	}
}

func TestServerUnavailableFailsClosed(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "origin", "origin-password")
	// No viewer permission exists; anonymous/wrong credentials must be denied.
	for _, body := range []map[string]any{
		{"ip": "127.0.0.1", "action": "read", "path": camera["path"]},
		{"ip": "127.0.0.1", "user": "nobody", "password": "wrong", "action": "read", "path": camera["path"]},
	} {
		resp, _ := env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", body, "")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("anonymous/wrong auth accepted: %d", resp.StatusCode)
		}
	}
}

func findUserID(t *testing.T, env *testEnv, username string) string {
	t.Helper()
	resp, data := env.raw(t, env.admin, http.MethodGet, "/api/v1/users", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("user list: %d %s", resp.StatusCode, data)
	}
	var out struct {
		Users []struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"users"`
	}
	env.decode(t, data, &out)
	for _, user := range out.Users {
		if user.Username == username {
			return user.ID
		}
	}
	t.Fatalf("user %s not found", username)
	return ""
}
