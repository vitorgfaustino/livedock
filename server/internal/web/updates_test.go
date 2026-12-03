package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/updates"
	"github.com/livedock/livedock/server/internal/updates/updatestest"
)

type uploadedUpdateResponse struct {
	Update struct {
		ID            string `json:"id"`
		VersionName   string `json:"version_name"`
		VersionCode   int64  `json:"version_code"`
		Status        string `json:"status"`
		SHA256        string `json:"sha256"`
		FileAvailable bool   `json:"file_available"`
	} `json:"update"`
}

func configureUpdatePolicy(t *testing.T, env *testEnv) {
	t.Helper()
	env.web.updatePolicy = updates.Policy{
		PackageName:  "app.livedock.test",
		MinSDK:       31,
		MaxTargetSDK: 35,
		MaxBytes:     4 << 20,
	}
}

func testAPK(t *testing.T, manifest string) []byte {
	return testAPKPayload(t, manifest, "")
}

func testAPKPayload(t *testing.T, manifest, payload string) []byte {
	t.Helper()
	raw, err := updatestest.Manifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	apk, err := updatestest.Build(raw, payload)
	if err != nil {
		t.Fatal(err)
	}
	return apk
}

func uploadUpdate(t *testing.T, env *testEnv, apk []byte, notes string) (*http.Response, []byte) {
	return uploadUpdateConfirmed(t, env, apk, notes, true)
}

func uploadUpdateConfirmed(t *testing.T, env *testEnv, apk []byte, notes string, confirmed bool) (*http.Response, []byte) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("release_notes", notes); err != nil {
		t.Fatal(err)
	}
	if confirmed {
		if err := writer.WriteField("trust_confirmed", "true"); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile("file", "disposable.apk")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(apk); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, env.server.URL+"/api/v1/admin/updates", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", env.adminCSRF)
	resp, err := env.admin.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, data
}

func decodeUploaded(t *testing.T, data []byte) uploadedUpdateResponse {
	t.Helper()
	var out uploadedUpdateResponse
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("invalid upload response %q: %v", data, err)
	}
	return out
}

