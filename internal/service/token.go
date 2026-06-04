package service

import (
	"strings"
	"time"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/auth"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/storage"
)

// TokenService manages API tokens used by scripts.
type TokenService struct {
	repo *storage.TokenRepository
	now  func() time.Time
}

func NewTokenService(repo *storage.TokenRepository, now func() time.Time) *TokenService {
	return &TokenService{repo: repo, now: now}
}

// Create mints a token; the clear value is returned once and never stored.
func (s *TokenService) Create(name string, role domain.Role) (clear string, token *domain.APIToken, err error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", nil, apperr.BadRequest("token name is required")
	}
	if !role.Valid() {
		return "", nil, apperr.BadRequest("role must be 'admin' or 'reader'")
	}
	clear, hash, err := auth.NewAPIToken()
	if err != nil {
		return "", nil, err
	}
	saved, err := s.repo.Insert(&domain.APIToken{
		Name: name, TokenHash: hash, Role: role, CreatedAt: s.now(),
	})
	if err != nil {
		return "", nil, err
	}
	return clear, saved, nil
}

func (s *TokenService) List() ([]domain.APIToken, error) { return s.repo.FindAll() }

func (s *TokenService) Delete(id int64) (bool, error) { return s.repo.DeleteByID(id) }

// Resolve maps a clear bearer token to its record (nil if unknown), updating last-used.
func (s *TokenService) Resolve(clear string) (*domain.APIToken, error) {
	t, err := s.repo.FindByHash(auth.HashToken(clear))
	if err != nil || t == nil {
		return nil, err
	}
	s.repo.TouchLastUsed(t.ID, s.now())
	return t, nil
}
