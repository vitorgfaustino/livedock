package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeLogLine(t *testing.T) {
	input := `time=2026-11-26T10:00:00Z level=INFO msg=request password=super-secret token=abc123 cookie="livedock_session=xyz" legacy_cookie="camdeck_session=abc" url=rtsp://user:pass@192.0.2.10/live authorization="Bearer abc.def"`
	got := sanitizeLogLine(input)
	for _, secret := range []string{"super-secret", "abc123", "livedock_session=xyz", "camdeck_session=abc", "user:pass", "abc.def"} {
		if strings.Contains(got, secret) {
			t.Fatalf("secret %q survived sanitization: %s", secret, got)
		}
	}
	if !strings.Contains(got, "password=[redacted]") || !strings.Contains(got, "rtsp://[redacted]@") {
		t.Fatalf("sanitization markers missing: %s", got)
	}
}

func TestLogsAdminOnlyAndFilters(t *testing.T) {
	env := newTestEnv(t)
	dir := t.TempDir()
	serverLog := filepath.Join(dir, "server.log")
	mediaLog := filepath.Join(dir, "mediamtx.log")
	if err := os.WriteFile(serverLog, []byte(
		"time=2026-11-26T10:00:00Z level=INFO msg=\"request\" password=server-secret\n"+
			"time=2026-11-26T10:01:00Z level=ERROR msg=\"boom\" token=server-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mediaLog, []byte(
		"2026/11/26 10:02:00 INF [RTSP] session started rtsp://user:pass@192.0.2.10/live\n"+
			"2026/11/26 10:03:00 WRN [HLS] slow segment\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env.web.cfg.LogFile = serverLog
	env.web.cfg.MediaMTXLogFile = mediaLog

	resp, body, _ := env.mediaRequest(t, env.admin, http.MethodGet, "/logs?service=all&severity=all&period=all&limit=200", "", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin logs: %d", resp.StatusCode)
	}
	text := string(body)
	if !strings.Contains(text, "LiveDock Server") || !strings.Contains(text, "MediaMTX") {
		t.Fatalf("logs page lacks service rows: %s", text)
	}
	for _, secret := range []string{"server-secret", "server-token", "user:pass"} {
		if strings.Contains(text, secret) {
			t.Fatalf("secret %q leaked in logs page", secret)
		}
	}
	if !strings.Contains(text, "ERROR") || !strings.Contains(text, "WARN") {
		t.Fatalf("severity labels missing: %s", text)
	}

	resp, body, _ = env.mediaRequest(t, env.admin, http.MethodGet, "/logs?service=mediamtx&severity=warn&period=all&limit=100&q=slow", "", "", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "slow segment") {
		t.Fatalf("filtered logs: %d %s", resp.StatusCode, body)
	}
	if strings.Contains(string(body), "session started") {
		t.Fatal("filter returned an excluded row")
	}

	camera := env.createCamera(t, "Logs viewer camera", "rtsp://192.0.2.10:554/live", "", "")
	env.createViewerWithCamera(t, camera["id"].(string), "logs-viewer", "logs-viewer-password-123")
	viewerClient := &http.Client{
		Jar:           env.viewer.Jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, body, _ = env.mediaRequest(t, viewerClient, http.MethodGet, "/logs", "", "", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("viewer logs: %d %s", resp.StatusCode, body)
	}
}

func TestLogoutClearsSessionAndCSRFCookies(t *testing.T) {
	env := newTestEnv(t)
	// Use the HTML form path with the CSRF field instead of the API JSON decoder.
	form := "csrf_token=" + env.adminCSRF
	req, err := http.NewRequest(http.MethodPost, env.server.URL+"/logout", strings.NewReader(form))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{
		Jar:           env.admin.Jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
		t.Fatalf("logout redirect: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	cookies := resp.Header.Values("Set-Cookie")
	if len(cookies) < 2 {
		t.Fatalf("logout did not clear both cookies: %v", cookies)
	}
	for _, cookie := range cookies {
		if !strings.Contains(cookie, "Max-Age=0") && !strings.Contains(cookie, "Expires=Thu, 01 Jan 1970") {
			t.Fatalf("cookie was not expired: %s", cookie)
		}
	}
	req, err = http.NewRequest(http.MethodGet, env.server.URL+"/cameras", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
		t.Fatalf("session survived logout: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestSanitizeLogURLsWithoutDisclosingQueryOrUserInfo(t *testing.T) {
	line := sanitizeLogLine("connected rtsp://fixture-private@camera.example/live?opaque=fixture-query")
	if strings.Contains(line, "fixture-private") || strings.Contains(line, "fixture-query") {
		t.Fatal("URL userinfo or query was retained")
	}
	if !strings.Contains(line, "camera.example/live") {
		t.Fatal("lost diagnostic URL components")
	}
}
