// Package settings exposes DB-backed application parameters with typed accessors and a memory cache.
package settings

import (
	"log/slog"
	"sync"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/secret"
	"github.com/syberalexis/id-manager/internal/storage"
)

// secretKeys are stored encrypted at rest and decrypted only when used to connect.
var secretKeys = map[string]struct{}{
	domain.SettingADBindPassword:   {},
	domain.SettingLDAPBindPassword: {},
}

// boolKeys must be "true" or "false".
var boolKeys = map[string]struct{}{
	domain.SettingAssociationEnabled: {},
	domain.SettingLDAPLoginEnabled:   {},
	domain.SettingLDAPStartTLS:       {},
}

// defaults applied when a key is absent from the database.
var defaults = map[string]string{
	domain.SettingAssociationEnabled: "false",
	domain.SettingADFilter:           "(objectClass=user)",
	domain.SettingADAttribute:        "sAMAccountName",
	domain.SettingADFirstNameAttr:    "givenName",
	domain.SettingADLastNameAttr:     "sn",
	domain.SettingLDAPLoginEnabled:   "false",
	domain.SettingLDAPStartTLS:       "false",
	domain.SettingLDAPUserAttr:       "sAMAccountName",
}

// editable lists the keys the API is allowed to write.
var editable = map[string]struct{}{
	domain.SettingAssociationEnabled: {},
	domain.SettingADURL:              {},
	domain.SettingADBindDN:           {},
	domain.SettingADBindPassword:     {},
	domain.SettingADBaseDN:           {},
	domain.SettingADFilter:           {},
	domain.SettingADAttribute:        {},
	domain.SettingADFirstNameAttr:    {},
	domain.SettingADLastNameAttr:     {},
	domain.SettingLDAPLoginEnabled:   {},
	domain.SettingLDAPURL:            {},
	domain.SettingLDAPStartTLS:       {},
	domain.SettingLDAPBindDN:         {},
	domain.SettingLDAPBindPassword:   {},
	domain.SettingLDAPBaseDN:         {},
	domain.SettingLDAPUserAttr:       {},
	domain.SettingLDAPAdminGroup:     {},
	domain.SettingLDAPOperatorGroup:  {},
	domain.SettingLDAPReaderGroup:    {},
}

// ADConfig is the resolved Active Directory connection + mapping.
type ADConfig struct {
	URL           string
	BindDN        string
	BindPassword  string
	BaseDN        string
	Filter        string
	Attribute     string
	FirstNameAttr string
	LastNameAttr  string
}

func (c ADConfig) Configured() bool { return c.URL != "" && c.BaseDN != "" && c.Attribute != "" }

// LoginLDAPConfig is the resolved directory login + group→role mapping.
type LoginLDAPConfig struct {
	Enabled       bool
	URL           string
	StartTLS      bool
	BindDN        string
	BindPassword  string
	BaseDN        string
	UserAttr      string
	AdminGroup    string
	OperatorGroup string
	ReaderGroup   string
}

func (c LoginLDAPConfig) Active() bool {
	return c.Enabled && c.URL != "" && c.BaseDN != "" && c.UserAttr != "" &&
		(c.AdminGroup != "" || c.OperatorGroup != "" || c.ReaderGroup != "")
}

type Service struct {
	repo   *storage.SettingRepository
	cipher *secret.Cipher
	mu     sync.RWMutex
	cache  map[string]string
}

