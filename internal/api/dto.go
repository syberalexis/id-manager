package api

import (
	"strings"
	"time"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/service"
	"github.com/syberalexis/id-manager/internal/settings"
)

// APIError is the body returned for any non-2xx response.
type APIError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// ---- identifiers --------------------------------------------------------

// GenerateRequest is the body for identifier generation. Relevant fields depend on Type. firstName /
// lastName feed NAME_BASED generation and, when association is enabled, the stored link.
type GenerateRequest struct {
	Type      domain.IdentifierType `json:"type"`
	FirstName string                `json:"firstName"`
	LastName  string                `json:"lastName"`
	Pattern   string                `json:"pattern"`
}

func (r GenerateRequest) toSpec() (domain.GenerationSpec, error) {
	switch r.Type {
	case domain.NameBased:
		if err := requireText("firstName", r.FirstName); err != nil {
			return nil, err
		}
		if err := requireText("lastName", r.LastName); err != nil {
			return nil, err
		}
		if err := requireText("pattern", r.Pattern); err != nil {
			return nil, err
		}
		return domain.NameBasedSpec{FirstName: r.FirstName, LastName: r.LastName, Pattern: r.Pattern}, nil
	case domain.RandomPattern:
		if err := requireText("pattern", r.Pattern); err != nil {
			return nil, err
		}
		return domain.PatternSpec{Pattern: r.Pattern}, nil
	case domain.Manual, domain.AD:
		return nil, apperr.BadRequest("type " + string(r.Type) + " is not generated; POST /api/identifiers to register it")
	case "":
		return nil, apperr.BadRequest("type is required (NAME_BASED or RANDOM_PATTERN)")
	default:
		return nil, apperr.BadRequest("unknown type: " + string(r.Type))
	}
}

func (r GenerateRequest) association() *service.Association {
	return association(r.FirstName, r.LastName)
}

// CreateRequest registers an existing identifier value verbatim, with the generation type it came
// from (defaults to MANUAL) and an optional association.
type CreateRequest struct {
	Value     string                `json:"value"`
	Type      domain.IdentifierType `json:"type"`
	FirstName string                `json:"firstName"`
	LastName  string                `json:"lastName"`
}

func (r CreateRequest) validatedValue() (string, error) {
	v := strings.TrimSpace(r.Value)
	if v == "" {
		return "", apperr.BadRequest("value is required")
	}
	return v, nil
}

func (r CreateRequest) association() *service.Association {
	return association(r.FirstName, r.LastName)
}

func association(first, last string) *service.Association {
	if strings.TrimSpace(first) == "" && strings.TrimSpace(last) == "" {
		return nil
	}
	return &service.Association{FirstName: first, LastName: last}
}

// CreateBlockedPatternRequest adds a regex to the global exclusion list.
type CreateBlockedPatternRequest struct {
	Pattern string `json:"pattern"`
}

func (r CreateBlockedPatternRequest) validatedPattern() (string, error) {
	p := strings.TrimSpace(r.Pattern)
	if p == "" {
		return "", apperr.BadRequest("pattern is required")
	}
	return p, nil
}

// IdentifierResponse is the wire representation of an identifier.
type IdentifierResponse struct {
	ID                  int64                 `json:"id"`
	Value               string                `json:"value"`
	Type                domain.IdentifierType `json:"type"`
	AssociatedFirstName *string               `json:"associatedFirstName,omitempty"`
	AssociatedLastName  *string               `json:"associatedLastName,omitempty"`
	CreatedAt           time.Time             `json:"createdAt"`
}

func identifierResponse(i *domain.Identifier) IdentifierResponse {
	return IdentifierResponse{
		ID:                  i.ID,
		Value:               i.Value,
		Type:                i.Type,
		AssociatedFirstName: i.AssociatedFirstName,
		AssociatedLastName:  i.AssociatedLastName,
		CreatedAt:           i.CreatedAt,
	}
}

// BlockedPatternResponse is the wire representation of a blocked pattern.
type BlockedPatternResponse struct {
	ID        int64     `json:"id"`
	Pattern   string    `json:"pattern"`
	CreatedAt time.Time `json:"createdAt"`
}

func blockedPatternResponse(b *domain.BlockedPattern) BlockedPatternResponse {
	return BlockedPatternResponse{ID: b.ID, Pattern: b.Pattern, CreatedAt: b.CreatedAt}
}

// ---- auth ---------------------------------------------------------------

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type MeResponse struct {
	Subject            string      `json:"subject"`
	Role               domain.Role `json:"role"`
	ViaAPIToken        bool        `json:"viaApiToken"`
	AssociationEnabled bool        `json:"associationEnabled"`
}

// AuthConfigResponse is public (pre-login) and tells the UI how to render the login form. When an
// external directory is active, the identifier may be a plain username (not only an email).
type AuthConfigResponse struct {
	LDAPLoginEnabled bool `json:"ldapLoginEnabled"`
}

