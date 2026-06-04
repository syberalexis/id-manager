// Package secret encrypts sensitive settings (directory bind passwords) at rest with AES-256-GCM.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

// prefix tags ciphertext so legacy/plaintext values can be told apart and migrated transparently.
const prefix = "enc:v1:"

type Cipher struct {
	aead cipher.AEAD
}

// New derives a 32-byte AES key from key (any length) via SHA-256.
func New(key []byte) (*Cipher, error) {
	sum := sha256.Sum256(key)
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt returns a tagged, base64 ciphertext (empty input stays empty).
func (c *Cipher) Encrypt(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := c.aead.Seal(nonce, nonce, []byte(plain), nil)
	return prefix + base64.RawURLEncoding.EncodeToString(ct), nil
}

// Decrypt reverses Encrypt. A value without the tag is returned as-is (plaintext written before
// encryption was enabled, or seeded directly).
func (c *Cipher) Decrypt(stored string) (string, error) {
	if !strings.HasPrefix(stored, prefix) {
		return stored, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(stored, prefix))
	if err != nil {
		return "", err
	}
	ns := c.aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("ciphertext too short")
	}
	plain, err := c.aead.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// Encrypted reports whether a stored value is already ciphertext.
func Encrypted(stored string) bool { return strings.HasPrefix(stored, prefix) }