func New(repo *storage.SettingRepository, cipher *secret.Cipher) (*Service, error) {
	s := &Service{repo: repo, cipher: cipher}
	if err := s.reload(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) reload() error {
	cache, err := s.repo.GetAll()
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.cache = cache
	s.mu.Unlock()
	return nil
}

func (s *Service) get(key string) string {
	s.mu.RLock()
	v, ok := s.cache[key]
	s.mu.RUnlock()
	if ok && v != "" {
		return v
	}
	return defaults[key]
}

// getSecret returns a secret setting decrypted for use; on a decryption failure (e.g. the key
// changed) it returns empty so the admin is prompted to re-enter it rather than crashing.
func (s *Service) getSecret(key string) string {
	stored := s.get(key)
	if stored == "" {
		return ""
	}
	plain, err := s.cipher.Decrypt(stored)
	if err != nil {
		slog.Warn("could not decrypt secret setting", "key", key, "err", err)
		return ""
	}
	return plain
}

func (s *Service) AssociationEnabled() bool {
	return s.get(domain.SettingAssociationEnabled) == "true"
}

func (s *Service) LoginLDAP() LoginLDAPConfig {
	return LoginLDAPConfig{
		Enabled:       s.get(domain.SettingLDAPLoginEnabled) == "true",
		URL:           s.get(domain.SettingLDAPURL),
		StartTLS:      s.get(domain.SettingLDAPStartTLS) == "true",
		BindDN:        s.get(domain.SettingLDAPBindDN),
		BindPassword:  s.getSecret(domain.SettingLDAPBindPassword),
		BaseDN:        s.get(domain.SettingLDAPBaseDN),
		UserAttr:      s.get(domain.SettingLDAPUserAttr),
		AdminGroup:    s.get(domain.SettingLDAPAdminGroup),
		OperatorGroup: s.get(domain.SettingLDAPOperatorGroup),
		ReaderGroup:   s.get(domain.SettingLDAPReaderGroup),
	}
}

func (s *Service) AD() ADConfig {
	return ADConfig{
		URL:           s.get(domain.SettingADURL),
		BindDN:        s.get(domain.SettingADBindDN),
		BindPassword:  s.getSecret(domain.SettingADBindPassword),
		BaseDN:        s.get(domain.SettingADBaseDN),
		Filter:        s.get(domain.SettingADFilter),
		Attribute:     s.get(domain.SettingADAttribute),
		FirstNameAttr: s.get(domain.SettingADFirstNameAttr),
		LastNameAttr:  s.get(domain.SettingADLastNameAttr),
	}
}

// Set writes one editable key (rejecting unknown keys), then refreshes the cache.
func (s *Service) Set(key, value string) error {
	if _, ok := editable[key]; !ok {
		return apperr.BadRequest("unknown setting: " + key)
	}
	if _, isBool := boolKeys[key]; isBool && value != "true" && value != "false" {
		return apperr.BadRequest(key + " must be 'true' or 'false'")
	}
	stored, err := s.encryptIfSecret(key, value)
	if err != nil {
		return err
	}
	if err := s.repo.Upsert(key, stored); err != nil {
		return err
	}
	return s.reload()
}

// encryptIfSecret encrypts a value destined for a secret key, leaving other keys untouched.
func (s *Service) encryptIfSecret(key, value string) (string, error) {
	if _, isSecret := secretKeys[key]; !isSecret || value == "" {
		return value, nil
	}
	return s.cipher.Encrypt(value)
}

// Seed writes provided overrides (from env/file) for editable keys, skipping empty values. Used at
// startup so deployment config can pre-populate or override stored settings.
func (s *Service) Seed(overrides map[string]string) error {
	for k, v := range overrides {
		if v == "" {
			continue
		}
		if _, ok := editable[k]; !ok {
			continue
		}
		stored, err := s.encryptIfSecret(k, v)
		if err != nil {
			return err
		}
		if err := s.repo.Upsert(k, stored); err != nil {
			return err
		}
	}
	return s.reload()
}

// Public returns the settings safe to expose in the API (bind passwords are masked).
func (s *Service) Public() map[string]any {
	ad := s.AD()
	ldap := s.LoginLDAP()
	return map[string]any{
		domain.SettingAssociationEnabled: s.AssociationEnabled(),
		domain.SettingADURL:              ad.URL,
		domain.SettingADBindDN:           ad.BindDN,
		domain.SettingADBindPassword:     maskSecret(ad.BindPassword),
		domain.SettingADBaseDN:           ad.BaseDN,
		domain.SettingADFilter:           ad.Filter,
		domain.SettingADAttribute:        ad.Attribute,
		domain.SettingADFirstNameAttr:    ad.FirstNameAttr,
		domain.SettingADLastNameAttr:     ad.LastNameAttr,
		domain.SettingLDAPLoginEnabled:   ldap.Enabled,
		domain.SettingLDAPURL:            ldap.URL,
		domain.SettingLDAPStartTLS:       ldap.StartTLS,
		domain.SettingLDAPBindDN:         ldap.BindDN,
		domain.SettingLDAPBindPassword:   maskSecret(ldap.BindPassword),
		domain.SettingLDAPBaseDN:         ldap.BaseDN,
		domain.SettingLDAPUserAttr:       ldap.UserAttr,
		domain.SettingLDAPAdminGroup:     ldap.AdminGroup,
		domain.SettingLDAPOperatorGroup:  ldap.OperatorGroup,
		domain.SettingLDAPReaderGroup:    ldap.ReaderGroup,
	}
}

func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	return "********"
}
