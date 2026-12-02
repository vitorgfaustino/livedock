package main

import (
	"bytes"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/livedock/livedock/server/internal/releaseauth"
	"github.com/youmark/pkcs8"
)

const testKeyPassword = "disposable-encrypted-key-password"

func writePEM(t *testing.T, path, blockType string, der []byte, mode os.FileMode) {
	t.Helper()
	data := pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der})
	if data == nil {
		t.Fatal("could not encode PEM")
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func keyFingerprint(publicKey ed25519.PublicKey) string {
	sum := sha256.Sum256(publicKey)
	return hex.EncodeToString(sum[:])
}

func makeUnencryptedKey(t *testing.T) (ed25519.PrivateKey, string, string) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "private.pem")
	writePEM(t, path, "PRIVATE KEY", der, 0o600)
	return privateKey, path, keyFingerprint(privateKey.Public().(ed25519.PublicKey))
}

func makeEncryptedKey(t *testing.T, password string) (ed25519.PrivateKey, string, string) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := pkcs8.MarshalPrivateKey(privateKey, []byte(password), &pkcs8.Opts{
		Cipher: pkcs8.AES256CBC,
		KDFOpts: pkcs8.PBKDF2Opts{
			SaltSize:       16,
			IterationCount: 200000,
			HMACHash:       crypto.SHA256,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "private.enc.pem")
	writePEM(t, path, "ENCRYPTED PRIVATE KEY", der, 0o600)
	return privateKey, path, keyFingerprint(privateKey.Public().(ed25519.PublicKey))
}

func writePin(t *testing.T, pin string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pin.sha256")
	if err := os.WriteFile(path, []byte(pin+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeManifest(t *testing.T) (string, []byte) {
	t.Helper()
	data := []byte("{\"schema\":\"livedock.test/v1\"}\n")
	path := filepath.Join(t.TempDir(), "release-manifest.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path, data
}

func password(password string) passwordReader {
	return func() ([]byte, error) {
		return []byte(password), nil
	}
}

func noPasswordPrompt(t *testing.T) passwordReader {
	return func() ([]byte, error) {
		t.Fatal("unencrypted key must not prompt for a password")
		return nil, nil
	}
}

func decodeSignature(t *testing.T, path string) releaseauth.Signature {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var envelope releaseauth.Signature
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatal(err)
	}
	return envelope
}

func verifyEnvelope(t *testing.T, envelope releaseauth.Signature, publicKey ed25519.PublicKey, manifestData []byte) {
	t.Helper()
	if envelope.Schema != releaseauth.SignatureSchema || envelope.Algorithm != "Ed25519" {
		t.Fatalf("unexpected signature envelope: %+v", envelope)
	}
	if envelope.PublicKeySHA256 != keyFingerprint(publicKey) {
		t.Fatal("signature fingerprint does not match the public key")
	}
	manifestHash := sha256.Sum256(manifestData)
	if envelope.SignedFileSHA256 != hex.EncodeToString(manifestHash[:]) {
		t.Fatal("signature manifest hash does not match")
	}
	raw, err := base64.StdEncoding.DecodeString(envelope.SignatureBase64)
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(publicKey, manifestData, raw) {
		t.Fatal("signature does not verify")
	}
}

func TestLoadPrivateKeyUnencrypted(t *testing.T) {
	privateKey, path, _ := makeUnencryptedKey(t)
	loaded, err := loadPrivateKey(path, noPasswordPrompt(t))
	if err != nil {
		t.Fatal(err)
	}
	if !privateKey.Equal(loaded) {
		t.Fatal("loaded key differs from the generated key")
	}
}

func TestLoadPrivateKeyEncrypted(t *testing.T) {
	privateKey, path, _ := makeEncryptedKey(t, testKeyPassword)
	loaded, err := loadPrivateKey(path, password(testKeyPassword))
	if err != nil {
		t.Fatal(err)
	}
	if !privateKey.Equal(loaded) {
		t.Fatal("loaded encrypted key differs from the generated key")
	}
}

func TestLoadPrivateKeyEncryptedWrongPassword(t *testing.T) {
	_, path, _ := makeEncryptedKey(t, testKeyPassword)
	if _, err := loadPrivateKey(path, password("wrong-password")); err == nil {
		t.Fatal("wrong password was accepted")
	}
}

func TestLoadPrivateKeyEncryptedEmptyPassword(t *testing.T) {
	_, path, _ := makeEncryptedKey(t, testKeyPassword)
	if _, err := loadPrivateKey(path, password("")); err == nil {
		t.Fatal("empty password was accepted")
	}
}

func TestLoadPrivateKeyInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.pem")
	writePEM(t, path, "PRIVATE KEY", []byte("not a PKCS#8 key"), 0o600)
	if _, err := loadPrivateKey(path, noPasswordPrompt(t)); err == nil {
		t.Fatal("invalid key was accepted")
	}
}

func TestLoadExpectedPin(t *testing.T) {
	pin := strings.Repeat("a", 64)
	pinFile := writePin(t, pin)
	if got, err := loadExpectedPin(pinFile, ""); err != nil || got != pin {
		t.Fatalf("pin file: got %q, err %v", got, err)
	}
	if got, err := loadExpectedPin("", strings.ToUpper(pin)); err != nil || got != pin {
		t.Fatalf("expected pin: got %q, err %v", got, err)
	}
	if _, err := loadExpectedPin(pinFile, pin); err != nil {
		t.Fatalf("matching pin file/expected failed: %v", err)
	}
	if _, err := loadExpectedPin(pinFile, strings.Repeat("b", 64)); err == nil {
		t.Fatal("mismatched pin file/expected was accepted")
	}
	if _, err := loadExpectedPin("", "not-a-pin"); err == nil {
		t.Fatal("invalid pin was accepted")
	}
	if _, err := loadExpectedPin("", ""); err == nil {
		t.Fatal("missing pin was accepted")
	}
}

func TestRunUnencryptedWithPin(t *testing.T) {
	manifestPath, manifestData := writeManifest(t)
	privateKey, keyPath, pin := makeUnencryptedKey(t)
	output := filepath.Join(t.TempDir(), "manifest.sig")
	opts := options{
		manifestPath: manifestPath,
		keyPath:      keyPath,
		keyID:        "disposable-test-key",
		output:       output,
		keyPinFile:   writePin(t, pin),
	}
	if err := run(opts, noPasswordPrompt(t)); err != nil {
		t.Fatal(err)
	}
	envelope := decodeSignature(t, output)
	if envelope.KeyID != opts.keyID {
		t.Fatalf("unexpected key id: %s", envelope.KeyID)
	}
	verifyEnvelope(t, envelope, privateKey.Public().(ed25519.PublicKey), manifestData)
}

func TestRunEncryptedWithPin(t *testing.T) {
	manifestPath, manifestData := writeManifest(t)
	privateKey, keyPath, pin := makeEncryptedKey(t, testKeyPassword)
	output := filepath.Join(t.TempDir(), "manifest.sig")
	opts := options{
		manifestPath: manifestPath,
		keyPath:      keyPath,
		keyID:        "disposable-encrypted-test-key",
		output:       output,
		keyPinFile:   writePin(t, pin),
	}
	if err := run(opts, password(testKeyPassword)); err != nil {
		t.Fatal(err)
	}
	envelope := decodeSignature(t, output)
	verifyEnvelope(t, envelope, privateKey.Public().(ed25519.PublicKey), manifestData)
}

func TestRunEncryptedWrongPasswordLeavesNoSignature(t *testing.T) {
	manifestPath, _ := writeManifest(t)
	_, keyPath, pin := makeEncryptedKey(t, testKeyPassword)
	output := filepath.Join(t.TempDir(), "manifest.sig")
	opts := options{
		manifestPath: manifestPath,
		keyPath:      keyPath,
		keyID:        "disposable-encrypted-test-key",
		output:       output,
		keyPinFile:   writePin(t, pin),
	}
	if err := run(opts, password("wrong-password")); err == nil {
		t.Fatal("wrong password was accepted")
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("signature was written after a wrong password")
	}
}

func TestRunFingerprintMismatchLeavesNoSignature(t *testing.T) {
	manifestPath, _ := writeManifest(t)
	_, keyPath, _ := makeUnencryptedKey(t)
	output := filepath.Join(t.TempDir(), "manifest.sig")
	opts := options{
		manifestPath: manifestPath,
		keyPath:      keyPath,
		keyID:        "disposable-test-key",
		output:       output,
		keyPinFile:   writePin(t, strings.Repeat("0", 64)),
	}
	if err := run(opts, noPasswordPrompt(t)); err == nil {
		t.Fatal("fingerprint mismatch was accepted")
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("signature was written after a fingerprint mismatch")
	}
}

func TestEncryptedRunDoesNotWriteDecryptedKey(t *testing.T) {
	manifestPath, _ := writeManifest(t)
	_, keyPath, pin := makeEncryptedKey(t, testKeyPassword)
	dir := filepath.Dir(keyPath)
	output := filepath.Join(dir, "manifest.sig")
	opts := options{
		manifestPath: manifestPath,
		keyPath:      keyPath,
		keyID:        "disposable-encrypted-test-key",
		output:       output,
		keyPinFile:   writePin(t, pin),
	}
	if err := run(opts, password(testKeyPassword)); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("BEGIN PRIVATE KEY")) {
			t.Fatalf("decrypted private key material found in %s", entry.Name())
		}
	}
}
