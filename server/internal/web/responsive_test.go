package web

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func getPage(t *testing.T, client *http.Client, url string) string {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %d %s", url, resp.StatusCode, body)
	}
	return string(body)
}

func TestMobileNavigationUsesSharedOffcanvas(t *testing.T) {
	env := newTestEnv(t)
	page := getPage(t, env.admin, env.server.URL+"/monitor")
	for _, expected := range []string{
		`id="nav-toggle"`,
		`aria-controls="site-nav"`,
		`aria-expanded="false"`,
		`id="site-nav"`,
		`id="nav-close"`,
		`id="nav-backdrop"`,
		`class="nav-account"`,
		`<a class="nav-link active" href="/monitor" aria-current="page">`,
		`href="/cameras"`,
		`href="/devices"`,
		`href="/updates"`,
		`href="/logs"`,
	} {
		if !strings.Contains(page, expected) {
			t.Fatalf("monitor navigation missing %q", expected)
		}
	}
	camerasPage := getPage(t, env.admin, env.server.URL+"/cameras")
	if !strings.Contains(camerasPage, `<a class="nav-link active" href="/cameras" aria-current="page">`) {
		t.Fatal("cameras page does not mark its navigation link as current")
	}
	if strings.Contains(camerasPage, `<a class="nav-link active" href="/monitor"`) {
		t.Fatal("cameras page marks the monitor navigation link as current")
	}
}

func TestMobileNavigationRespectsViewerPermissions(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Câmera do visualizador", "rtsp://192.168.1.20:554/live", "", "")
	env.createViewerWithCamera(t, camera["id"].(string), "viewer-nav", "viewer-nav-password-123")
	page := getPage(t, env.viewer, env.server.URL+"/monitor")
	if !strings.Contains(page, `href="/my-cameras"`) {
		t.Fatal("viewer navigation is missing My Cameras")
	}
	for _, forbidden := range []string{
		`href="/cameras"`,
		`href="/users"`,
		`href="/devices"`,
		`href="/updates"`,
		`href="/gateway"`,
		`href="/logs"`,
	} {
		if strings.Contains(page, forbidden) {
			t.Fatalf("viewer navigation exposes admin link %q", forbidden)
		}
	}
}

func TestMonitorSelectorRendersFullLargeCatalog(t *testing.T) {
	env := newTestEnv(t)
	for index := 1; index <= 100; index++ {
		env.createCamera(
			t,
			fmt.Sprintf("Câmera %03d", index),
			fmt.Sprintf("rtsp://192.168.1.10:554/cam%03d", index),
			"",
			"",
		)
	}
	page := getPage(t, env.admin, env.server.URL+"/monitor")
	if count := strings.Count(page, "data-camera-id="); count != 100 {
		t.Fatalf("monitor selector rendered %d cameras, want 100", count)
	}
	for _, expected := range []string{
		`id="camera-search"`,
		`id="camera-summary"`,
		`id="stage-alert"`,
		`id="camera-filter-empty"`,
		`id="select-all"`,
		`id="select-results"`,
		`id="clear-selection"`,
		`id="panel-selection-count"`,
		`id="panel-selected-count"`,
		`id="panel-done"`,
		`id="advanced-settings"`,
		`Configurações avançadas`,
		`Câmera 001`,
		`Câmera 013`,
		`Câmera 050`,
		`Câmera 100`,
	} {
		if !strings.Contains(page, expected) {
			t.Fatalf("large monitor catalog missing %q", expected)
		}
	}
}

func TestUpdatesResponsibilityNoticeUsesInterfaceLanguage(t *testing.T) {
	env := newTestEnv(t)
	page := getPage(t, env.admin, env.server.URL+"/updates")
	if !strings.Contains(page, "Responsabilidade do administrador") {
		t.Fatal("updates page is missing the administrator responsibility notice")
	}
	if strings.Contains(page, `lang="en"`) || strings.Contains(page, "Administrator responsibility.") {
		t.Fatal("updates page duplicates the responsibility notice in English")
	}
}
