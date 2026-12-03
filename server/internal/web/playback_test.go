package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/gateway"
	"github.com/livedock/livedock/server/internal/model"
)

type mediaUpstream struct {
	server    *httptest.Server
	user      string
	pass      string
	patched   int
	deleted   int
	lastSDP   string
	lastPath  string
	playlist  string
	variant   string
	locations string
}

func newMediaUpstream(t *testing.T) *mediaUpstream {
	t.Helper()
	up := &mediaUpstream{}
	up.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || !strings.HasPrefix(user, playbackUserPrefix) || pass == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		up.user, up.pass = user, pass
		up.lastPath = r.URL.Path
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, ".m3u8"):
			cookie := r.Header.Get("Cookie")
			if !strings.Contains(cookie, "cookieCheck=1") {
				w.Header().Set("Set-Cookie", "cookieCheck=1; Path=/; HttpOnly; Secure; SameSite=None; Partitioned")
				http.Redirect(w, r, r.URL.Path+"?cookieCheck=1", http.StatusFound)
				return
			}
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			if !strings.Contains(cookie, "hlsSession=sess-1") {
				w.Header().Set("Set-Cookie", "hlsSession=sess-1; Path="+strings.TrimSuffix(r.URL.Path, "index.m3u8")+"; HttpOnly; Secure")
				_, _ = io.WriteString(w, up.playlist)
				return
			}
			if strings.HasSuffix(r.URL.Path, "main_stream.m3u8") {
				_, _ = io.WriteString(w, up.variant)
			} else {
				_, _ = io.WriteString(w, up.playlist)
			}
		case r.Method == http.MethodGet:
			if !strings.Contains(r.Header.Get("Cookie"), "hlsSession=sess-1") {
				http.Error(w, "session not found", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "video/mp2t")
			_, _ = io.WriteString(w, "segment-bytes")
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/whep"):
			body, _ := io.ReadAll(r.Body)
			up.lastSDP = string(body)
			up.locations = "/" + strings.TrimPrefix(strings.TrimSuffix(r.URL.Path, "/whep"), "/") + "/whep/upstream-1"
			w.Header().Set("Content-Type", "application/sdp")
			w.Header().Set("Location", up.locations)
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, "v=0\r\no=- 0 0 IN IP4 127.0.0.1\r\ns=answer\r\n")
		case r.Method == http.MethodPatch:
			up.patched++
			body, _ := io.ReadAll(r.Body)
			up.lastSDP = string(body)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodDelete:
			up.deleted++
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(up.server.Close)
	return up
}

func (e *testEnv) createViewerWithCamera(t *testing.T, cameraID, username, password string) string {
	t.Helper()
	resp, data := e.raw(t, e.admin, http.MethodPost, "/api/v1/users", map[string]any{
		"username": username, "password": password, "role": "viewer", "camera_ids": []string{cameraID},
	}, e.adminCSRF)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("viewer create failed: %d %s", resp.StatusCode, data)
	}
	return e.loginViewer(t, username, password)
}

