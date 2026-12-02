package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestInstallerOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--check"}, {"--version"}, {"--local", "/safe/set", "--dry-run"},
		{"--release", "0.1.0-beta.1", "--mirror", "https://example.com/", "--private"},
		{"--release", "1.2.3"},
	} {
		if _, err := parseOptions(args); err != nil {
			t.Errorf("valid arguments %v: %v", args, err)
		}
	}
	for _, args := range [][]string{
		{"--dry-run"}, {"--private"}, {"--release", "latest"}, {"--release", "v0.1.0-beta.1"},
		{"--release", "0.1.0-alpha.3"}, {"--release", "0.1.0-beta.0"}, {"--release", "0.1.0-rc.1"},
		{"--local", "set", "--release", "0.1.0-beta.1"}, {"--check", "--local", "set"},
		{"--local", "set", "--private"},
	} {
		if _, err := parseOptions(args); err == nil {
			t.Errorf("accepted invalid arguments %v", args)
		}
	}
	if _, err := parseOptions(nil); !errors.Is(err, flag.ErrHelp) {
		t.Fatal("execution without arguments must be help only")
	}
}

func TestHTTPSReleaseSource(t *testing.T) {
	const token = "synthetic-download-token"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/tags/v0.1.0-beta.1":
			if r.Header.Get("Authorization") != "" {
				t.Error("public release lookup sent credentials")
			}
			fmt.Fprint(w, `{"tag_name":"v0.1.0-beta.1","draft":false,"prerelease":true,"assets":[{"id":42,"name":"release-manifest.json","state":"uploaded"}]}`)
		case "/releases/tags/v0.1.0-beta.2":
			fmt.Fprint(w, `{"tag_name":"v0.1.0-beta.2","draft":true,"prerelease":false}`)
		case "/releases/assets/42":
			if r.Header.Get("Accept") != "application/octet-stream" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected public asset request headers")
			}
			fmt.Fprint(w, "public fixture")
		case "/private/release-manifest.json":
			if r.Header.Get("Authorization") != "Bearer "+token || r.URL.RawQuery != "" {
				t.Error("private token must be supplied only in the Authorization header")
			}
			fmt.Fprint(w, "private fixture")
		case "/private/redirect":
			http.Redirect(w, r, "http://127.0.0.1:1/", http.StatusFound)
		case "/private/interrupted":
			w.Header().Set("Content-Length", "1000")
			fmt.Fprint(w, "partial")
		default:
			t.Error("unexpected fixture request")
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	source := assetSource{client: client, base: server.URL, github: true}
	if err := source.selectRelease(t.Context(), "0.1.0-beta.1"); err != nil {
		t.Fatal(err)
	}
	assertFixtureBody(t, &source, "public fixture")
	if err := source.selectRelease(t.Context(), "0.1.0-beta.2"); err == nil {
		t.Fatal("accepted a draft even though prerelease was false")
	}
	private := assetSource{client: client, base: server.URL + "/private", token: token}
	assertFixtureBody(t, &private, "private fixture")
	if _, err := private.openAsset(t.Context(), "redirect"); err == nil {
		t.Fatal("accepted a mirror redirect")
	}
	body, err := private.openAsset(t.Context(), "interrupted")
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if _, err := io.ReadAll(body); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("interruption was not propagated to the bounded writer: %v", err)
	}
}

func assertFixtureBody(t *testing.T, source *assetSource, want string) {
	t.Helper()
	body, err := source.openAsset(t.Context(), "release-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil || string(data) != want {
		t.Fatalf("expected %q, got %q (%v)", want, data, err)
	}
}

func TestGitHubAssetRedirectDropsCredentials(t *testing.T) {
	for _, raw := range []string{
		"http://release-assets.githubusercontent.com/asset",
		"https://release-assets.githubusercontent.com:8443/asset",
		"https://release-assets.githubusercontent.com.example.com/asset",
		"https://user@release-assets.githubusercontent.com/asset",
	} {
		u, err := url.Parse(raw)
		if err != nil || githubAssetRedirect(u) {
			t.Errorf("invalid redirect accepted: %s", raw)
		}
	}
	calls := 0
	source := assetSource{
		base: githubAPI, github: true, token: "synthetic-download-token", assets: map[string]int64{"manifest": 42},
		client: &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				header := make(http.Header)
				status := http.StatusOK
				if calls == 1 {
					if r.URL.Host != "api.github.com" || r.Header.Get("Authorization") == "" {
						t.Fatal("first request did not target the authenticated API")
					}
					status = http.StatusFound
					header.Set("Location", "https://release-assets.githubusercontent.com/fixture?temporary=value")
				} else if r.URL.Host != "release-assets.githubusercontent.com" ||
					r.Header.Get("Authorization") != "" || r.Header.Get("Referer") != "" {
					t.Fatal("redirect forwarded credentials or referrer")
				}
				return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader("fixture")), Request: r}, nil
			}),
		},
	}
	body, err := source.openAsset(context.Background(), "manifest")
	if err != nil {
		t.Fatal(err)
	}
	body.Close()
	if calls != 2 {
		t.Fatalf("expected exactly two requests, got %d", calls)
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
