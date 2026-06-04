// Package ad reads entries from an Active Directory / LDAP server to populate the database.
package ad

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/go-ldap/ldap/v3"
	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/settings"
)

// Record is one directory entry projected onto the configured attributes.
type Record struct {
	Value     string
	FirstName string
	LastName  string
}

// connect dials the directory, optionally upgrades to TLS via StartTLS, and binds the service
// account (or stays anonymous when no bind DN is given).
func connect(rawURL string, startTLS bool, bindDN, bindPassword string) (*ldap.Conn, error) {
	slog.Debug("ldap: dialing", "url", rawURL, "startTLS", startTLS)
	conn, err := ldap.DialURL(rawURL)
	if err != nil {
		return nil, apperr.Upstream("LDAP connection failed: " + err.Error())
	}
	if startTLS {
		if u, perr := url.Parse(rawURL); perr == nil && strings.EqualFold(u.Scheme, "ldap") {
			if err := conn.StartTLS(&tls.Config{ServerName: u.Hostname()}); err != nil {
				conn.Close()
				return nil, apperr.Upstream("LDAP StartTLS failed: " + err.Error())
			}
			slog.Debug("ldap: StartTLS established", "host", u.Hostname())
		} else {
			slog.Debug("ldap: StartTLS requested but URL is not ldap:// — skipped", "url", rawURL)
		}
	}
	if bindDN != "" {
		if err := conn.Bind(bindDN, bindPassword); err != nil {
			conn.Close()
			return nil, apperr.Upstream("LDAP service bind failed: " + err.Error() + bindHint(err.Error(), bindPassword))
		}
		slog.Debug("ldap: service bind ok", "bindDN", bindDN)
	} else {
		slog.Debug("ldap: no bind DN set — using an anonymous connection")
	}
	return conn, nil
}

// Fetch connects with the given config, searches under the base DN and returns one record per entry
// that has a non-empty value attribute. Used both for the import and for the "test connection" call.
func Fetch(cfg settings.ADConfig) ([]Record, error) {
	if !cfg.Configured() {
		return nil, apperr.BadRequest("AD is not configured (url, base DN and attribute are required)")
	}

	conn, err := connect(cfg.URL, false, cfg.BindDN, cfg.BindPassword)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	attrs := uniqueNonEmpty(cfg.Attribute, cfg.FirstNameAttr, cfg.LastNameAttr)
	req := ldap.NewSearchRequest(
		cfg.BaseDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		filterOrDefault(cfg.Filter),
		attrs,
		nil,
	)

	slog.Debug("ad: searching", "baseDN", cfg.BaseDN, "filter", filterOrDefault(cfg.Filter), "attribute", cfg.Attribute)
	res, err := conn.SearchWithPaging(req, 1000)
	if err != nil {
		return nil, apperr.Upstream("AD search failed: " + err.Error())
	}

	out := make([]Record, 0, len(res.Entries))
	for _, e := range res.Entries {
		value := strings.TrimSpace(e.GetAttributeValue(cfg.Attribute))
		if value == "" {
			continue
		}
		out = append(out, Record{
			Value:     value,
			FirstName: e.GetAttributeValue(cfg.FirstNameAttr),
			LastName:  e.GetAttributeValue(cfg.LastNameAttr),
		})
	}
	slog.Debug("ad: search done", "entries", len(res.Entries), "kept", len(out))
	return out, nil
}

// Authenticate verifies username/password against the directory and derives the role from group
// membership (admin takes precedence over reader). No synchronisation happens here — the caller
// creates the local account on the first successful login. Returns Unauthorized on a credential
// mismatch and Forbidden when the user is in none of the mapped groups.
func Authenticate(cfg settings.LoginLDAPConfig, username, password string) (domain.Role, error) {
	if !cfg.Active() {
		return "", apperr.BadRequest("LDAP login is not configured")
	}
	if strings.TrimSpace(username) == "" || password == "" {
		return "", apperr.Unauthorized("invalid email or password")
	}

	conn, err := connect(cfg.URL, cfg.StartTLS, cfg.BindDN, cfg.BindPassword)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	filter := fmt.Sprintf("(%s=%s)", cfg.UserAttr, ldap.EscapeFilter(username))
	slog.Debug("ldap: searching user", "baseDN", cfg.BaseDN, "filter", filter)
	req := ldap.NewSearchRequest(
		cfg.BaseDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 2, 0, false,
		filter,
		[]string{"memberOf"},
		nil,
	)
	res, err := conn.Search(req)
	if err != nil {
		return "", apperr.Upstream("LDAP search failed: " + err.Error())
	}
	if len(res.Entries) != 1 {
		slog.Debug("ldap: user lookup did not return exactly one entry",
			"entries", len(res.Entries), "filter", filter, "baseDN", cfg.BaseDN)
		return "", apperr.Unauthorized("invalid email or password")
	}
	entry := res.Entries[0]
	groups := entry.GetAttributeValues("memberOf")
	slog.Debug("ldap: user found", "dn", entry.DN, "memberOf", groups)

	// Verify the password by binding as the user.
	if err := conn.Bind(entry.DN, password); err != nil {
		slog.Debug("ldap: user bind (password check) failed", "dn", entry.DN, "err", err)
		return "", apperr.Unauthorized("invalid email or password")
	}

	if cfg.AdminGroup != "" && matchesGroup(groups, cfg.AdminGroup) {
		slog.Debug("ldap: matched admin group", "group", cfg.AdminGroup)
		return domain.RoleAdmin, nil
	}
	if cfg.OperatorGroup != "" && matchesGroup(groups, cfg.OperatorGroup) {
		slog.Debug("ldap: matched operator group", "group", cfg.OperatorGroup)
		return domain.RoleOperator, nil
	}
	if cfg.ReaderGroup != "" && matchesGroup(groups, cfg.ReaderGroup) {
		slog.Debug("ldap: matched reader group", "group", cfg.ReaderGroup)
		return domain.RoleReader, nil
	}
	slog.Debug("ldap: no authorized group matched",
		"adminGroup", cfg.AdminGroup, "operatorGroup", cfg.OperatorGroup, "readerGroup", cfg.ReaderGroup, "memberOf", groups)
	return "", apperr.Forbidden("account is not a member of an authorized group")
}

