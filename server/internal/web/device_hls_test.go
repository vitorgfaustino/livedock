package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/livedock/livedock/server/internal/database"
)

func TestDeviceHLSAuthenticatesEachRequestWithIsolatedCookies(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.0.2.10/main", "", "")
	id, path := camera["id"].(string), camera["path"].(string)
	const viewer = "fixture-viewer"
	const password = "fixture-viewer-pass"
	env.createViewer(t, viewer, password, []string{id})
	first := env.registerDevice(t, viewer, password, "Synthetic one")
	second := env.registerDevice(t, viewer, password, "Synthetic two")
	var calls atomic.Int64
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		u, p, ok := r.BasicAuth()
		if !ok || !strings.HasPrefix(u, devicePlaybackPrefix) || p == first.API.AccessToken || p == second.API.AccessToken {
			t.Error("MediaMTX must receive a scoped upstream credential")
		}
		cookie, err := r.Cookie("hlsSession")
		if err == nil && cookie.Value != u {
			t.Error("upstream received another device's HLS session")
		}
		if strings.HasSuffix(r.URL.Path, "part.mp4") && err != nil {
			t.Error("segment lost its device's upstream cookie")
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "index.m3u8"):
			http.SetCookie(w, &http.Cookie{Name: "hlsSession", Value: u})
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			_, _ = io.WriteString(w, "#EXTM3U\n#EXT-X-MAP:URI=\"init.mp4\"\npart.mp4\n")
		case strings.HasSuffix(r.URL.Path, "unsafe.m3u8"):
			_, _ = io.WriteString(w, "#EXTM3U\nhttps://example.com/media.ts\n")
		case strings.HasSuffix(r.URL.Path, "redirect.m3u8"):
			http.Redirect(w, r, "https://example.com/", http.StatusFound)
		default:
			_, _ = io.WriteString(w, "fixture segment")
		}
	}))
	t.Cleanup(up.Close)
	env.web.playback.hlsBase = up.URL
	tls := httptest.NewTLSServer(env.web.Routes())
	t.Cleanup(tls.Close)
	mediaPath := "/api/v1/devices/media/hls/" + path + "/"
	req := func(token, file string, want int) {
		t.Helper()
		r, _ := http.NewRequest(http.MethodGet, tls.URL+mediaPath+file, nil)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := tls.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want || len(resp.Cookies()) != 0 || !strings.Contains(resp.Header.Get("Cache-Control"), "no-store") {
			t.Fatalf("media HTTP %d for %s, want %d and private no-store without cookies", resp.StatusCode, file, want)
		}
	}
	req("", "index.m3u8", http.StatusUnauthorized)
	req(first.Playback.Password, "index.m3u8", http.StatusUnauthorized)
	resp, _ := env.deviceRaw(t, http.MethodGet, mediaPath+"index.m3u8", first.API.AccessToken, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cleartext media: %d", resp.StatusCode)
	}
	req(first.API.AccessToken, "index.m3u8", http.StatusOK)
	req(second.API.AccessToken, "index.m3u8", http.StatusOK)
	req(first.API.AccessToken, "part.mp4", http.StatusOK)
	req(first.API.AccessToken, "unsafe.m3u8", http.StatusBadGateway)
	req(first.API.AccessToken, "redirect.m3u8", http.StatusBadGateway)
	req(first.API.AccessToken, "../other/index.m3u8", http.StatusForbidden)
	if err := env.store.RevokeDevice(t.Context(), first.Device.ID); err != nil {
		t.Fatal(err)
	}
	before := calls.Load()
	req(first.API.AccessToken, "part.mp4", http.StatusUnauthorized)
	if calls.Load() != before {
		t.Fatal("revoked device reached cached upstream session")
	}
	req(second.API.AccessToken, "part.mp4", http.StatusOK)
	resp, _ = env.raw(t, env.admin, http.MethodPut, "/api/v1/users/"+second.User.ID+"/permissions", map[string]any{"camera_ids": []string{}}, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("permission fixture: %d", resp.StatusCode)
	}
	before = calls.Load()
	req(second.API.AccessToken, "part.mp4", http.StatusForbidden)
	if calls.Load() != before {
		t.Fatal("removed permission reached cached upstream session")
	}
}

func TestMediaProtocolPolicyRequiresCoverageAndAppliesToEntrypoints(t *testing.T) {
	env := newTestEnv(t)
	if err := env.store.SetMediaProtocols(t.Context(), database.MediaProtocols{RTSP: true}); err != database.ErrMediaProtocolCoverage {
		t.Fatalf("coverage: %v", err)
	}
	if err := env.store.SetMediaProtocols(t.Context(), database.MediaProtocols{HLS: true, WebRTC: true}); err != nil {
		t.Fatal(err)
	}
	counts, err := env.store.MediaRevocationCounts(t.Context())
	if err != nil || counts.Critical != 1 {
		t.Fatalf("policy change must persist a critical scope: %+v (%v)", counts, err)
	}
	if err := env.store.SetMediaProtocols(t.Context(), database.MediaProtocols{HLS: true, RTSP: true, WebRTC: true}); err != database.ErrMediaProtocolPending {
		t.Fatalf("unconfirmed closure: %v", err)
	}
	r, _ := env.raw(t, env.admin, http.MethodPost, "/internal/mediamtx/auth", map[string]any{
		"action": "read", "protocol": "rtsp", "user": "synthetic",
	}, "")
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("disabled RTSP callback: %d", r.StatusCode)
	}
	device := env.registerDevice(t, "admin", "admin-password-123", "Synthetic")
	r, body := env.deviceRaw(t, http.MethodGet, "/api/v1/devices/catalog", device.API.AccessToken, nil)
	if r.StatusCode != 200 || !strings.Contains(string(body), `"protocols":{"hls":true,"rtsp":false,"webrtc":true}`) {
		t.Fatalf("protocols missing from device catalog (HTTP %d)", r.StatusCode)
	}
}
