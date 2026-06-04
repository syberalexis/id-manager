package api

import (
	"net/http"

	"github.com/syberalexis/id-manager/internal/ad"
	"github.com/syberalexis/id-manager/internal/service"
	"github.com/syberalexis/id-manager/internal/settings"
)

// ---- users --------------------------------------------------------------

func (s *Server) listUsers(w http.ResponseWriter, _ *http.Request) error {
	users, err := s.users.List()
	if err != nil {
		return err
	}
	out := make([]UserResponse, 0, len(users))
	for i := range users {
		out = append(out, userResponse(&users[i]))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) error {
	var req CreateUserRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	user, err := s.users.Create(req.Email, req.Password, req.role())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, userResponse(user))
	return nil
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	var req UpdateUserRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	user, err := s.users.Update(id, req.Role, req.Password)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, userResponse(user))
	return nil
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	if err := s.users.Delete(id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- API tokens ---------------------------------------------------------

func (s *Server) listTokens(w http.ResponseWriter, _ *http.Request) error {
	tokens, err := s.tokens.List()
	if err != nil {
		return err
	}
	out := make([]TokenResponse, 0, len(tokens))
	for i := range tokens {
		out = append(out, tokenResponse(&tokens[i]))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) createToken(w http.ResponseWriter, r *http.Request) error {
	var req CreateTokenRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	clear, token, err := s.tokens.Create(req.Name, req.role())
	if err != nil {
		return err
	}
	// The clear token is returned only here, once.
	writeJSON(w, http.StatusCreated, CreatedTokenResponse{
		TokenResponse: tokenResponse(token),
		Token:         clear,
	})
	return nil
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	deleted, err := s.tokens.Delete(id)
	if err != nil {
		return err
	}
	if !deleted {
		return notFound("token", id)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- settings -----------------------------------------------------------

func (s *Server) getSettings(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, http.StatusOK, s.settings.Public())
	return nil
}

func (s *Server) updateSettings(w http.ResponseWriter, r *http.Request) error {
	var req map[string]string
	if err := decode(r, &req); err != nil {
		return err
	}
	for key, value := range req {
		if err := s.settings.Set(key, value); err != nil {
			return err
		}
	}
	writeJSON(w, http.StatusOK, s.settings.Public())
	return nil
}

// ---- Active Directory ---------------------------------------------------

func (s *Server) testAD(w http.ResponseWriter, r *http.Request) error {
	var req ADConfigRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	records, err := ad.Fetch(s.resolveADConfig(req))
	if err != nil {
		return err
	}
	preview := make([]ImportEntryResponse, 0, 5)
	for i, rec := range records {
		if i >= 5 {
			break
		}
		preview = append(preview, ImportEntryResponse{Value: rec.Value, FirstName: rec.FirstName, LastName: rec.LastName})
	}
	writeJSON(w, http.StatusOK, ADTestResponse{Found: len(records), Sample: preview})
	return nil
}

func (s *Server) importAD(w http.ResponseWriter, r *http.Request) error {
	var req ADConfigRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	// Validate the requested type before connecting, so a bad type fails fast.
	if _, err := service.ResolveImportType(req.Type); err != nil {
		return err
	}
	records, err := ad.Fetch(s.resolveADConfig(req))
	if err != nil {
		return err
	}
	entries := make([]service.ImportEntry, 0, len(records))
	for _, rec := range records {
		entries = append(entries, service.ImportEntry{Value: rec.Value, FirstName: rec.FirstName, LastName: rec.LastName})
	}
	summary, err := s.identifiers.Import(entries, req.Type)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, summary)
	return nil
}

func (s *Server) testLDAP(w http.ResponseWriter, r *http.Request) error {
	cfg, err := s.resolveLDAPConfig(r)
	if err != nil {
		return err
	}
	if err := ad.TestLogin(cfg); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "connexion LDAP réussie"})
	return nil
}

// resolveADConfig builds the AD config from the request body (the form values being edited), falling
// back to the persisted/seeded settings for any blank field — so nothing needs to be saved first.
func (s *Server) resolveADConfig(req ADConfigRequest) settings.ADConfig {
	persisted := s.settings.AD()
	if !req.provided() {
		return persisted
	}
	cfg := req.toConfig()
	if cfg.BindPassword == "" {
		cfg.BindPassword = persisted.BindPassword
	}
	if cfg.Filter == "" {
		cfg.Filter = persisted.Filter
	}
	if cfg.Attribute == "" {
		cfg.Attribute = persisted.Attribute
	}
	if cfg.FirstNameAttr == "" {
		cfg.FirstNameAttr = persisted.FirstNameAttr
	}
	if cfg.LastNameAttr == "" {
		cfg.LastNameAttr = persisted.LastNameAttr
	}
	return cfg
}

func (s *Server) resolveLDAPConfig(r *http.Request) (settings.LoginLDAPConfig, error) {
	var req LDAPConfigRequest
	if err := decode(r, &req); err != nil {
		return settings.LoginLDAPConfig{}, err
	}
	persisted := s.settings.LoginLDAP()
	if !req.provided() {
		return persisted, nil
	}
	cfg := req.toConfig()
	if cfg.BindPassword == "" {
		cfg.BindPassword = persisted.BindPassword
	}
	if cfg.UserAttr == "" {
		cfg.UserAttr = persisted.UserAttr
	}
	return cfg, nil
}