func (e *testEnv) mediaRequest(t *testing.T, client *http.Client, method, path, csrf, contentType string, body []byte) (*http.Response, []byte, http.Header) {
	t.Helper()
	req, err := http.NewRequest(method, e.server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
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
	return resp, data, resp.Header
}

func TestMonitorPageAuthorizationAndNoExternalAssets(t *testing.T) {
	env := newTestEnv(t)
	anon := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, _ := anon.Get(env.server.URL + "/monitor")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
		t.Fatalf("anonymous monitor: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	env.createViewerWithCamera(t, camera["id"].(string), "viewer", "viewer-password-123")
	resp, body, _ := env.mediaRequest(t, env.viewer, http.MethodGet, "/monitor", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("monitor page: %d %s", resp.StatusCode, body)
	}
	text := string(body)
	if !strings.Contains(text, "Sintética A") || !strings.Contains(text, "/static/monitor.js") {
		t.Fatal("monitor page missing camera wiring")
	}
	if !strings.Contains(text, `rel="manifest" href="/static/livedock.webmanifest"`) {
		t.Fatal("monitor page missing the app manifest")
	}
	// The footer intentionally links to the planned public repository. It is
	// navigation, not a loaded asset; every other external URL remains rejected.
	textWithoutRepositoryLink := strings.ReplaceAll(text,
		`href="https://github.com/vitorgfaustino/livedock"`, "")
	if strings.Contains(textWithoutRepositoryLink, "http://") ||
		strings.Contains(textWithoutRepositoryLink, "https://") {
		t.Fatal("monitor page references an unexpected external URL")
	}
	if strings.Contains(text, `<script src="http`) || strings.Contains(text, `<link rel="stylesheet" href="http`) || strings.Contains(text, `<img src="http`) {
		t.Fatal("monitor page loads an external asset")
	}
	if !strings.Contains(resp.Header.Get("Content-Security-Policy"), "media-src 'self' blob:") {
		t.Fatal("CSP lacks local blob media")
	}
	if resp.Header.Get("Cache-Control") == "" || !strings.Contains(resp.Header.Get("Cache-Control"), "no-store") {
		t.Fatal("monitor page is cacheable")
	}
}

func TestMonitorAppManifestAndIconsArePublic(t *testing.T) {
	env := newTestEnv(t)
	client := &http.Client{}
	resp, body, _ := env.mediaRequest(t, client, http.MethodGet, "/static/livedock.webmanifest", "", "", nil)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/manifest+json" {
		t.Fatalf("manifest: status %d and type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	var manifest struct {
		StartURL string `json:"start_url"`
		Scope    string `json:"scope"`
		Display  string `json:"display"`
		Icons    []struct {
			Src     string `json:"src"`
			Sizes   string `json:"sizes"`
			Purpose string `json:"purpose"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil || manifest.StartURL != "/monitor" || manifest.Scope != "/" || manifest.Display != "standalone" {
		t.Fatalf("invalid manifest launch configuration: %v", err)
	}
	wanted := map[string]bool{"any/192x192": false, "any/512x512": false, "maskable/512x512": false}
	for _, icon := range manifest.Icons {
		if !strings.HasPrefix(icon.Src, "/static/branding/") {
			t.Fatalf("icon URL outside local branding assets: %q", icon.Src)
		}
		resp, body, _ := env.mediaRequest(t, client, http.MethodGet, icon.Src, "", "", nil)
		config, err := png.DecodeConfig(bytes.NewReader(body))
		if resp.StatusCode != http.StatusOK || err != nil || fmt.Sprintf("%dx%d", config.Width, config.Height) != icon.Sizes {
			t.Fatalf("invalid icon %q: status %d, dimensions %v, err %v", icon.Src, resp.StatusCode, config, err)
		}
		wanted[icon.Purpose+"/"+icon.Sizes] = true
	}
	for icon, present := range wanted {
		if !present {
			t.Errorf("missing icon %s", icon)
		}
	}
}

func TestHLSProxyRequiresSessionAndRewritesPlaylist(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	cameraID := camera["id"].(string)
	cameraPath := camera["path"].(string)
	upstream := newMediaUpstream(t)
	upstream.playlist = "#EXTM3U\nmain_stream.m3u8\n"
	upstream.variant = "#EXTM3U\n" + upstream.server.URL + "/" + cameraPath + "/segment0.ts\n"
	env.web.playback.hlsBase = upstream.server.URL

	env.createViewerWithCamera(t, cameraID, "viewer", "viewer-password-123")

	anonymous := newClient(t)
	resp, _, _ := env.mediaRequest(t, anonymous, http.MethodGet, "/media/hls/"+cameraPath+"/index.m3u8", "", "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous hls: %d", resp.StatusCode)
	}
	resp, body, _ := env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+cameraPath+"/index.m3u8", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("viewer hls: %d %s", resp.StatusCode, body)
	}
	if strings.Contains(string(body), "127.0.0.1") || strings.Contains(string(body), upstream.server.URL) {
		t.Fatalf("playlist leaks upstream: %s", body)
	}
	if resp.Header.Get("Set-Cookie") != "" {
		t.Fatal("proxy leaked an upstream media cookie")
	}
	resp, body, _ = env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+cameraPath+"/main_stream.m3u8", "", "", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "/media/hls/"+cameraPath+"/segment0.ts") {
		t.Fatalf("variant not rewritten: %d %s", resp.StatusCode, body)
	}
	resp, body, _ = env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+cameraPath+"/segment0.ts", "", "", nil)
	if resp.StatusCode != http.StatusOK || string(body) != "segment-bytes" {
		t.Fatalf("segment: %d %s", resp.StatusCode, body)
	}
	if upstream.user == "" || !strings.HasPrefix(upstream.user, playbackUserPrefix) {
		t.Fatal("playlist did not use an ephemeral playback user")
	}
	// The ephemeral credential must be accepted only for its camera path.
	authBody := map[string]any{"ip": "127.0.0.1", "user": upstream.user, "password": upstream.pass, "action": "read", "path": cameraPath}
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", authBody, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("playback grant auth: %d", resp.StatusCode)
	}
	authBody["path"] = "livedock-other"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", authBody, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("cross-path playback grant: %d", resp.StatusCode)
	}
	authBody["path"] = cameraPath
	authBody["password"] = "wrong"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", authBody, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong playback secret: %d", resp.StatusCode)
	}
}

func TestWHEPProxyLifecycleAndCSRF(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	cameraID := camera["id"].(string)
	cameraPath := camera["path"].(string)
	upstream := newMediaUpstream(t)
	env.web.playback.whepBase = upstream.server.URL

	viewerCSRF := env.createViewerWithCamera(t, cameraID, "viewer", "viewer-password-123")
	offer := []byte("v=0\r\no=- 0 0 IN IP4 127.0.0.1\r\ns=offer\r\n")
	resp, body, headers := env.mediaRequest(t, env.viewer, http.MethodPost, "/media/whep/"+cameraPath, "", "application/sdp", offer)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("whep without csrf: %d %s", resp.StatusCode, body)
	}
	resp, body, headers = env.mediaRequest(t, env.viewer, http.MethodPost, "/media/whep/"+cameraPath, viewerCSRF, "application/sdp", offer)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("whep start: %d %s", resp.StatusCode, body)
	}
	location := headers.Get("Location")
	if !strings.HasPrefix(location, "/media/whep/"+cameraPath+"/") {
		t.Fatalf("bad rewritten location: %q", location)
	}
	if strings.Contains(location, "upstream-1") {
		t.Fatal("location exposes the MediaMTX session identifier")
	}
	if strings.Contains(string(body), "upstream-1") || strings.Contains(upstream.user, "pb_") == false {
		t.Fatal("whep response exposes internal session data")
	}
	if upstream.lastSDP != string(offer) {
		t.Fatal("whep offer was not forwarded verbatim")
	}
	resp, body, _ = env.mediaRequest(t, env.viewer, http.MethodPatch, location, viewerCSRF, "application/sdp", []byte("v=0\r\na=ice\r\n"))
	if resp.StatusCode != http.StatusNoContent || upstream.patched != 1 {
		t.Fatalf("whep patch: %d %s patched=%d", resp.StatusCode, body, upstream.patched)
	}
	resp, _, _ = env.mediaRequest(t, env.viewer, http.MethodDelete, location, viewerCSRF, "", nil)
	if resp.StatusCode != http.StatusNoContent || upstream.deleted != 1 {
		t.Fatalf("whep delete: %d deleted=%d", resp.StatusCode, upstream.deleted)
	}
	resp, _, _ = env.mediaRequest(t, env.viewer, http.MethodDelete, location, viewerCSRF, "", nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("idempotent whep delete: %d", resp.StatusCode)
	}
}

func TestRevocationBlocksHLSAndKicksWebRTC(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	cameraID := camera["id"].(string)
	cameraPath := camera["path"].(string)
	upstream := newMediaUpstream(t)
	upstream.playlist = "#EXTM3U\nsegment0.ts\n"
	env.web.playback.hlsBase = upstream.server.URL
	env.web.playback.whepBase = upstream.server.URL

	viewerCSRF := env.createViewerWithCamera(t, cameraID, "viewer", "viewer-password-123")
	// Establish an HLS grant and a WHEP session.
	resp, _, _ := env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+cameraPath+"/index.m3u8", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("hls pre-revocation: %d", resp.StatusCode)
	}
	resp, _, headers := env.mediaRequest(t, env.viewer, http.MethodPost, "/media/whep/"+cameraPath, viewerCSRF, "application/sdp", []byte("v=0\r\n"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("whep pre-revocation: %d", resp.StatusCode)
	}
	_ = headers
	env.web.playback.mu.Lock()
	grants := make([]playbackGrant, 0, len(env.web.playback.grants))
	for _, grant := range env.web.playback.grants {
		grants = append(grants, *grant)
	}
	env.web.playback.mu.Unlock()
	if len(grants) == 0 {
		t.Fatal("no playback grants created")
	}
	env.gw.byProtocol = map[string][]gateway.Session{
		"webrtcsessions": {{ID: "webrtc-1", User: grants[0].ID, Path: cameraPath}},
		"hlssessions":    {{ID: "hls-1", User: grants[0].ID, Path: cameraPath}},
	}
	// Removing the permission kicks only media sessions for that camera.
	resp, data := env.raw(t, env.admin, http.MethodPut, "/api/v1/users/"+findUserID(t, env, "viewer")+"/permissions",
		map[string]any{"camera_ids": []string{}}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("permission update: %d %s", resp.StatusCode, data)
	}
	env.requireMediaScope(t, "web_grant", grants[0].ID, cameraPath)
	resp, _, _ = env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+cameraPath+"/index.m3u8", "", "", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("hls after revocation: %d", resp.StatusCode)
	}
	resp, _, _ = env.mediaRequest(t, env.viewer, http.MethodPost, "/media/whep/"+cameraPath, viewerCSRF, "application/sdp", []byte("v=0\r\n"))
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("whep after revocation: %d", resp.StatusCode)
	}
}

func TestDisabledUserCannotLoginOrKeepSession(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	viewerCSRF := env.createViewerWithCamera(t, camera["id"].(string), "viewer", "viewer-password-123")
	_ = viewerCSRF
	viewerID := findUserID(t, env, "viewer")
	resp, data := env.raw(t, env.admin, http.MethodPatch, "/api/v1/users/"+viewerID, map[string]any{"disabled": true}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("disable user: %d %s", resp.StatusCode, data)
	}
	resp, _ = env.raw(t, env.viewer, http.MethodGet, "/api/v1/me", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("disabled session survived: %d", resp.StatusCode)
	}
	fresh := newClient(t)
	_, csrfBody := env.raw(t, fresh, http.MethodGet, "/api/v1/auth/csrf", nil, "")
	var csrfOut struct {
		CSRF string `json:"csrfToken"`
	}
	env.decode(t, csrfBody, &csrfOut)
	resp, _ = env.raw(t, fresh, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "viewer", "password": "viewer-password-123",
	}, csrfOut.CSRF)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("disabled login: %d", resp.StatusCode)
	}
}

func TestSessionExpiryRevokesPlaybackGrants(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	cameraPath := camera["path"].(string)
	env.createViewerWithCamera(t, camera["id"].(string), "viewer", "viewer-password-123")
	var sessionHash string
	if err := env.store.DB().QueryRow(`SELECT s.token_hash FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.username = 'viewer' LIMIT 1`).Scan(&sessionHash); err != nil {
		t.Fatal(err)
	}
	id, _, err := env.web.playback.ensureGrant(t.Context(), findUserID(t, env, "viewer"), sessionHash, camera["id"].(string), cameraPath)
	if err != nil {
		t.Fatal(err)
	}
	env.web.playback.mu.Lock()
	if len(env.web.playback.grants) == 0 {
		env.web.playback.mu.Unlock()
		t.Fatal("grant missing")
	}
	env.web.playback.mu.Unlock()
	if _, err := env.store.DB().Exec(`UPDATE sessions SET expires_at = 1`); err != nil {
		t.Fatal(err)
	}
	resp, _ := env.raw(t, env.viewer, http.MethodGet, "/api/v1/me", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expired session: %d", resp.StatusCode)
	}
	env.requireMediaScope(t, "web_grant", id, cameraPath)
	if active, err := env.store.MediaGrantActive(t.Context(), id); err != nil || active {
		t.Fatalf("expired grant active=%v, error=%v", active, err)
	}
}

func TestPlaybackJSONDoesNotLeakSecrets(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "origin-user", "origin-pass")
	env.createViewerWithCamera(t, camera["id"].(string), "viewer", "viewer-password-123")
	resp, body, _ := env.mediaRequest(t, env.viewer, http.MethodGet, "/api/v1/monitor/cameras", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("monitor cameras: %d", resp.StatusCode)
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"origin-pass", "origin-user", "rtsp://", "password", "secret"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("monitor payload leaks %q: %s", forbidden, body)
		}
	}
}

func TestPlaybackGrantExpires(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	adminID := findUserID(t, env, "admin")
	var sessionHash string
	if err := env.store.DB().QueryRow(`SELECT token_hash FROM sessions WHERE user_id = ? LIMIT 1`, adminID).Scan(&sessionHash); err != nil {
		t.Fatal(err)
	}
	user, pass, err := env.web.playback.ensureGrant(t.Context(), adminID, sessionHash, camera["id"].(string), camera["path"].(string))
	if err != nil {
		t.Fatal(err)
	}
	env.web.playback.mu.Lock()
	env.web.playback.now = func() time.Time { return time.Now().Add(3 * time.Minute) }
	env.web.playback.mu.Unlock()
	if env.web.playback.validateGrant(user, pass, camera["path"].(string)) {
		t.Fatal("expired grant accepted")
	}
}

func TestSafeHLSRest(t *testing.T) {
	for _, value := range []string{"index.m3u8", "main_stream.m3u8", "abc_main_seg1.ts", "sub/dir/file.ts"} {
		if _, ok := safeHLSRest(value); !ok {
			t.Fatalf("valid HLS path rejected: %q", value)
		}
	}
	for _, value := range []string{"", "../index.m3u8", "a/../../b", "a//b", "a\\b", "a b", ".hidden", "a/../b"} {
		if _, ok := safeHLSRest(value); ok {
			t.Fatalf("unsafe HLS path accepted: %q", value)
		}
	}
}

func TestDisabledUserRevokesPlaybackSessions(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Sintética A", "rtsp://192.168.1.10:554/live", "", "")
	env.createViewerWithCamera(t, camera["id"].(string), "viewer", "viewer-password-123")
	var sessionHash string
	if err := env.store.DB().QueryRow(`SELECT s.token_hash FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.username = 'viewer' LIMIT 1`).Scan(&sessionHash); err != nil {
		t.Fatal(err)
	}
	userID := findUserID(t, env, "viewer")
	grantUser, _, err := env.web.playback.ensureGrant(t.Context(), userID, sessionHash, camera["id"].(string), camera["path"].(string))
	if err != nil {
		t.Fatal(err)
	}
	env.gw.byProtocol = map[string][]gateway.Session{
		"webrtcsessions": {{ID: "webrtc-disable", User: grantUser, Path: camera["path"].(string)}},
	}
	resp, data := env.raw(t, env.admin, http.MethodPatch, "/api/v1/users/"+userID, map[string]any{"disabled": true}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("disable user: %d %s", resp.StatusCode, data)
	}
	env.requireMediaScope(t, "web_grant", grantUser, camera["path"].(string))
	if active, err := env.store.MediaGrantActive(t.Context(), grantUser); err != nil || active {
		t.Fatalf("disabled user's grant active=%v, error=%v", active, err)
	}
}

func TestTrustedProxyClientIP(t *testing.T) {
	env := newTestEnv(t)
	trusted, err := parseCIDRs([]string{"10.0.0.0/8"})
	if err != nil {
		t.Fatal(err)
	}
	env.web.trustedProxies = trusted
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.1.2.3:4567"
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.1.2.3")
	if got := env.web.clientIP(req); got != "203.0.113.9" {
		t.Fatalf("trusted proxy IP: %q", got)
	}
	req.RemoteAddr = "198.51.100.5:4567"
	if got := env.web.clientIP(req); got != "198.51.100.5" {
		t.Fatalf("untrusted peer IP: %q", got)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestPlaybackOriginAndSchemeAcrossTunnelAndProxy(t *testing.T) {
	env := newTestEnv(t)
	env.web.cfg.SecureCookies = true
	trusted, err := parseCIDRs([]string{"192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	env.web.trustedProxies = trusted
	session := model.Session{CSRFToken: "csrf-value"}

	tunnel := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/media/whep/livedock-test", nil)
	tunnel.RemoteAddr = "127.0.0.1:41000"
	tunnel.Host = "127.0.0.1:8080"
	tunnel.Header.Set("X-CSRF-Token", "csrf-value")
	tunnel.Header.Set("Origin", "http://127.0.0.1:8080")
	if !env.web.playbackRequestAllowed(tunnel, session) {
		t.Fatal("HTTP SSH tunnel origin was rejected while SecureCookies is enabled")
	}

	proxied := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/media/whep/livedock-test", nil)
	proxied.RemoteAddr = "192.0.2.10:41000"
	proxied.Host = "livedock-dev.example"
	proxied.Header.Set("X-CSRF-Token", "csrf-value")
	proxied.Header.Set("Origin", "https://livedock-dev.example")
	proxied.Header.Set("X-Forwarded-Proto", "https")
	if !env.web.playbackRequestAllowed(proxied, session) {
		t.Fatal("HTTPS reverse proxy origin was rejected")
	}

	proxied.Host = "livedock-dev.example:443"
	if !env.web.playbackRequestAllowed(proxied, session) {
		t.Fatal("default HTTPS port in Host was rejected")
	}

	wrongScheme := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/media/whep/livedock-test", nil)
	wrongScheme.RemoteAddr = "192.0.2.10:41000"
	wrongScheme.Host = "livedock-dev.example"
	wrongScheme.Header.Set("X-CSRF-Token", "csrf-value")
	wrongScheme.Header.Set("Origin", "http://livedock-dev.example")
	wrongScheme.Header.Set("X-Forwarded-Proto", "https")
	if env.web.playbackRequestAllowed(wrongScheme, session) {
		t.Fatal("cleartext Origin was accepted behind an HTTPS proxy")
	}

	badCSRF := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/media/whep/livedock-test", nil)
	badCSRF.RemoteAddr = "127.0.0.1:41000"
	badCSRF.Host = "127.0.0.1:8080"
	badCSRF.Header.Set("Origin", "http://127.0.0.1:8080")
	if env.web.playbackRequestAllowed(badCSRF, session) {
		t.Fatal("request without CSRF was accepted")
	}
}

func TestWHEPManagerBindsPlaybackToWebSession(t *testing.T) {
	manager := newPlaybackManager("", "", time.Minute)
	id, err := manager.addWHEPSession("grant", "playback", "fixture", "owner", "livedock-1", "/livedock-1/whep/one")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := manager.whepSession(id, "livedock-1", "owner"); !ok {
		t.Fatal("owner cannot access its WHEP session")
	}
	if _, ok := manager.whepSession(id, "livedock-1", "different-session"); ok {
		t.Fatal("WHEP session was shared across browser sessions")
	}
}
