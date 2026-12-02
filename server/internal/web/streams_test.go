package web

import (
	"net/http"
	"strings"
	"testing"
)

func (e *testEnv) createCameraWithStreams(t *testing.T, name, mainURL, mainUser, mainPass, subURL, subUser, subPass string) map[string]any {
	t.Helper()
	resp, data := e.raw(t, e.admin, http.MethodPost, "/api/v1/cameras", map[string]any{
		"name": name,
		"main": map[string]any{"url": mainURL, "username": mainUser, "password": mainPass},
		"sub":  map[string]any{"url": subURL, "username": subUser, "password": subPass},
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

func TestCameraMainSubAPIAndCatalog(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCameraWithStreams(t, "Duplex",
		"rtsp://192.0.2.10:554/main", "main-user", "main-pass",
		"rtsp://192.0.2.10:554/sub", "sub-user", "sub-pass")
	main, _ := camera["main"].(map[string]any)
	sub, _ := camera["sub"].(map[string]any)
	if main == nil || sub == nil {
		t.Fatalf("missing stream metadata: %v", camera)
	}
	mainPath, _ := main["path"].(string)
	subPath, _ := sub["path"].(string)
	if mainPath == "" || subPath == "" || mainPath == subPath {
		t.Fatalf("invalid stream paths: main=%q sub=%q", mainPath, subPath)
	}
	if camera["path"] != mainPath {
		t.Fatalf("legacy path should be MAIN: %v", camera)
	}
	if !strings.HasSuffix(subPath, "-sub") {
		t.Fatalf("SUB path should use the -sub suffix: %q", subPath)
	}

	resp, data := env.raw(t, env.admin, http.MethodGet, "/api/v1/monitor/cameras", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("monitor cameras: %d %s", resp.StatusCode, data)
	}
	if !strings.Contains(string(data), `"main_path":"`+mainPath+`"`) ||
		!strings.Contains(string(data), `"sub_path":"`+subPath+`"`) {
		t.Fatalf("monitor response lacks stream paths: %s", data)
	}

	// A viewer with permission and a separate device catalog both need the
	// stream metadata, while the legacy path/endpoint remain present.
	cameraID := camera["id"].(string)
	env.createViewerWithCamera(t, cameraID, "duplex-viewer", "duplex-viewer-password-123")
	resp, data = env.raw(t, env.admin, http.MethodGet, "/api/v1/cameras/"+cameraID, nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"has_sub":true`) {
		t.Fatalf("camera detail lacks SUB: %d %s", resp.StatusCode, data)
	}
}

func TestSubStreamPlaybackAndRevocation(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCameraWithStreams(t, "Duplex",
		"rtsp://192.0.2.10:554/main", "", "",
		"rtsp://192.0.2.10:554/sub", "", "")
	cameraID := camera["id"].(string)
	mainPath := camera["main"].(map[string]any)["path"].(string)
	subPath := camera["sub"].(map[string]any)["path"].(string)
	other := env.createCamera(t, "Câmera mantida", "rtsp://192.0.2.11:554/live", "", "")
	otherID := other["id"].(string)
	env.createViewerWithCamera(t, cameraID, "viewer-sub", "viewer-sub-password-123")
	upstream := newMediaUpstream(t)
	upstream.playlist = "#EXTM3U\n" + upstream.server.URL + "/" + subPath + "/segment0.ts\n"
	env.web.playback.hlsBase = upstream.server.URL

	for _, path := range []string{mainPath, subPath} {
		resp, body, _ := env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+path+"/index.m3u8", "", "", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("HLS %s: %d %s", path, resp.StatusCode, body)
		}
	}
	resp, body, _ := env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+subPath+"/index.m3u8", "", "", nil)
	if !strings.Contains(string(body), subPath) {
		t.Fatalf("playlist does not rewrite the SUB path: %s", body)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("SUB HLS: %d", resp.StatusCode)
	}

	// Removing the camera permission revokes grants for both paths.
	resp, _ = env.raw(t, env.admin, http.MethodPut, "/api/v1/users/"+
		env.userIDFor(t, "viewer-sub")+"/permissions", map[string]any{"camera_ids": []string{otherID}}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("permission update: %d", resp.StatusCode)
	}
	for _, path := range []string{mainPath, subPath} {
		resp, _, _ = env.mediaRequest(t, env.viewer, http.MethodGet, "/media/hls/"+path+"/index.m3u8", "", "", nil)
		if resp.StatusCode == http.StatusOK {
			t.Fatalf("playback survived permission removal for %s", path)
		}
	}
	resp, body = env.raw(t, env.viewer, http.MethodGet, "/api/v1/monitor/cameras", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), otherID) || strings.Contains(string(body), cameraID) {
		t.Fatalf("camera removal should not invalidate the web session: %d %s", resp.StatusCode, body)
	}
}

func (e *testEnv) userIDFor(t *testing.T, username string) string {
	t.Helper()
	user, err := e.store.GetUserByUsername(t.Context(), username)
	if err != nil {
		t.Fatal(err)
	}
	return user.ID
}

func TestCamerasPageHasListAndGridWithoutImages(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCameraWithStreams(t, "Grid Camera",
		"rtsp://192.0.2.10:554/main", "origin-user", "origin-password",
		"rtsp://192.0.2.10:554/sub", "origin-user", "origin-password")
	resp, body, _ := env.mediaRequest(t, env.admin, http.MethodGet, "/cameras", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cameras page: %d", resp.StatusCode)
	}
	text := string(body)
	for _, marker := range []string{
		`id="camera-list-view"`,
		`id="camera-grid-view"`,
		`camera-grid`,
		`cartões sem imagens`,
		`endpoints-dialog`,
		`data-copy-endpoint`,
		`action-menu-popover`,
		`popovertarget="actions-`,
		`role="menuitem"`,
		`id="camera-grid-view" class="camera-grid-view" aria-label="Grade de câmeras" hidden`,
		`Câmera`,
		`Streams`,
	} {
		if !strings.Contains(text, marker) {
			t.Fatalf("cameras page missing %q", marker)
		}
	}
	for _, forbidden := range []string{
		"Snapshot",
		"snapshot",
		"camera-thumb",
		"hls.min.js",
		"origin-password",
		"origin-user",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("cameras page still references %q", forbidden)
		}
	}
	resp, body, _ = env.mediaRequest(t, env.admin, http.MethodGet,
		"/cameras/"+camera["id"].(string)+"/delete", "", "", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Excluir câmera") {
		t.Fatalf("delete confirmation page: %d %s", resp.StatusCode, body)
	}
}

func TestLoginLoadsGlobalCleanupScript(t *testing.T) {
	env := newTestEnv(t)
	resp, body, _ := env.mediaRequest(t, env.viewer, http.MethodGet, "/login", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login page: %d", resp.StatusCode)
	}
	if !strings.Contains(string(body), "/static/web-init.js") {
		t.Fatal("login page does not load the global web-init script")
	}
}
