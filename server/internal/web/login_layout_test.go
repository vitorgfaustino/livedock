package web

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

var csrfInput = regexp.MustCompile(`name="csrf_token" value="([^"]+)"`)

func loginCSRF(t *testing.T, client *http.Client, baseURL string) string {
	t.Helper()
	resp, err := client.Get(baseURL + "/login")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login page: %d", resp.StatusCode)
	}
	match := csrfInput.FindSubmatch(body)
	if len(match) != 2 {
		t.Fatal("login page has no CSRF input")
	}
	return string(match[1])
}

func postLoginForm(t *testing.T, client *http.Client, baseURL, csrf, username, password string) (int, string) {
	t.Helper()
	form := url.Values{"csrf_token": {csrf}, "username": {username}, "password": {password}}
	resp, err := client.PostForm(baseURL+"/login", form)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

func assertLoginAlertInsideCard(t *testing.T, body string) {
	t.Helper()
	card := strings.Index(body, `class="auth-card"`)
	alert := strings.Index(body, `class="notice error auth-notice"`)
	form := strings.Index(body, `<form method="post" action="/login"`)
	if card < 0 || alert < 0 || form < 0 {
		t.Fatalf("missing auth layout markers: card=%d alert=%d form=%d", card, alert, form)
	}
	if !(card < alert && alert < form) {
		t.Fatalf("login alert is outside the expected card position: card=%d alert=%d form=%d", card, alert, form)
	}
	if !strings.Contains(body[alert:form], `role="alert"`) ||
		!strings.Contains(body[alert:form], `aria-live="assertive"`) {
		t.Fatal("login alert lacks accessible alert semantics")
	}
	if strings.Count(body, "Usuário ou senha inválidos.") != 1 {
		t.Fatal("login alert must be rendered exactly once")
	}
}

func TestLoginErrorStaysInsideAuthCard(t *testing.T) {
	env := newTestEnv(t)
	client := newClient(t)
	csrf := loginCSRF(t, client, env.server.URL)

	for _, credentials := range []struct {
		name     string
		username string
		password string
	}{
		{name: "invalid password", username: "admin", password: "wrong-password-123"},
		{name: "invalid user", username: "unknown-user", password: "wrong-password-123"},
	} {
		t.Run(credentials.name, func(t *testing.T) {
			status, body := postLoginForm(t, client, env.server.URL, csrf, credentials.username, credentials.password)
			if status != http.StatusUnauthorized {
				t.Fatalf("login status: %d", status)
			}
			assertLoginAlertInsideCard(t, body)
			if strings.Contains(body, "unknown-user") {
				t.Fatal("login error reflects the supplied username")
			}
		})
	}
}

func TestLoginNormalStillWorks(t *testing.T) {
	env := newTestEnv(t)
	client := newClient(t)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	csrf := loginCSRF(t, client, env.server.URL)
	status, body := postLoginForm(t, client, env.server.URL, csrf, "admin", "admin-password-123")
	if status != http.StatusSeeOther {
		t.Fatalf("valid login status: %d", status)
	}
	if strings.Contains(body, "Usuário ou senha inválidos.") {
		t.Fatal("valid login rendered an authentication error")
	}
}

func TestFooterAttributionAndLicense(t *testing.T) {
	env := newTestEnv(t)
	client := newClient(t)
	resp, err := client.Get(env.server.URL + "/login")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	page := string(body)
	if !strings.Contains(page, "LiveDock Server test</span>") {
		t.Fatal("footer must show the Server version without a license suffix")
	}
	for _, expected := range []string{
		"Projeto por Vitor Faustino",
		`href="https://github.com/vitorgfaustino/livedock"`,
		"Apache-2.0",
		"Operação local · sem telemetria externa",
	} {
		if !strings.Contains(page, expected) {
			t.Fatalf("footer attribution missing %q", expected)
		}
	}
	if strings.Contains(page, "RTSP • HLS • WebRTC") {
		t.Fatal("footer still contains the old protocol signature")
	}
	if strings.Contains(page, "sem telemetria</span>") {
		t.Fatal("footer must qualify that telemetry is external, not absent")
	}
}