func TestAndroidUpdateUploadPublishDownloadWithdrawAndRevoke(t *testing.T) {
	env := newTestEnv(t)
	configureUpdatePolicy(t, env)
	apk := testAPK(t, "version3")

	resp, data := uploadUpdate(t, env, apk, "Primeira versão de teste")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload failed: %d %s", resp.StatusCode, data)
	}
	uploaded := decodeUploaded(t, data)
	if uploaded.Update.Status != "draft" || uploaded.Update.VersionCode != 3 || !uploaded.Update.FileAvailable {
		t.Fatalf("unexpected draft: %+v", uploaded.Update)
	}

	// HTML administration page must render the new draft.
	resp, page := env.raw(t, env.admin, http.MethodGet, "/updates", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(page), "Primeira versão de teste") {
		t.Fatalf("updates page failed: %d", resp.StatusCode)
	}
	for _, expected := range []string{
		"Responsabilidade do administrador",
		"Confirmo que o APK possui origem confiável",
		"não certifica sua autenticidade",
	} {
		if !strings.Contains(string(page), expected) {
			t.Fatalf("updates page missing %q", expected)
		}
	}
	if strings.Contains(string(page), "Certificado</dt>") {
		t.Fatal("updates page still claims a Server-verified certificate")
	}
	resp, data = env.raw(t, env.admin, http.MethodGet, "/api/v1/admin/updates", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), uploaded.Update.ID) {
		t.Fatalf("admin list failed: %d %s", resp.StatusCode, data)
	}
	if strings.Contains(string(data), "cert_fingerprint") || strings.Contains(string(data), `"validation"`) {
		t.Fatalf("admin API still exposes cryptographic claims: %s", data)
	}
	if !strings.Contains(string(data), "assinatura não verificada pelo Server") {
		t.Fatalf("admin API missing precise metadata summary: %s", data)
	}

	env.createViewer(t, "updates-viewer", "viewer-password-123", nil)
	device := env.registerDevice(t, "updates-viewer", "viewer-password-123", "updates tablet")
	token := device.API.AccessToken

	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates", token, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"update":null`) {
		t.Fatalf("expected no published update: %d %s", resp.StatusCode, data)
	}

	// Publishing requires CSRF.
	resp, _ = env.raw(t, env.admin, http.MethodPost, "/api/v1/admin/updates/"+uploaded.Update.ID+"/publish", nil, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("publish without csrf: %d", resp.StatusCode)
	}
	resp, data = env.raw(t, env.admin, http.MethodPost, "/api/v1/admin/updates/"+uploaded.Update.ID+"/publish", nil, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("publish failed: %d %s", resp.StatusCode, data)
	}

	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates", token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("device updates failed: %d %s", resp.StatusCode, data)
	}
	var check struct {
		Update struct {
			ID      string `json:"id"`
			SHA256  string `json:"sha256"`
			Version int64  `json:"version_code"`
		} `json:"update"`
		Available bool `json:"available"`
	}
	env.decode(t, data, &check)
	if check.Update.ID != uploaded.Update.ID || check.Update.SHA256 != uploaded.Update.SHA256 || check.Update.Version != 3 {
		t.Fatalf("unexpected update metadata: %s", data)
	}

	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates/"+uploaded.Update.ID+"/download", token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download failed: %d %s", resp.StatusCode, data)
	}
	if !bytes.Equal(data, apk) {
		t.Fatal("downloaded APK differs from uploaded bytes")
	}
	if resp.Header.Get("X-Checksum-SHA256") != uploaded.Update.SHA256 ||
		!strings.Contains(resp.Header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("missing download security headers: %+v", resp.Header)
	}

	// Range/resume support, authenticated on every request.
	req, _ := http.NewRequest(http.MethodGet,
		env.server.URL+"/api/v1/devices/updates/"+uploaded.Update.ID+"/download", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Range", "bytes=0-99")
	rangeResp, err := (&http.Client{Timeout: 10_000_000_000}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	rangeData, _ := io.ReadAll(rangeResp.Body)
	rangeResp.Body.Close()
	if rangeResp.StatusCode != http.StatusPartialContent || len(rangeData) != 100 {
		t.Fatalf("range download: %d bytes=%d", rangeResp.StatusCode, len(rangeData))
	}
	path := filepath.Join(env.web.artifacts.Root(), uploaded.Update.SHA256+".apk")
	corrupt := bytes.Clone(apk)
	corrupt[len(corrupt)/2] ^= 1
	for _, corrupted := range []bool{false, true} {
		if corrupted {
			if err := os.WriteFile(path, corrupt, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, check := range []struct {
			method, byteRange string
			okStatus          int
		}{
			{http.MethodHead, "", http.StatusOK},
			{http.MethodGet, "bytes=100-199", http.StatusPartialContent},
		} {
			req, err := http.NewRequest(check.method, env.server.URL+"/api/v1/devices/updates/"+uploaded.Update.ID+"/download", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Range", check.byteRange)
			resp, err := env.admin.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			want := check.okStatus
			if corrupted {
				want = http.StatusServiceUnavailable
			}
			if resp.StatusCode != want || (check.method == http.MethodHead && len(body) != 0) {
				t.Fatalf("%s %q corrupted=%v: got status %d, wanted %d (body length %d)", check.method, check.byteRange, corrupted, resp.StatusCode, want, len(body))
			}
		}
	}
	if err := os.WriteFile(path, apk, 0o600); err != nil {
		t.Fatal(err)
	}

	// Telemetry from the APP is inventory data, not proof of installation.
	resp, data = env.deviceRaw(t, http.MethodPost, "/api/v1/devices/update-status", token, map[string]any{
		"installed_version_name": "0.1.0-alpha.2", "installed_version_code": 2,
		"android_version": "12", "android_sdk": 31, "state": "update_available",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"status":"update_available"`) {
		t.Fatalf("status report failed: %d %s", resp.StatusCode, data)
	}
	resp, page = env.raw(t, env.admin, http.MethodGet, "/devices", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(page), `title="VersionCode 2">0.1.0-alpha.2</span>`) ||
		!strings.Contains(string(page), "Atualização disponível") {
		t.Fatalf("device inventory not rendered: %d", resp.StatusCode)
	}

	// Withdrawal blocks new downloads but does not uninstall anything.
	resp, data = env.raw(t, env.admin, http.MethodPost, "/api/v1/admin/updates/"+uploaded.Update.ID+"/withdraw", nil, env.adminCSRF)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("withdraw failed: %d %s", resp.StatusCode, data)
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates", token, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"update":null`) {
		t.Fatalf("withdrawn update still offered: %d %s", resp.StatusCode, data)
	}
	resp, _ = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates/"+uploaded.Update.ID+"/download", token, nil)
	if resp.StatusCode != http.StatusGone {
		t.Fatalf("withdrawn download status: %d", resp.StatusCode)
	}

	// Revoking the device ends all update access.
	resp, data = env.raw(t, env.admin, http.MethodPost, "/api/v1/devices/"+device.Device.ID+"/revoke", nil, env.adminCSRF)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke failed: %d %s", resp.StatusCode, data)
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates", token, nil)
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "device_revoked" {
		t.Fatalf("revoked device still authorized: %d %s", resp.StatusCode, data)
	}
}

func TestAndroidUpdateRejectsInvalidArtifactsAndVersionConflicts(t *testing.T) {
	env := newTestEnv(t)
	configureUpdatePolicy(t, env)

	resp, data := uploadUpdateConfirmed(t, env, testAPK(t, "version3"), "", false)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("upload without trust confirmation accepted: %d %s", resp.StatusCode, data)
	}

	resp, data = uploadUpdate(t, env, []byte("not an apk"), "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("non-apk accepted: %d %s", resp.StatusCode, data)
	}
	resp, data = uploadUpdate(t, env, testAPK(t, "debug"), "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("debug apk accepted: %d %s", resp.StatusCode, data)
	}
	resp, data = uploadUpdate(t, env, testAPK(t, "wrong-package"), "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("wrong package accepted: %d %s", resp.StatusCode, data)
	}
	resp, data = uploadUpdate(t, env, testAPK(t, "split"), "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("split apk accepted: %d %s", resp.StatusCode, data)
	}

	first := testAPK(t, "version3")
	resp, data = uploadUpdate(t, env, first, "version3")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("first upload: %d %s", resp.StatusCode, data)
	}
	// Same VersionCode with a different validated artifact is a conflict.
	resp, data = uploadUpdate(t, env, testAPKPayload(t, "version3", "dex\n035\x00different-payload"), "other")
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate version accepted: %d %s", resp.StatusCode, data)
	}
	// The identical artifact is at least an explicit conflict, never a silent
	// replacement.
	resp, data = uploadUpdate(t, env, first, "again")
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("identical upload should be explicit: %d %s", resp.StatusCode, data)
	}

	env.web.updatePolicy.MaxBytes = 1024
	resp, data = uploadUpdate(t, env, testAPK(t, "version4"), "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("oversize upload accepted: %d %s", resp.StatusCode, data)
	}
}

func TestAndroidUpdateRequiresAdminAndFileConsistency(t *testing.T) {
	env := newTestEnv(t)
	configureUpdatePolicy(t, env)
	resp, data := uploadUpdate(t, env, testAPK(t, "version3"), "notes")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload failed: %d %s", resp.StatusCode, data)
	}
	uploaded := decodeUploaded(t, data)
	env.createViewer(t, "plain-viewer", "viewer-password-123", nil)
	csrf := env.loginViewer(t, "plain-viewer", "viewer-password-123")
	resp, data = env.raw(t, env.viewer, http.MethodGet, "/api/v1/admin/updates", nil, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("viewer listed admin updates: %d %s", resp.StatusCode, data)
	}
	resp, _ = env.raw(t, env.viewer, http.MethodPost, "/api/v1/admin/updates/"+uploaded.Update.ID+"/publish", nil, csrf)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("viewer published update: %d", resp.StatusCode)
	}

	// Corrupting the stored file after upload must block publication.
	if err := os.WriteFile(filepath.Join(env.web.artifacts.Root(), uploaded.Update.SHA256+".apk"),
		[]byte("replaced"), 0o600); err != nil {
		t.Fatal(err)
	}
	resp, data = env.raw(t, env.admin, http.MethodPost, "/api/v1/admin/updates/"+uploaded.Update.ID+"/publish", nil, env.adminCSRF)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("corrupt file published: %d %s", resp.StatusCode, data)
	}
}

