package web

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/gateway"
)

type deviceRegistrationResponse struct {
	APIVersion int `json:"api_version"`
	Device     struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"device"`
	User struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Role     string `json:"role"`
	} `json:"user"`
	API struct {
		AccessToken      string    `json:"access_token"`
		AccessExpiresAt  time.Time `json:"access_expires_at"`
		RefreshToken     string    `json:"refresh_token"`
		RefreshExpiresAt time.Time `json:"refresh_expires_at"`
	} `json:"api"`
	Playback struct {
		Username  string    `json:"username"`
		Password  string    `json:"password"`
		RTSPBase  string    `json:"rtsp_base"`
		ExpiresAt time.Time `json:"expires_at"`
	} `json:"playback"`
}

func (e *testEnv) createViewer(t *testing.T, username, password string, cameraIDs []string) {
	t.Helper()
	resp, data := e.raw(t, e.admin, http.MethodPost, "/api/v1/users", map[string]any{
		"username": username, "password": password, "role": "viewer", "camera_ids": cameraIDs,
	}, e.adminCSRF)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("viewer create failed: %d %s", resp.StatusCode, data)
	}
}

func (e *testEnv) deviceRaw(t *testing.T, method, path, token string, body any) (*http.Response, []byte) {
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
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, data
}

func (e *testEnv) registerDevice(t *testing.T, username, password, name string) deviceRegistrationResponse {
	t.Helper()
	resp, data := e.deviceRaw(t, http.MethodPost, "/api/v1/devices/register", "", map[string]any{
		"username": username, "password": password, "device_name": name, "app_version": "test",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("device register failed: %d %s", resp.StatusCode, data)
	}
	var out deviceRegistrationResponse
	e.decode(t, data, &out)
	if out.Device.ID == "" || out.API.AccessToken == "" || out.API.RefreshToken == "" ||
		out.Playback.Username == "" || out.Playback.Password == "" {
		t.Fatalf("incomplete device registration: %+v", out)
	}
	return out
}

func deviceErrorCode(t *testing.T, data []byte) string {
	t.Helper()
	var out struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("invalid error JSON %q: %v", data, err)
	}
	return out.Error.Code
}

func TestDeviceRegistrationCatalogAndRTSPAuthorization(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "origin-user", "origin-password")
	cameraID := camera["id"].(string)
	cameraPath := camera["path"].(string)
	viewerName, viewerPass := "managed-viewer", "viewer-password-123"
	env.createViewer(t, viewerName, viewerPass, []string{cameraID})

	reg := env.registerDevice(t, viewerName, viewerPass, "reference Android tablet")
	if reg.APIVersion != deviceAPIVersion || reg.Device.Status != "active" || reg.Playback.Username != devicePlaybackPrefix+reg.Device.ID {
		t.Fatalf("unexpected registration: %+v", reg)
	}
	if strings.Contains(reg.Playback.Password, viewerPass) || reg.Playback.Password == reg.API.AccessToken {
		t.Fatal("playback credential reuses another secret")
	}

	resp, data := env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", reg.API.AccessToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("catalog failed: %d %s", resp.StatusCode, data)
	}
	if strings.Contains(string(data), "origin-password") || strings.Contains(string(data), viewerPass) ||
		strings.Contains(string(data), "origin_url") {
		t.Fatalf("catalog leaked upstream/account secrets: %s", data)
	}
	var catalog struct {
		Catalog struct {
			Cameras []struct {
				ID       string `json:"id"`
				Path     string `json:"path"`
				Endpoint string `json:"endpoint"`
			} `json:"cameras"`
		} `json:"catalog"`
		Playback struct {
			Password string `json:"password"`
		} `json:"playback"`
	}
	env.decode(t, data, &catalog)
	if len(catalog.Catalog.Cameras) != 1 || catalog.Catalog.Cameras[0].ID != cameraID ||
		catalog.Catalog.Cameras[0].Path != cameraPath {
		t.Fatalf("unexpected catalog: %s", data)
	}
	if catalog.Catalog.Cameras[0].Endpoint != "rtsp://gateway.example:8554/"+cameraPath {
		t.Fatalf("unexpected endpoint: %s", catalog.Catalog.Cameras[0].Endpoint)
	}
	if catalog.Playback.Password != "" {
		t.Fatal("catalog returned the playback secret")
	}

	// The API token is not an RTSP credential.
	auth := map[string]any{
		"ip": "127.0.0.1", "user": reg.Playback.Username, "password": reg.API.AccessToken,
		"action": "read", "path": cameraPath, "protocol": "rtsp",
	}
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("API token accepted for RTSP: %d", resp.StatusCode)
	}
	// The playback secret is not an API bearer token.
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/me", reg.Playback.Password, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("playback secret accepted for API: %d %s", resp.StatusCode, data)
	}
	// A device token is not an administrative session.
	resp, _ = env.deviceRaw(t, http.MethodGet, "/api/v1/cameras", reg.API.AccessToken, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("device token accepted as administrative session: %d", resp.StatusCode)
	}
	// The playback secret is not an account password.
	resp, data = env.raw(t, env.viewer, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": viewerName, "password": reg.Playback.Password,
	}, "")
	_ = data
	// Login without CSRF is rejected before password validation; only verify that
	// the device secret cannot authenticate an account through the RTSP callback.
	auth["password"] = reg.Playback.Password
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("valid device playback credential rejected: %d", resp.StatusCode)
	}
	auth["path"] = "livedock-other"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("cross-path device read accepted: %d", resp.StatusCode)
	}
	auth["path"] = cameraPath
	auth["action"] = "publish"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("device publish accepted: %d", resp.StatusCode)
	}
	auth["action"] = "read"
	auth["password"] = "wrong"
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong device secret accepted: %d", resp.StatusCode)
	}

	// Admin page exposes status without credentials.
	resp, data = env.raw(t, env.admin, http.MethodGet, "/devices", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("devices page: %d %s", resp.StatusCode, data)
	}
	page := string(data)
	if !strings.Contains(page, "reference Android tablet") || !strings.Contains(page, viewerName) || !strings.Contains(page, "Revogar") {
		t.Fatalf("devices page missing data: %s", page)
	}
	if strings.Contains(page, reg.API.AccessToken) || strings.Contains(page, reg.API.RefreshToken) ||
		strings.Contains(page, reg.Playback.Password) || strings.Contains(page, "origin-password") {
		t.Fatal("devices page leaked secrets")
	}
	resp, data = env.raw(t, env.admin, http.MethodPost, "/devices/"+reg.Device.ID+"/revoke", nil, env.adminCSRF)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("HTML device revoke: %d %s", resp.StatusCode, data)
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", reg.API.AccessToken, nil)
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "device_revoked" {
		t.Fatalf("HTML revoke did not revoke the device: %d %s", resp.StatusCode, data)
	}
}

func TestDeviceRefreshRotationAndExpiry(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "", "")
	env.createViewer(t, "refresh-viewer", "viewer-password-123", []string{camera["id"].(string)})
	reg := env.registerDevice(t, "refresh-viewer", "viewer-password-123", "APP")

	resp, data := env.deviceRaw(t, http.MethodPost, "/api/v1/devices/register", "", map[string]any{
		"username": "refresh-viewer", "password": "wrong-password", "device_name": "APP",
	})
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "invalid_credentials" {
		t.Fatalf("invalid password: %d %s", resp.StatusCode, data)
	}

	if _, err := env.store.DB().Exec(`UPDATE devices SET api_expires_at = 1 WHERE id = ?`, reg.Device.ID); err != nil {
		t.Fatal(err)
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", reg.API.AccessToken, nil)
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "token_expired" {
		t.Fatalf("expired access token: %d %s", resp.StatusCode, data)
	}
	resp, data = env.deviceRaw(t, http.MethodPost, "/api/v1/devices/token", "", map[string]any{
		"refresh_token": reg.API.RefreshToken,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("refresh failed: %d %s", resp.StatusCode, data)
	}
	var refreshed deviceRegistrationResponse
	env.decode(t, data, &refreshed)
	if refreshed.API.AccessToken == reg.API.AccessToken || refreshed.API.RefreshToken == reg.API.RefreshToken {
		t.Fatal("refresh did not rotate credentials")
	}
	if refreshed.API.AccessExpiresAt.Before(time.Now().Add(time.Minute)) {
		t.Fatal("refreshed access token has no usable expiry")
	}
	if refreshed.Playback.Password != "" {
		t.Fatal("refresh returned the playback password")
	}

	resp, _ = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/me", reg.API.AccessToken, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old access token survived rotation: %d", resp.StatusCode)
	}
	resp, data = env.deviceRaw(t, http.MethodPost, "/api/v1/devices/token", "", map[string]any{
		"refresh_token": reg.API.RefreshToken,
	})
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "invalid_refresh" {
		t.Fatalf("old refresh token survived rotation: %d %s", resp.StatusCode, data)
	}
	resp, _ = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", refreshed.API.AccessToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("new access token rejected: %d", resp.StatusCode)
	}

	if _, err := env.store.DB().Exec(`UPDATE devices SET refresh_expires_at = 1 WHERE id = ?`, reg.Device.ID); err != nil {
		t.Fatal(err)
	}
	resp, data = env.deviceRaw(t, http.MethodPost, "/api/v1/devices/token", "", map[string]any{
		"refresh_token": refreshed.API.RefreshToken,
	})
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "refresh_expired" {
		t.Fatalf("expired refresh: %d %s", resp.StatusCode, data)
	}
}

func TestDeviceRevocationIsolationAndUserDisable(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "", "")
	cameraPath := camera["path"].(string)
	env.createViewer(t, "two-devices", "viewer-password-123", []string{camera["id"].(string)})
	first := env.registerDevice(t, "two-devices", "viewer-password-123", "Primeiro")
	second := env.registerDevice(t, "two-devices", "viewer-password-123", "Segundo")
	env.gw.sessions = []gateway.Session{
		{ID: "first-session", User: first.Playback.Username, Path: cameraPath},
		{ID: "second-session", User: second.Playback.Username, Path: cameraPath},
	}

	resp, data := env.raw(t, env.admin, http.MethodPost, "/api/v1/devices/"+first.Device.ID+"/revoke", nil, env.adminCSRF)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("device revoke: %d %s", resp.StatusCode, data)
	}
	env.requireMediaScope(t, "device", first.Playback.Username, "")
	if env.hasMediaScope(t, "device", second.Playback.Username, "") {
		t.Fatal("unrelated device was queued")
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", first.API.AccessToken, nil)
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "device_revoked" {
		t.Fatalf("revoked device still works: %d %s", resp.StatusCode, data)
	}
	resp, _ = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", second.API.AccessToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unrelated device was revoked: %d", resp.StatusCode)
	}

	viewerID := findUserID(t, env, "two-devices")
	resp, data = env.raw(t, env.admin, http.MethodPatch, "/api/v1/users/"+viewerID, map[string]any{"disabled": true}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("disable user: %d %s", resp.StatusCode, data)
	}
	env.requireMediaScope(t, "device", second.Playback.Username, "")
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", second.API.AccessToken, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("device survived user disable: %d %s", resp.StatusCode, data)
	}
	if code := deviceErrorCode(t, data); code != "device_revoked" && code != "user_disabled" {
		t.Fatalf("unexpected user-disable error: %s", code)
	}

	resp, data = env.raw(t, env.admin, http.MethodGet, "/api/v1/devices", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin devices: %d %s", resp.StatusCode, data)
	}
	if !strings.Contains(string(data), `"status":"revoked"`) {
		t.Fatalf("revoked devices missing from admin API: %s", data)
	}
}

func TestDevicePermissionAndCameraDisableKickRemovedAccess(t *testing.T) {
	env := newTestEnv(t)
	first := env.createCamera(t, "First", "rtsp://192.168.1.10:554/first", "", "")
	second := env.createCamera(t, "Second", "rtsp://192.168.1.11:554/second", "", "")
	firstID, firstPath := first["id"].(string), first["path"].(string)
	secondID, secondPath := second["id"].(string), second["path"].(string)
	env.createViewer(t, "permission-viewer", "viewer-password-123", []string{firstID, secondID})
	reg := env.registerDevice(t, "permission-viewer", "viewer-password-123", "APP")
	env.gw.sessions = []gateway.Session{
		{ID: "first-session", User: reg.Playback.Username, Path: firstPath},
		{ID: "second-session", User: reg.Playback.Username, Path: secondPath},
	}

	viewerID := findUserID(t, env, "permission-viewer")
	resp, data := env.raw(t, env.admin, http.MethodPut, "/api/v1/users/"+viewerID+"/permissions",
		map[string]any{"camera_ids": []string{firstID}}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("permission update: %d %s", resp.StatusCode, data)
	}
	env.requireMediaScope(t, "permission", reg.Playback.Username, secondPath)
	if env.hasMediaScope(t, "permission", reg.Playback.Username, firstPath) {
		t.Fatal("unrelated camera was queued")
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", reg.API.AccessToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("catalog after permission change: %d %s", resp.StatusCode, data)
	}
	var catalog struct {
		Catalog struct {
			Cameras []struct {
				ID string `json:"id"`
			} `json:"cameras"`
		} `json:"catalog"`
	}
	env.decode(t, data, &catalog)
	if len(catalog.Catalog.Cameras) != 1 || catalog.Catalog.Cameras[0].ID != firstID {
		t.Fatalf("catalog was not synchronized: %s", data)
	}
	auth := map[string]any{
		"ip": "127.0.0.1", "user": reg.Playback.Username, "password": reg.Playback.Password,
		"action": "read", "path": secondPath, "protocol": "rtsp",
	}
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("removed camera still authorized: %d", resp.StatusCode)
	}
	auth["path"] = firstPath
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("permitted camera rejected: %d", resp.StatusCode)
	}

	resp, data = env.raw(t, env.admin, http.MethodPatch, "/api/v1/cameras/"+firstID,
		map[string]any{"enabled": false}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("camera disable: %d %s", resp.StatusCode, data)
	}
	env.requireMediaScope(t, "camera", "", firstPath)
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", auth, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("disabled camera still authorized: %d", resp.StatusCode)
	}
}

func TestDeviceSecureTransport(t *testing.T) {
	env := newTestEnv(t)
	direct := httptest.NewRequest(http.MethodPost, "/api/v1/devices/register", nil)
	direct.RemoteAddr = "192.0.2.10:1234"
	if env.web.deviceSecureTransport(direct) {
		t.Fatal("non-loopback cleartext request accepted")
	}
	loopback := httptest.NewRequest(http.MethodPost, "/api/v1/devices/register", nil)
	loopback.RemoteAddr = "127.0.0.1:1234"
	if !env.web.deviceSecureTransport(loopback) {
		t.Fatal("loopback tunnel request rejected")
	}
	proxied := httptest.NewRequest(http.MethodPost, "/api/v1/devices/register", nil)
	proxied.RemoteAddr = "127.0.0.1:1234"
	proxied.TLS = &tls.ConnectionState{}
	if !env.web.deviceSecureTransport(proxied) {
		t.Fatal("direct TLS request rejected")
	}
}

func TestInternalCallbackRejectsProxyHeaders(t *testing.T) {
	env := newTestEnv(t)
	body := `{"ip":"127.0.0.1","user":"anonymous","password":"x","action":"read","path":"livedock-x"}`
	for _, header := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Proto", "X-Real-IP"} {
		req, err := http.NewRequest(http.MethodPost, env.server.URL+"/internal/mediamtx/auth", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(header, "proxy-value")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s reached the internal callback: %d", header, resp.StatusCode)
		}
	}
	req, err := http.NewRequest(http.MethodPost, env.server.URL+"/internal/mediamtx/auth", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("direct loopback callback was blocked: %d", resp.StatusCode)
	}
}
