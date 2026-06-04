package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
)

// role aliases kept local so route definitions read cleanly.
const (
	roleReader   = domain.RoleReader
	roleOperator = domain.RoleOperator
	roleAdmin    = domain.RoleAdmin
)

type ctxKey int

const identityKey ctxKey = 0

// guard resolves the caller (API token or session cookie), enforces the minimum role, then runs h.
func (s *Server) guard(min domain.Role, h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := s.resolveIdentity(r)
		if id == nil {
			writeError(w, apperr.Unauthorized("authentication required"))
			return
		}
		if !roleAllows(id.Role, min) {
			writeError(w, apperr.Forbidden("insufficient permissions for this action"))
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), identityKey, id))
		if err := h(w, r); err != nil {
			writeError(w, err)
		}
	}
}

// resolveIdentity prefers a Bearer API token, then a signed session cookie; nil if neither is valid.
func (s *Server) resolveIdentity(r *http.Request) *domain.Identity {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		clear := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
		if t, err := s.tokens.Resolve(clear); err == nil && t != nil {
			return &domain.Identity{Role: t.Role, Subject: t.Name, ViaAPIToken: true}
		}
		return nil
	}
	if c, err := r.Cookie(sessionCookie); err == nil {
		if id, err := s.signer.Verify(c.Value, s.now()); err == nil {
			return id
		}
	}
	return nil
}

func roleAllows(have, min domain.Role) bool {
	return have.Rank() >= min.Rank()
}

func identityOf(r *http.Request) *domain.Identity {
	id, _ := r.Context().Value(identityKey).(*domain.Identity)
	return id
}
