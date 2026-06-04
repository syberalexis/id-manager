package service

import (
	"crypto/rand"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/auth"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/storage"
)

const minPasswordLen = 8

// UserService manages human accounts and authentication.
type UserService struct {
	repo *storage.UserRepository
	now  func() time.Time
}

func NewUserService(repo *storage.UserRepository, now func() time.Time) *UserService {
	return &UserService{repo: repo, now: now}
}

// Authenticate verifies email + password, returning Unauthorized on any mismatch.
func (s *UserService) Authenticate(email, password string) (*domain.User, error) {
	u, err := s.repo.FindByEmail(normalizeEmail(email))
	if err != nil {
		return nil, err
	}
	if u == nil || !auth.CheckPassword(u.PasswordHash, password) {
		return nil, apperr.Unauthorized("invalid email or password")
	}
	return u, nil
}

func (s *UserService) Create(email, password string, role domain.Role) (*domain.User, error) {
	email = normalizeEmail(email)
	if email == "" || !strings.Contains(email, "@") {
		return nil, apperr.BadRequest("a valid email is required")
	}
	if len(password) < minPasswordLen {
		return nil, apperr.BadRequest("password must be at least 8 characters")
	}
	if !role.Valid() {
		return nil, apperr.BadRequest("role must be 'admin' or 'reader'")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	return s.repo.Insert(&domain.User{Email: email, PasswordHash: hash, Role: role, CreatedAt: s.now()})
}

func (s *UserService) List() ([]domain.User, error) { return s.repo.FindAll() }

// Delete removes a user but refuses to delete the last remaining admin.
func (s *UserService) Delete(id int64) error {
	users, err := s.repo.FindAll()
	if err != nil {
		return err
	}
	var target *domain.User
	admins := 0
	for i := range users {
		if users[i].Role == domain.RoleAdmin {
			admins++
		}
		if users[i].ID == id {
			target = &users[i]
		}
	}
	if target == nil {
		return apperr.NotFound("no user with id " + strconv.FormatInt(id, 10))
	}
	if target.Role == domain.RoleAdmin && admins <= 1 {
		return apperr.BadRequest("cannot delete the last admin")
	}
	if _, err := s.repo.DeleteByID(id); err != nil {
		return err
	}
	return nil
}

// Update changes a user's role and/or password (both optional). It refuses to demote the last
// admin. Email is immutable (it is the identity, and the directory key for LDAP-provisioned users).
func (s *UserService) Update(id int64, role *domain.Role, password *string) (*domain.User, error) {
	users, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	var target *domain.User
	admins := 0
	for i := range users {
		if users[i].Role == domain.RoleAdmin {
			admins++
		}
		if users[i].ID == id {
			target = &users[i]
		}
	}
	if target == nil {
		return nil, apperr.NotFound("no user with id " + strconv.FormatInt(id, 10))
	}

	if role != nil {
		if !role.Valid() {
			return nil, apperr.BadRequest("role must be 'admin', 'operator' or 'reader'")
		}
		if target.Role == domain.RoleAdmin && *role != domain.RoleAdmin && admins <= 1 {
			return nil, apperr.BadRequest("cannot demote the last admin")
		}
		if *role != target.Role {
			if err := s.repo.UpdateRole(id, *role); err != nil {
				return nil, err
			}
			target.Role = *role
		}
	}

	if password != nil {
		if len(*password) < minPasswordLen {
			return nil, apperr.BadRequest("password must be at least 8 characters")
		}
		hash, err := auth.HashPassword(*password)
		if err != nil {
			return nil, err
		}
		if err := s.repo.UpdatePassword(id, hash); err != nil {
			return nil, err
		}
		target.PasswordHash = hash
	}
	return target, nil
}

// EnsureExternal creates or updates the local record for a user authenticated by an external
// directory (LDAP). No password is usable locally — a random hash is stored — and the role is
// kept in sync with the directory on each login.
func (s *UserService) EnsureExternal(email string, role domain.Role) (*domain.User, error) {
	email = normalizeEmail(email)
	existing, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if existing.Role != role {
			existing.Role = role
			if err := s.repo.UpdateRole(existing.ID, role); err != nil {
				return nil, err
			}
		}
		return existing, nil
	}
	hash, err := auth.HashPassword(randomSecret())
	if err != nil {
		return nil, err
	}
	return s.repo.Insert(&domain.User{Email: email, PasswordHash: hash, Role: role, CreatedAt: s.now()})
}

// EnsureSeedAdmin creates the initial admin from env-provided credentials when no users exist yet.
func (s *UserService) EnsureSeedAdmin(email, password string) (bool, error) {
	n, err := s.repo.Count()
	if err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	if _, err := s.Create(email, password, domain.RoleAdmin); err != nil {
		return false, err
	}
	return true, nil
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// randomSecret is an unguessable string used as the local password of externally-authenticated
// users, so DB password login can never match them.
func randomSecret() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "external-account-no-local-login"
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}
