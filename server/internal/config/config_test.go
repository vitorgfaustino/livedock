package config

import "testing"

func TestLoadUpdateDefaults(t *testing.T) {
	for _, key := range []string{
		"LIVEDOCK_DB", "LIVEDOCK_UPDATES_DIR", "LIVEDOCK_ANDROID_PACKAGE",
		"LIVEDOCK_UPDATE_MAX_BYTES", "LIVEDOCK_UPDATES_MAX_TOTAL_BYTES",
		"LIVEDOCK_UPDATE_CONCURRENCY", "LIVEDOCK_LISTEN",
		"LIVEDOCK_MASTER_KEY",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("LIVEDOCK_MEDIAMTX_PASSWORD", "disposable-test")
	cfg, err := Load("test")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AndroidPackage != "app.livedock.android" {
		t.Fatalf("unexpected package %q", cfg.AndroidPackage)
	}
	if cfg.UpdatesDir != "/var/lib/livedock/updates" {
		t.Fatalf("unexpected updates dir %q", cfg.UpdatesDir)
	}
	if cfg.UpdateMaxBytes != 128<<20 || cfg.UpdateMaxTotalBytes != 2<<30 {
		t.Fatalf("unexpected limits: %d/%d", cfg.UpdateMaxBytes, cfg.UpdateMaxTotalBytes)
	}
	if cfg.UpdateConcurrency != 2 {
		t.Fatalf("unexpected concurrency %d", cfg.UpdateConcurrency)
	}
}

func TestLoadRejectsInvalidUpdateBudget(t *testing.T) {
	t.Setenv("LIVEDOCK_MEDIAMTX_PASSWORD", "disposable-test")
	t.Setenv("LIVEDOCK_UPDATE_MAX_BYTES", "134217728")
	t.Setenv("LIVEDOCK_UPDATES_MAX_TOTAL_BYTES", "1048576")
	if _, err := Load("test"); err == nil {
		t.Fatal("expected aggregate budget rejection")
	}
}
