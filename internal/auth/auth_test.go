package auth

import (
	"testing"
	"time"

	"github.com/syberalexis/id-manager/internal/domain"
)

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := HashPassword("s3cret-pass")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "s3cret-pass") {
		t.Error("correct password rejected")
	}
	if CheckPassword(hash, "wrong") {
		t.Error("wrong password accepted")
	}
}

func TestAPITokenHashIsStable(t *testing.T) {
	clear, hash, err := NewAPIToken()
	if err != nil {
		t.Fatal(err)
	}
	if hash != HashToken(clear) {
		t.Error("hash of clear token does not match stored hash")
	}
	if len(clear) < 20 || clear[:4] != "idm_" {
		t.Errorf("unexpected token format: %q", clear)
	}
}

func TestSessionSignVerifyRoundTrip(t *testing.T) {
	s := NewSigner([]byte("test-secret"))
	now := time.Unix(1_700_000_000, 0)
	value := s.Sign("admin@local", domain.RoleAdmin, time.Hour, now)

	id, err := s.Verify(value, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("verify failed: %v", err)
	}
	if id.Subject != "admin@local" || id.Role != domain.RoleAdmin {
		t.Errorf("got %+v", id)
	}
}

func TestSessionRejectsExpired(t *testing.T) {
	s := NewSigner([]byte("k"))
	now := time.Unix(1_700_000_000, 0)
	value := s.Sign("u", domain.RoleReader, time.Minute, now)
	if _, err := s.Verify(value, now.Add(2*time.Minute)); err == nil {
		t.Error("expected expired session to be rejected")
	}
}

func TestSessionRejectsTamper(t *testing.T) {
	s := NewSigner([]byte("k"))
	now := time.Unix(1_700_000_000, 0)
	value := s.Sign("u", domain.RoleReader, time.Hour, now)
	if _, err := s.Verify(value+"x", now); err == nil {
		t.Error("expected tampered session to be rejected")
	}
	other := NewSigner([]byte("different"))
	if _, err := other.Verify(value, now); err == nil {
		t.Error("expected signature from a different key to be rejected")
	}
}