func TestAndroidUpdateExpiredTokenAndPathTraversal(t *testing.T) {
	env := newTestEnv(t)
	configureUpdatePolicy(t, env)
	apk := testAPK(t, "version3")
	resp, data := uploadUpdate(t, env, apk, "")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload failed: %d %s", resp.StatusCode, data)
	}
	env.createViewer(t, "expired-viewer", "viewer-password-123", nil)
	device := env.registerDevice(t, "expired-viewer", "viewer-password-123", "expired")
	if _, err := env.store.DB().Exec(`UPDATE devices SET api_expires_at = 1 WHERE id = ?`, device.Device.ID); err != nil {
		t.Fatal(err)
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates", device.API.AccessToken, nil)
	if resp.StatusCode != http.StatusUnauthorized || deviceErrorCode(t, data) != "token_expired" {
		t.Fatalf("expired token accepted: %d %s", resp.StatusCode, data)
	}
	if _, _, err := env.web.artifacts.OpenStored("../../etc/passwd"); err == nil {
		t.Fatal("path traversal was accepted by storage")
	}
	if env.web.artifacts.Exists("../livedock.db") {
		t.Fatal("storage accepted a path outside its root")
	}
}

type uploadBodyReader func([]byte) (int, error)

func (f uploadBodyReader) Read(p []byte) (int, error) { return f(p) }

