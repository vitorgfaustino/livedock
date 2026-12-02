package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientPathsAndSessions(t *testing.T) {
	var added string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "api" || pass != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/config/paths/list":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []Path{{Name: "livedock-1", Source: "rtsp://x/live"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/config/paths/add/livedock-1":
			added = "livedock-1"
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/v3/rtsp/sessions/list":
			_ = json.NewEncoder(w).Encode(map[string]any{"itemCount": 1, "pageCount": 1, "items": []Session{{ID: "s1", User: "viewer", Path: "livedock-1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/rtsp/sessions/kick/s1":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "api", "secret")
	paths, err := client.ListPaths(context.Background())
	if err != nil || len(paths) != 1 || paths[0].Name != "livedock-1" {
		t.Fatalf("unexpected paths: %+v %v", paths, err)
	}
	if err := client.AddPath(context.Background(), "livedock-1", PathConfig{Source: "rtsp://x/live", SourceOnDemand: true}); err != nil {
		t.Fatal(err)
	}
	if added != "livedock-1" {
		t.Fatal("add path not called")
	}
	sessions, err := client.ListSessions(context.Background(), "rtspsessions")
	if err != nil || len(sessions) != 1 || sessions[0].User != "viewer" {
		t.Fatalf("unexpected sessions: %+v %v", sessions, err)
	}
	if err := client.KickSession(context.Background(), "rtspsessions", "s1"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListSessions(context.Background(), "rtsp"); err == nil {
		t.Fatal("unknown protocol accepted")
	}
}

func TestClientRejectsRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.invalid/", http.StatusFound)
	}))
	defer server.Close()
	client := NewClient(server.URL, "api", "secret")
	if err := client.Ping(context.Background()); err == nil {
		t.Fatal("redirect accepted")
	}
}
