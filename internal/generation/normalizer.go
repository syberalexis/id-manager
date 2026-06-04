package generation

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// particles ignored in composed names (FR + close European neighbours), accent-free, lowercase.
var particles = map[string]struct{}{
	"de": {}, "du": {}, "des": {}, "da": {}, "di": {}, "del": {}, "della": {},
	"la": {}, "le": {}, "les": {}, "l": {}, "d": {}, "von": {}, "van": {},
	"der": {}, "den": {}, "ter": {},
}

// Normalize turns a raw name component into the letters usable for an identifier:
//   - accents removed (é → e)
//   - hyphens removed and parts joined (jean-pierre → jeanpierre)
//   - composed names split on spaces/apostrophes; particles dropped (du Jardin → jardin)
//   - anything left that is not [a-z0-9] is stripped
func Normalize(raw string) string {
	if raw == "" {
		return ""
	}
	// NFD then drop combining marks to strip accents.
	var noAccents strings.Builder
	for _, r := range norm.NFD.String(raw) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		noAccents.WriteRune(r)
	}

	prepared := strings.ToLower(noAccents.String())
	prepared = strings.ReplaceAll(prepared, "-", "")  // hyphenated parts are joined
	prepared = strings.ReplaceAll(prepared, "'", " ") // apostrophe separates an elided particle
	prepared = strings.ReplaceAll(prepared, "’", " ")

	var sb strings.Builder
	for _, token := range strings.Fields(prepared) {
		if _, isParticle := particles[token]; isParticle {
			continue
		}
		sb.WriteString(token)
	}

	var out strings.Builder
	for _, r := range sb.String() {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out.WriteRune(r)
		}
	}
	return out.String()
}
