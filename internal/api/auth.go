package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/syberalexis/id-manager/internal/ad"
	"github.com/syberalexis/id-manager/internal/domain"
)

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var req LoginRequest
	if err := decode(r, &req); err != nil {
		return err
	}

	// Try LDAP first when enabled; fall back to local accounts (so the bootstrap admin always works
	// and the directory being unreachable doesn't lock everyone out).
	if role, ok := s.loginLDAP(req); ok {
		s.establishSession(w, strings.ToLower(strings.TrimSpace(req.Email)), role)
		return nil
	}

	user, err := s.users.Authenticate(req.Email, req.Password)
	if err != nil {
		return err
	}
	s.establishSession(w, user.Email, user.Role)
	return nil
}

// loginLDAP authenticates against the directory and provisions the local account on success.
func (s *Server) loginLDAP(req LoginRequest) (domain.Role, bool) {
	cfg := s.settings.LoginLDAP()
	if !cfg.Active() {
		return "", false
	}
	role, err := ad.Authenticate(cfg, req.Email, req.Password)
	if err != nil {
		// Don't fail the request — fall back to local auth — but make the reason visible in debug
		// so an LDAP misconfiguration isn't silently masked as "invalid email or password".
		slog.Debug("ldap login failed, falling back to local authentication", "email", req.Email, "err", err)
		return "", false
	}
	if _, err := s.users.EnsureExternal(req.Email, role); err != nil {
		slog.Warn("ldap login succeeded but provisioning the local user failed", "email", req.Email, "err", err)
		return "", false
	}
	slog.Debug("ldap login succeeded", "email", req.Email, "role", role)
	return role, true
}

func (s *Server) establishSession(w http.ResponseWriter, subject string, role domain.Role) {
	value := s.signer.Sign(subject, role, s.sessionTTL, s.now())
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.sessionTTL.Seconds()),
	})
	writeJSON(w, http.StatusOK, s.meResponse(&domain.Identity{Role: role, Subject: subject}))
}

// authConfig is public: it lets the login page accept a plain username (not only an email) when an
// external directory login is active.
func (s *Server) authConfig(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, http.StatusOK, AuthConfigResponse{LDAPLoginEnabled: s.settings.LoginLDAP().Active()})
	return nil
}

func (s *Server) logout(w http.ResponseWriter, _ *http.Request) error {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	writeJSON(w, http.StatusOK, s.meResponse(identityOf(r)))
	return nil
}

func (s *Server) meResponse(id *domain.Identity) MeResponse {
	return MeResponse{
		Subject:            id.Subject,
		Role:               id.Role,
		ViaAPIToken:        id.ViaAPIToken,
		AssociationEnabled: s.settings.AssociationEnabled(),
	}
}
