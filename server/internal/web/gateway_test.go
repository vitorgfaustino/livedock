package web

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestGatewayOperationalDetailsAreAdminOnly(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.0.2.1/demo", "private-fixture-user", "private-fixture-password")
	env.createViewerWithCamera(t, camera["id"].(string), "viewer", "viewer-password-123")
	if err := env.store.SetCameraEnabled(t.Context(), camera["id"].(string), false); err != nil {
		t.Fatal(err)
	}
	env.gw.pingError = errors.New("private fixture cause")
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		env.rec.Run(ctx)
	}()
	defer func() { cancel(); <-done }()
	deadline := time.After(2 * time.Second)
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for env.rec.ControlStatus().CheckedAt.IsZero() {
		select {
		case <-deadline:
			t.Fatal("worker did not sample health")
		case <-ticker.C:
		}
	}
	for _, route := range []string{"/gateway", "/gateway/status", "/cameras"} {
		resp, body := env.raw(t, env.admin, http.MethodGet, route, nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("admin status %s: %d", route, resp.StatusCode)
		}
		for _, want := range []string{"Degradado", "controle de sessões de mídia está indisponível", "Revogações pendentes", "Pendência crítica mais antiga", "Distribuição de mídia"} {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s lacks %q", route, want)
			}
		}
		for _, forbidden := range []string{"private fixture cause", "private-fixture-password", "playback_password_hash"} {
			if strings.Contains(string(body), forbidden) {
				t.Errorf("%s exposes %q", route, forbidden)
			}
		}
	}
	resp, body := env.raw(t, env.admin, http.MethodGet, "/api/v1/gateway/status", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"pending_revocations":1`) ||
		!strings.Contains(string(body), `"control_unavailable_since"`) {
		t.Fatalf("admin API status: %d %s", resp.StatusCode, body)
	}
	if strings.Contains(string(body), "private fixture cause") || strings.Contains(string(body), camera["path"].(string)) {
		t.Fatal("operational API exposed diagnostic or scope detail")
	}
	for _, route := range []string{"/gateway/status", "/api/v1/gateway/status"} {
		resp, body := env.raw(t, env.viewer, http.MethodGet, route, nil, "")
		if resp.StatusCode != http.StatusForbidden || strings.Contains(string(body), "Revogações pendentes") || strings.Contains(string(body), "pending_revocations") {
			t.Errorf("viewer accessed %s: %d", route, resp.StatusCode)
		}
	}
	resp, _ = env.raw(t, newClient(t), http.MethodGet, "/healthz", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Control API outage changed Server healthcheck: %d", resp.StatusCode)
	}
}
