package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Cipher struct {
	aead cipher.AEAD
}

func LoadCipher(path string) (*Cipher, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read master key: %w", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat master key: %w", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("master key must not be readable by group or others")
	}
	key, err := decodeKey(strings.TrimSpace(string(data)))
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm: %w", err)
	}
	return &Cipher{aead: aead}, nil
}

func decodeKey(value string) ([]byte, error) {
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if key, err := enc.DecodeString(value); err == nil && len(key) == 32 {
			return key, nil
		}
	}
	return nil, errors.New("master key must be 32 bytes encoded as base64")
}

func (c *Cipher) Seal(plaintext, aad []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, plaintext, aad), nil
}

const (
	sourceAADPrefix       = "livedock:v1:source:"
	legacySourceAADPrefix = "camdeck:v1:source:"
)

// SourceAAD binds new source ciphertext to the LiveDock identity.
func SourceAAD(cameraID, field string) []byte {
	return sourceAAD(sourceAADPrefix, cameraID, field)
}

func sourceAAD(prefix, cameraID, field string) []byte {
	return []byte(prefix + cameraID + ":" + field)
}

// OpenSource reads source ciphertext written with either the current LiveDock
// AAD or the legacy CamDeck AAD. The legacy path is read-only and exists so a
// migrated database keeps decrypting credentials until records are rewritten.
func (c *Cipher) OpenSource(ciphertext []byte, cameraID, field string) ([]byte, error) {
	plaintext, err := c.Open(ciphertext, SourceAAD(cameraID, field))
	if err == nil {
		return plaintext, nil
	}
	return c.Open(ciphertext, sourceAAD(legacySourceAADPrefix, cameraID, field))
}

func (c *Cipher) Open(ciphertext, aad []byte) ([]byte, error) {
	if len(ciphertext) < c.aead.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	nonce, body := ciphertext[:c.aead.NonceSize()], ciphertext[c.aead.NonceSize():]
	plaintext, err := c.aead.Open(nil, nonce, body, aad)
	if err != nil {
		return nil, errors.New("cannot decrypt value")
	}
	return plaintext, nil
}