// ---- users --------------------------------------------------------------

type CreateUserRequest struct {
	Email    string      `json:"email"`
	Password string      `json:"password"`
	Role     domain.Role `json:"role"`
}

func (r CreateUserRequest) role() domain.Role { return r.Role }

// UpdateUserRequest edits a user; omitted fields (nil) are left unchanged.
type UpdateUserRequest struct {
	Role     *domain.Role `json:"role"`
	Password *string      `json:"password"`
}

type UserResponse struct {
	ID        int64       `json:"id"`
	Email     string      `json:"email"`
	Role      domain.Role `json:"role"`
	CreatedAt time.Time   `json:"createdAt"`
}

func userResponse(u *domain.User) UserResponse {
	return UserResponse{ID: u.ID, Email: u.Email, Role: u.Role, CreatedAt: u.CreatedAt}
}

// ---- tokens -------------------------------------------------------------

type CreateTokenRequest struct {
	Name string      `json:"name"`
	Role domain.Role `json:"role"`
}

func (r CreateTokenRequest) role() domain.Role { return r.Role }

type TokenResponse struct {
	ID         int64       `json:"id"`
	Name       string      `json:"name"`
	Role       domain.Role `json:"role"`
	CreatedAt  time.Time   `json:"createdAt"`
	LastUsedAt *time.Time  `json:"lastUsedAt,omitempty"`
}

func tokenResponse(t *domain.APIToken) TokenResponse {
	return TokenResponse{ID: t.ID, Name: t.Name, Role: t.Role, CreatedAt: t.CreatedAt, LastUsedAt: t.LastUsedAt}
}

// CreatedTokenResponse adds the clear token, returned only once at creation.
type CreatedTokenResponse struct {
	TokenResponse
	Token string `json:"token"`
}

// ---- AD -----------------------------------------------------------------

type ImportEntryResponse struct {
	Value     string `json:"value"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}

type ADTestResponse struct {
	Found  int                   `json:"found"`
	Sample []ImportEntryResponse `json:"sample"`
}

// ADConfigRequest carries an AD connection in the request body so the import can be tested and run
// with the values currently in the form, without persisting them.
type ADConfigRequest struct {
	URL           string                `json:"url"`
	BindDN        string                `json:"bindDn"`
	BindPassword  string                `json:"bindPassword"`
	BaseDN        string                `json:"baseDn"`
	Filter        string                `json:"filter"`
	Attribute     string                `json:"attribute"`
	FirstNameAttr string                `json:"firstNameAttr"`
	LastNameAttr  string                `json:"lastNameAttr"`
	Type          domain.IdentifierType `json:"type"` // type assigned to imported identifiers (default AD)
}

func (r ADConfigRequest) provided() bool { return strings.TrimSpace(r.URL) != "" }

func (r ADConfigRequest) toConfig() settings.ADConfig {
	return settings.ADConfig{
		URL:           strings.TrimSpace(r.URL),
		BindDN:        strings.TrimSpace(r.BindDN),
		BindPassword:  r.BindPassword,
		BaseDN:        strings.TrimSpace(r.BaseDN),
		Filter:        strings.TrimSpace(r.Filter),
		Attribute:     strings.TrimSpace(r.Attribute),
		FirstNameAttr: strings.TrimSpace(r.FirstNameAttr),
		LastNameAttr:  strings.TrimSpace(r.LastNameAttr),
	}
}

// LDAPConfigRequest carries a login-LDAP connection in the request body so it can be tested with the
// values currently in the Settings form.
type LDAPConfigRequest struct {
	URL           string `json:"url"`
	StartTLS      bool   `json:"startTls"`
	BindDN        string `json:"bindDn"`
	BindPassword  string `json:"bindPassword"`
	BaseDN        string `json:"baseDn"`
	UserAttr      string `json:"userAttr"`
	AdminGroup    string `json:"adminGroup"`
	OperatorGroup string `json:"operatorGroup"`
	ReaderGroup   string `json:"readerGroup"`
}

func (r LDAPConfigRequest) provided() bool { return strings.TrimSpace(r.URL) != "" }

func (r LDAPConfigRequest) toConfig() settings.LoginLDAPConfig {
	return settings.LoginLDAPConfig{
		Enabled:       true,
		URL:           strings.TrimSpace(r.URL),
		StartTLS:      r.StartTLS,
		BindDN:        strings.TrimSpace(r.BindDN),
		BindPassword:  r.BindPassword,
		BaseDN:        strings.TrimSpace(r.BaseDN),
		UserAttr:      strings.TrimSpace(r.UserAttr),
		AdminGroup:    strings.TrimSpace(r.AdminGroup),
		OperatorGroup: strings.TrimSpace(r.OperatorGroup),
		ReaderGroup:   strings.TrimSpace(r.ReaderGroup),
	}
}

func requireText(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return apperr.BadRequest(field + " is required for this type")
	}
	return nil
}
