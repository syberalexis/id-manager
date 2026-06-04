package ad

import (
	"strings"
	"testing"
)

func TestMatchesGroupByDNAndCN(t *testing.T) {
	memberOf := []string{
		"CN=IDM-Admins,OU=Groups,DC=exemple,DC=com",
		"CN=All Staff,OU=Groups,DC=exemple,DC=com",
	}
	cases := []struct {
		want string
		ok   bool
	}{
		{"CN=IDM-Admins,OU=Groups,DC=exemple,DC=com", true}, // full DN
		{"cn=idm-admins,ou=groups,dc=exemple,dc=com", true}, // case-insensitive
		{"IDM-Admins", true},   // bare CN
		{"idm-admins", true},   // bare CN, case-insensitive
		{"IDM-Readers", false}, // not a member
		{"Admins", false},      // partial CN must not match
	}
	for _, c := range cases {
		if got := matchesGroup(memberOf, c.want); got != c.ok {
			t.Errorf("matchesGroup(%q) = %v, want %v", c.want, got, c.ok)
		}
	}
}

func TestBindHint(t *testing.T) {
	cases := []struct{ err, pw, want string }{
		{"LDAP Result Code 49: 80090308: ... data 52e, v2580", "x", "mot de passe"},
		{"... data 525, v2580", "x", "introuvable"},
		{"... data 533 ...", "x", "désactivé"},
		{"LDAP Result Code 49 ...", "", "aucun mot de passe"},
		{"LDAP Result Code 49 \"Invalid Credentials\"", "x", "rejetés"},
		{"some other error", "x", ""},
	}
	for _, c := range cases {
		got := bindHint(c.err, c.pw)
		if c.want == "" {
			if got != "" {
				t.Errorf("bindHint(%q) = %q, want empty", c.err, got)
			}
			continue
		}
		if !strings.Contains(got, c.want) {
			t.Errorf("bindHint(%q) = %q, want substring %q", c.err, got, c.want)
		}
	}
}

func TestFirstRDNValue(t *testing.T) {
	if got := firstRDNValue("CN=Admins,OU=Groups,DC=x"); got != "Admins" {
		t.Errorf("got %q, want Admins", got)
	}
	if got := firstRDNValue("Admins"); got != "Admins" {
		t.Errorf("got %q, want Admins", got)
	}
}