func splitUpdateBody(t *testing.T, csrf string, trust bool, payload []byte) (string, []byte, []byte) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if csrf != "" {
		if err := writer.WriteField("csrf_token", csrf); err != nil {
			t.Fatal(err)
		}
	}
	if trust {
		if err := writer.WriteField("trust_confirmed", "true"); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile("file", "fixture.apk")
	if err != nil {
		t.Fatal(err)
	}
	at := body.Len()
	if _, err := part.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return writer.FormDataContentType(), body.Bytes()[:at], body.Bytes()[at:]
}

func updateUploadRequest(t *testing.T, env *testEnv, path, contentType string, client *http.Client, body io.Reader) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, body)
	req.Header.Set("Content-Type", contentType)
	if client != nil {
		base, err := url.Parse(env.server.URL)
		if err != nil {
			t.Fatal(err)
		}
		for _, cookie := range client.Jar.Cookies(base) {
			req.AddCookie(cookie)
		}
	}
	return req
}

func TestUpdateUploadRejectsBeforeReadingFilePart(t *testing.T) {
	env := newTestEnv(t)
	configureUpdatePolicy(t, env)
	env.createViewer(t, "update-viewer", "viewer-password-123", nil)
	viewerCSRF := env.loginViewer(t, "update-viewer", "viewer-password-123")
	for _, test := range []struct {
		name, path, csrf, header string
		client                   *http.Client
		trust                    bool
		status                   int
	}{
		{"anonymous HTML", "/updates", "", "", nil, false, http.StatusSeeOther},
		{"anonymous API", "/api/v1/admin/updates", "", "", nil, false, http.StatusUnauthorized},
		{"viewer HTML", "/updates", viewerCSRF, "", env.viewer, true, http.StatusForbidden},
		{"viewer API", "/api/v1/admin/updates", "", viewerCSRF, env.viewer, true, http.StatusForbidden},
		{"HTML no CSRF", "/updates", "", "", env.admin, true, http.StatusForbidden},
		{"HTML wrong CSRF", "/updates", "invalid", "", env.admin, true, http.StatusForbidden},
		{"HTML no origin", "/updates", env.adminCSRF, "", env.admin, false, http.StatusBadRequest},
		{"API no header", "/api/v1/admin/updates", env.adminCSRF, "", env.admin, true, http.StatusForbidden},
		{"API no origin", "/api/v1/admin/updates", "", env.adminCSRF, env.admin, false, http.StatusBadRequest},
	} {
		t.Run(test.name, func(t *testing.T) {
			contentType, prefix, _ := splitUpdateBody(t, test.csrf, test.trust, nil)
			unexpectedRead := false
			body := io.MultiReader(bytes.NewReader(prefix), uploadBodyReader(func([]byte) (int, error) {
				unexpectedRead = true
				return 0, io.EOF
			}))
			req := updateUploadRequest(t, env, test.path, contentType, test.client, body)
			req.Header.Set("X-CSRF-Token", test.header)
			res := httptest.NewRecorder()
			env.web.Routes().ServeHTTP(res, req)
			if res.Code != test.status || unexpectedRead {
				t.Fatalf("status %d, expected %d; file body read: %v", res.Code, test.status, unexpectedRead)
			}
			assertUploadTemps(t, env, 0)
		})
	}
}

