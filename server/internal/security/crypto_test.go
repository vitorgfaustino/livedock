package security

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCipherSealOpen(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "master.key")
	if err := os.WriteFile(keyPath, []byte("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="), 0o600); err != nil {
		t.Fatal(err)
	}
	cipher, err := LoadCipher(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	aad := SourceAAD("camera-1", "url")
	sealed, err := cipher.Seal([]byte("rtsp://camera/live"), aad)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := cipher.Open(sealed, aad)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "rtsp://camera/live" {
		t.Fatalf("unexpected plaintext: %s", plain)
	}
	if _, err := cipher.Open(sealed, SourceAAD("camera-2", "url")); err == nil {
		t.Fatal("AAD mismatch accepted")
	}
}

func TestCipherRejectsLoosePermissions(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "master.key")
	if err := os.WriteFile(keyPath, []byte("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCipher(keyPath); err == nil {
		t.Fatal("loose key permissions accepted")
	}
}

func TestCipherOpenSourceReadsLegacyAAD(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "master.key")
	if err := os.WriteFile(keyPath, []byte("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="), 0o600); err != nil {
		t.Fatal(err)
	}
	cipher, err := LoadCipher(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	legacy := sourceAAD(legacySourceAADPrefix, "camera-1", "url")
	sealed, err := cipher.Seal([]byte("rtsp://legacy/live"), legacy)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := cipher.OpenSource(sealed, "camera-1", "url")
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "rtsp://legacy/live" {
		t.Fatalf("unexpected plaintext: %s", plain)
	}
	if _, err := cipher.OpenSource(sealed, "camera-2", "url"); err == nil {
		t.Fatal("legacy AAD accepted for a different camera")
	}
}

func TestSourceAADUsesLiveDockIdentity(t *testing.T) {
	if got := string(SourceAAD("camera-1", "url")); got != "livedock:v1:source:camera-1:url" {
		t.Fatalf("unexpected AAD: %q", got)
	}
}