// TestLogin verifies the directory is reachable, the service account binds (and StartTLS succeeds
// when enabled), and the base DN is searchable — without authenticating any end user.
func TestLogin(cfg settings.LoginLDAPConfig) error {
	if cfg.URL == "" || cfg.BaseDN == "" {
		return apperr.BadRequest("LDAP is not configured (url and base DN are required)")
	}
	conn, err := connect(cfg.URL, cfg.StartTLS, cfg.BindDN, cfg.BindPassword)
	if err != nil {
		return err
	}
	defer conn.Close()

	req := ldap.NewSearchRequest(
		cfg.BaseDN,
		ldap.ScopeBaseObject, ldap.NeverDerefAliases, 1, 5, false,
		"(objectClass=*)",
		[]string{"dn"},
		nil,
	)
	if _, err := conn.Search(req); err != nil {
		return apperr.Upstream("LDAP search failed (check the base DN): " + err.Error())
	}
	return nil
}

// matchesGroup accepts a configured group given either as a full DN or as a bare CN.
func matchesGroup(memberOf []string, want string) bool {
	want = strings.TrimSpace(want)
	for _, g := range memberOf {
		if strings.EqualFold(g, want) || strings.EqualFold(firstRDNValue(g), want) {
			return true
		}
	}
	return false
}

// firstRDNValue extracts the leading RDN value: "CN=Admins,OU=..,DC=.." → "Admins".
func firstRDNValue(dn string) string {
	first := strings.SplitN(dn, ",", 2)[0]
	if i := strings.IndexByte(first, '='); i >= 0 {
		return strings.TrimSpace(first[i+1:])
	}
	return strings.TrimSpace(first)
}

// bindHint turns a raw AD/LDAP bind error into a human reason. Active Directory returns result code
// 49 with a "data <hex>" sub-status that pinpoints why the service account was rejected.
func bindHint(errMsg, password string) string {
	l := strings.ToLower(errMsg)
	switch {
	case strings.Contains(l, "data 52e"):
		return " — hint: mot de passe du compte de service incorrect"
	case strings.Contains(l, "data 525"):
		return " — hint: compte de service introuvable ; vérifiez le Bind DN (essayez la forme UPN « svc@domaine.tld » ou « DOMAINE\\svc »)"
	case strings.Contains(l, "data 532"):
		return " — hint: mot de passe du compte de service expiré"
	case strings.Contains(l, "data 533"):
		return " — hint: compte de service désactivé"
	case strings.Contains(l, "data 701"):
		return " — hint: compte de service expiré"
	case strings.Contains(l, "data 773"):
		return " — hint: le mot de passe du compte de service doit être changé"
	case strings.Contains(l, "data 775"):
		return " — hint: compte de service verrouillé"
	case strings.Contains(l, "data 530"), strings.Contains(l, "data 531"):
		return " — hint: connexion non autorisée (restriction horaire ou poste)"
	}
	if password == "" {
		return " — hint: aucun mot de passe fourni pour le Bind DN (champ vide et rien d'enregistré)"
	}
	if strings.Contains(l, "result code 49") {
		return " — hint: identifiants du compte de service rejetés (Bind DN ou mot de passe)"
	}
	return ""
}

func filterOrDefault(f string) string {
	if strings.TrimSpace(f) == "" {
		return "(objectClass=*)"
	}
	return f
}

func uniqueNonEmpty(values ...string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, dup := seen[v]; dup {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