func assertUploadTemps(t *testing.T, env *testEnv, want int) {
	t.Helper()
	if temp, err := os.ReadDir(filepath.Join(env.web.artifacts.Root(), ".upload")); err != nil || len(temp) != want {
		t.Fatalf("temporary uploads = %d, wanted %d; %v", len(temp), want, err)
	}
}

func TestUpdateUploadConcurrencyAndUnknownLength(t *testing.T) {
	env := newTestEnv(t)
	configureUpdatePolicy(t, env)
	env.web.updatePolicy.MaxBytes = 1024
	contentType, prefix, suffix := splitUpdateBody(t, env.adminCSRF, true, bytes.Repeat([]byte("a"), 1025))
	entered := make(chan struct{}, 3)
	resume := make(chan struct{})
	defer func() {
		if resume != nil {
			close(resume)
		}
	}()
	done := make(chan int, 2)
	for range 2 {
		gate := resume
		reader := io.MultiReader(bytes.NewReader(prefix), uploadBodyReader(func([]byte) (int, error) {
			entered <- struct{}{}
			<-gate
			return 0, errors.New("fixture cancelled")
		}))
		req := updateUploadRequest(t, env, "/updates", contentType, env.admin, reader)
		go func() {
			res := httptest.NewRecorder()
			env.web.Routes().ServeHTTP(res, req)
			done <- res.Code
		}()
	}
	for range 2 {
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			t.Fatal("authorized upload did not reach its streaming stage")
		}
	}
	assertUploadTemps(t, env, 2)

	rejected := httptest.NewRecorder()
	rejectedRead := false
	req := updateUploadRequest(t, env, "/updates", contentType, env.admin, io.MultiReader(bytes.NewReader(prefix), uploadBodyReader(func([]byte) (int, error) {
		rejectedRead = true
		return 0, io.EOF
	})))
	env.web.Routes().ServeHTTP(rejected, req)
	if rejected.Code != http.StatusBadRequest || rejectedRead || !strings.Contains(rejected.Body.String(), "andamento") {
		t.Fatalf("third upload: status %d, file body read: %v", rejected.Code, rejectedRead)
	}
	assertUploadTemps(t, env, 2)
	close(resume)
	resume = nil
	for range 2 {
		select {
		case code := <-done:
			if code != http.StatusBadRequest {
				t.Fatalf("cancelled upload status %d", code)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("cancelled upload did not return")
		}
	}
	assertUploadTemps(t, env, 0)

	res := httptest.NewRecorder()
	req = updateUploadRequest(t, env, "/updates", contentType, env.admin, io.MultiReader(bytes.NewReader(prefix), bytes.NewReader(suffix)))
	if req.ContentLength != -1 {
		t.Fatal("fixture must not declare Content-Length")
	}
	env.web.Routes().ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "limite") {
		t.Fatalf("unknown-length oversize: status %d", res.Code)
	}
	assertUploadTemps(t, env, 0)
}

