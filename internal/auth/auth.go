// Package auth provides password hashing, API token generation and signed session cookies.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/syberalexis/id-manager/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// ---- passwords ----------------------------------------------------------

func HashPassword(plain string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(h), err
}

func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// ---- API tokens ---------------------------------------------------------

const tokenPrefix = "idm_"

// NewAPIToken returns a fresh clear-text token (shown once) and its SHA-256 hash (stored).
func NewAPIToken() (clear, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	clear = tokenPrefix + base64.RawURLEncoding.EncodeToString(buf)
	return clear, HashToken(clear), nil
}

func HashToken(clear string) string {
	sum := sha256.Sum256([]byte(clear))
	return hex.EncodeToString(sum[:])
}

// ---- session cookies ----------------------------------------------------

// Signer creates and verifies HMAC-signed session values: base64(claims).base64(sig).
type Signer struct {
	secret []byte
}

func NewSigner(secret []byte) *Signer { return &Signer{secret: secret} }

type claims struct {
	Sub  string `json:"sub"`
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

func (s *Signer) Sign(subject string, role domain.Role, ttl time.Duration, now time.Time) string {
	payload, _ := json.Marshal(claims{Sub: subject, Role: string(role), Exp: now.Add(ttl).Unix()})
	body := base64.RawURLEncoding.EncodeToString(payload)
	return body + "." + s.sign(body)
}

// Verify checks the signature and expiry, returning the encoded identity.
func (s *Signer) Verify(value string, now time.Time) (*domain.Identity, error) {
	body, sig, ok := cut(value)
	if !ok {
		return nil, fmt.Errorf("malformed session")
	}
	if subtle.ConstantTimeCompare([]byte(sig), []byte(s.sign(body))) != 1 {
		return nil, fmt.Errorf("bad session signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return nil, err
	}
	var c claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	if now.Unix() > c.Exp {
		return nil, fmt.Errorf("session expired")
	}
	return &domain.Identity{Role: domain.Role(c.Role), Subject: c.Sub}, nil
}

func (s *Signer) sign(body string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func cut(value string) (body, sig string, ok bool) {
	for i := len(value) - 1; i >= 0; i-- {
		if value[i] == '.' {
			return value[:i], value[i+1:], true
		}
	}
	return "", "", false
}
