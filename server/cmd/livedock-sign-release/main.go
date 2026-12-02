// Command livedock-sign-release creates a detached Ed25519 signature for a
// release manifest. It is intended for the maintainer's offline signing
// station. The private key is never copied, printed or uploaded by this
// command.
//
// Unencrypted PKCS#8 keys remain supported for disposable tests. Encrypted
// PKCS#8 keys use an interactive terminal password prompt; the password is
// never accepted through arguments, environment variables or files, and the
// decrypted key is kept only in memory.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/releaseauth"
	"github.com/youmark/pkcs8"
	"golang.org/x/term"
)

var fingerprintPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type options struct {
	manifestPath      string
	keyPath           string
	keyID             string
	output            string
	keyPinFile        string
	expectedKeySHA256 string
}

type passwordReader func() ([]byte, error)

func main() {
	var opts options
	flag.StringVar(&opts.manifestPath, "manifest", "", "path to release-manifest.json")
	flag.StringVar(&opts.keyPath, "key", "", "PKCS#8 Ed25519 private key (PEM, optionally encrypted)")
	flag.StringVar(&opts.keyID, "key-id", "", "public key identifier, for example livedock-server-2026")
	flag.StringVar(&opts.output, "out", "", "signature output (default: <manifest>.ed25519.sig)")
	flag.StringVar(&opts.keyPinFile, "key-pin-file", "", "file containing the expected raw Ed25519 public key SHA-256")
	flag.StringVar(&opts.expectedKeySHA256, "expected-key-sha256", "", "expected raw Ed25519 public key SHA-256")
	flag.Parse()

	if opts.manifestPath == "" || opts.keyPath == "" || opts.keyID == "" ||
		(opts.keyPinFile == "" && opts.expectedKeySHA256 == "") {
		fmt.Fprintln(os.Stderr, "usage: livedock-sign-release -manifest release-manifest.json -key key.pem -key-id <id> (-key-pin-file pin.sha256 | -expected-key-sha256 <hex>) [-out signature.json]")
		os.Exit(2)
	}
	if err := run(opts, readPasswordInteractive); err != nil {
		fail(err)
	}
}

func run(opts options, readPassword passwordReader) error {
	if opts.output == "" {
		opts.output = opts.manifestPath + ".ed25519.sig"
	}
	if _, err := os.Stat(opts.output); err == nil {
		return errors.New("output already exists; refusing to overwrite a signature")
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect signature output: %w", err)
	}
	if err := checkPrivateKeyPermissions(opts.keyPath); err != nil {
		return fmt.Errorf("private key permissions: %w", err)
	}
	expectedPin, err := loadExpectedPin(opts.keyPinFile, opts.expectedKeySHA256)
	if err != nil {
		return err
	}
	manifestData, err := os.ReadFile(opts.manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	privateKey, err := loadPrivateKey(opts.keyPath, readPassword)
	if err != nil {
		return err
	}
	publicKey := privateKey.Public().(ed25519.PublicKey)
	fingerprint := sha256.Sum256(publicKey)
	actualPin := hex.EncodeToString(fingerprint[:])
	if actualPin != expectedPin {
		zeroPrivateKey(privateKey)
		return fmt.Errorf("key fingerprint %s does not match expected pin %s", actualPin, expectedPin)
	}
	manifestHash := sha256.Sum256(manifestData)
	signature := ed25519.Sign(privateKey, manifestData)
	zeroPrivateKey(privateKey)
	envelope := releaseauth.Signature{
		Schema:           releaseauth.SignatureSchema,
		Algorithm:        "Ed25519",
		KeyID:            opts.keyID,
		PublicKeySHA256:  actualPin,
		SignedFile:       filepath.Base(opts.manifestPath),
		SignedFileSHA256: hex.EncodeToString(manifestHash[:]),
		SignatureBase64:  base64.StdEncoding.EncodeToString(signature),
		SignedAt:         time.Now().UTC().Format(time.RFC3339),
	}
	if err := writeSignature(opts.output, envelope); err != nil {
		return err
	}

	fmt.Printf("PIN_VERIFIED=yes\n")
	fmt.Printf("SIGNATURE=%s\n", opts.output)
	fmt.Printf("KEY_ID=%s\n", opts.keyID)
	fmt.Printf("KEY_SHA256=%s\n", envelope.PublicKeySHA256)
	fmt.Printf("SIGNED_FILE_SHA256=%s\n", envelope.SignedFileSHA256)
	fmt.Printf("MANIFEST=%s\n", opts.manifestPath)
	return nil
}

func loadPrivateKey(path string, readPassword passwordReader) (ed25519.PrivateKey, error) {
	keyData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}
	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, errors.New("parse private key: not PEM")
	}

	var parsed any
	switch block.Type {
	case "PRIVATE KEY":
		if strings.Contains(strings.ToUpper(block.Headers["Proc-Type"]), "ENCRYPTED") {
			return nil, errors.New("parse private key: legacy PEM encryption is not supported; use PKCS#8 encrypted")
		}
		parsed, err = x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
	case "ENCRYPTED PRIVATE KEY":
		password, err := readPassword()
		if err != nil {
			return nil, fmt.Errorf("read private key password: %w", err)
		}
		defer zeroBytes(password)
		if len(password) == 0 {
			return nil, errors.New("private key password is empty")
		}
		parsed, err = pkcs8.ParsePKCS8PrivateKey(block.Bytes, password)
		if err != nil {
			return nil, fmt.Errorf("decrypt private key (incorrect password or invalid encrypted PKCS#8): %w", err)
		}
	default:
		return nil, fmt.Errorf("parse private key: unsupported PEM block %q", block.Type)
	}

	privateKey, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("parse private key: not an Ed25519 key")
	}
	return privateKey, nil
}

func readPasswordInteractive() ([]byte, error) {
	fmt.Fprint(os.Stderr, "Private key password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("read password from terminal (interactive terminal required): %w", err)
	}
	return password, nil
}

func loadExpectedPin(pinFile, expected string) (string, error) {
	var pin string
	if pinFile != "" {
		data, err := os.ReadFile(pinFile)
		if err != nil {
			return "", fmt.Errorf("read key pin: %w", err)
		}
		pin = strings.TrimSpace(string(data))
	}
	if expected != "" {
		expected = strings.TrimSpace(expected)
		if pin != "" && !strings.EqualFold(pin, expected) {
			return "", errors.New("key pin file and expected fingerprint differ")
		}
		pin = expected
	}
	pin = strings.ToLower(pin)
	if !fingerprintPattern.MatchString(pin) {
		return "", errors.New("expected key fingerprint must be 64 hexadecimal characters")
	}
	return pin, nil
}

func writeSignature(path string, envelope releaseauth.Signature) error {
	encoded, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return fmt.Errorf("encode signature: %w", err)
	}
	encoded = append(encoded, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".signature.XXXXXX")
	if err != nil {
		return fmt.Errorf("create signature: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(encoded); err != nil {
		tmp.Close()
		return fmt.Errorf("write signature: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return fmt.Errorf("set signature permissions: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close signature: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("publish signature: %w", err)
	}
	return nil
}

func checkPrivateKeyPermissions(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return errors.New("private key must not be readable or writable by group or others (chmod 600)")
	}
	return nil
}

func zeroBytes(data []byte) {
	for i := range data {
		data[i] = 0
	}
}

func zeroPrivateKey(key ed25519.PrivateKey) {
	for i := range key {
		key[i] = 0
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
	os.Exit(1)
}