func TestUserDeletionWithAPKHistoryLeavesDeviceAndAuditIntact(t *testing.T) {
	env := newTestEnv(t)
	configureUpdatePolicy(t, env)
	resp, data := env.raw(t, env.admin, http.MethodPost, "/api/v1/users", map[string]any{
		"username": "fixture-uploader", "password": "fixture-password-123", "role": "admin",
	}, env.adminCSRF)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create uploader: %d %s", resp.StatusCode, data)
	}
	uploaderID := env.userIDFor(t, "fixture-uploader")
	device := env.registerDevice(t, "fixture-uploader", "fixture-password-123", "fixture device")
	uploaderCSRF := env.loginViewer(t, "fixture-uploader", "fixture-password-123")
	contentType, prefix, suffix := splitUpdateBody(t, uploaderCSRF, true, testAPK(t, "version3"))
	req := updateUploadRequest(t, env, "/updates", contentType, env.viewer, bytes.NewReader(append(bytes.Clone(prefix), suffix...)))
	res := httptest.NewRecorder()
	env.web.Routes().ServeHTTP(res, req)
	if res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/updates?uploaded=1" {
		t.Fatalf("HTML upload: %d", res.Code)
	}
	list, err := env.store.ListAndroidUpdates(t.Context())
	if err != nil || len(list) != 1 {
		t.Fatalf("updates length %d, err=%v", len(list), err)
	}
	resp, data = env.raw(t, env.admin, http.MethodDelete, "/api/v1/users/"+uploaderID, nil, env.adminCSRF)
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(data), "desative") {
		t.Fatalf("delete referenced uploader: %d %s", resp.StatusCode, data)
	}
	resp, data = env.deviceRaw(t, http.MethodGet, "/api/v1/devices/updates", device.API.AccessToken, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("blocked deletion revoked device: %d %s", resp.StatusCode, data)
	}
	resp, data = env.raw(t, env.admin, http.MethodDelete, "/api/v1/admin/updates/"+list[0].ID, nil, env.adminCSRF)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete never-published draft: %d %s", resp.StatusCode, data)
	}
	resp, data = env.raw(t, env.admin, http.MethodDelete, "/api/v1/users/"+uploaderID, nil, env.adminCSRF)
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(data), "desative") {
		t.Fatalf("delete audit-only actor: %d %s", resp.StatusCode, data)
	}
	audit, err := env.store.ListUpdateAudit(t.Context(), 10)
	if err != nil || len(audit) != 2 || audit[1].ActorID != uploaderID || audit[1].ActorName != "fixture-uploader" {
		t.Fatalf("audit not preserved: %+v; %v", audit, err)
	}
}

type discardDownload struct {
	headers http.Header
	status  int
}

func (w *discardDownload) Header() http.Header         { return w.headers }
func (w *discardDownload) WriteHeader(status int)      { w.status = status }
func (w *discardDownload) Write(p []byte) (int, error) { return len(p), nil }

func BenchmarkUpdateDownloadIntegrity(b *testing.B) {
	for _, size := range []int64{8 << 20, 32 << 20, 128 << 20} {
		b.Run(fmt.Sprintf("%dMiB", size>>20), func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "bench.apk")
			file, err := os.Create(path)
			if err != nil {
				b.Fatal(err)
			}
			hash := sha256.New()
			buffer := bytes.Repeat([]byte{0x42}, 1<<20)
			writer := io.MultiWriter(file, hash)
			for i := int64(0); i < size; i += int64(len(buffer)) {
				if _, err := writer.Write(buffer); err != nil {
					b.Fatal(err)
				}
			}
			if err := file.Close(); err != nil {
				b.Fatal(err)
			}
			update := model.AndroidUpdate{SHA256: fmt.Sprintf("%x", hash.Sum(nil))}
			s := new(Server)
			for _, test := range []struct {
				name, method, bytes string
				clients             int
				status              int
			}{
				{"HEAD", http.MethodHead, "", 1, http.StatusOK},
				{"GET", http.MethodGet, "", 1, http.StatusOK},
				{"Range64KiB", http.MethodGet, "bytes=0-65535", 1, http.StatusPartialContent},
				{"GETx2", http.MethodGet, "", 2, http.StatusOK},
				{"Range64KiBx4", http.MethodGet, "bytes=65536-131071", 4, http.StatusPartialContent},
			} {
				b.Run(test.name, func(b *testing.B) {
					b.SetBytes(size * int64(test.clients))
					for b.Loop() {
						var wg sync.WaitGroup
						for range test.clients {
							wg.Go(func() {
								file, err := os.Open(path)
								if err != nil {
									b.Error(err)
									return
								}
								defer file.Close()
								if verified, err := s.verifyStoredFile(update, file); !verified || err != nil {
									b.Errorf("verify: %v", err)
									return
								}
								if _, err := file.Seek(0, io.SeekStart); err != nil {
									b.Error(err)
									return
								}
								req := httptest.NewRequest(test.method, "/download", nil)
								req.Header.Set("Range", test.bytes)
								w := &discardDownload{headers: make(http.Header)}
								w.Header().Set("Content-Type", updateDownloadContentType)
								http.ServeContent(w, req, "bench.apk", time.Time{}, file)
								if w.status != test.status {
									b.Errorf("unexpected status %d", w.status)
								}
							})
						}
						wg.Wait()
					}
				})
			}
		})
	}
}
