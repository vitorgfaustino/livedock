package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationArgs(t *testing.T) {
	configPath, migrate, skip, err := migrationArgs([]string{"--config", "/etc/livedock/server.env", "--migrate-legacy-identity", "--skip-gateway-cleanup"})
	if err != nil {
		t.Fatal(err)
	}
	if configPath != "/etc/livedock/server.env" || !migrate || !skip {
		t.Fatalf("unexpected parse: %q %t %t", configPath, migrate, skip)
	}
	for _, args := range [][]string{
		{"--migrate-legacy-identity"},
		{"--config", "/tmp/env"},
		{"--skip-gateway-cleanup"},
		{"--unknown"},
	} {
		if _, _, _, err := migrationArgs(args); err == nil {
			t.Fatalf("accepted invalid arguments: %v", args)
		}
	}
}

func TestApplyEnvFileKeepsValuesLiteral(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.env")
	content := "# comment\nLIVEDOCK_TEST_PASSWORD=a=b$c\nLIVEDOCK_TEST_EMPTY=\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LIVEDOCK_TEST_PASSWORD", "")
	t.Setenv("LIVEDOCK_TEST_EMPTY", "preset")
	if err := applyEnvFile(path); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("LIVEDOCK_TEST_PASSWORD"); got != "a=b$c" {
		t.Fatalf("unexpected password value: %q", got)
	}
	if got := os.Getenv("LIVEDOCK_TEST_EMPTY"); got != "" {
		t.Fatalf("unexpected empty value: %q", got)
	}
}

func TestApplyEnvFileRejectsInvalidLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.env")
	if err := os.WriteFile(path, []byte("NOT_AN_ASSIGNMENT\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := applyEnvFile(path); err == nil {
		t.Fatal("invalid line accepted")
	}
}
