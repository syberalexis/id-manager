package generation

import (
	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
)

const maxRandomTries = 1000

// Generator produces a candidate identifier value that is not in the excluded set. Whether a
// candidate actually clashes in storage is decided by the caller, which adds confirmed duplicates
// to excluded and calls again.
//
//   - name-based: walks every order-preserving letter combination of the pattern, in a fixed order,
//     returning the first not excluded — deterministic
//   - random pattern: re-rolls until a value is not excluded
type Generator struct {
	patternRenderer *PatternRenderer
}

func NewGenerator(patternRenderer *PatternRenderer) *Generator {
	return &Generator{patternRenderer: patternRenderer}
}

// Generate returns a candidate value not present in excluded, or an *apperr.Error.
func (g *Generator) Generate(spec domain.GenerationSpec, excluded map[string]struct{}) (string, error) {
	switch s := spec.(type) {
	case domain.NameBasedSpec:
		return g.nameBased(s, excluded)
	case domain.PatternSpec:
		return g.randomPattern(s, excluded)
	default:
		return "", apperr.BadRequest("unsupported generation spec")
	}
}

func (g *Generator) nameBased(spec domain.NameBasedSpec, excluded map[string]struct{}) (string, error) {
	options, err := NameOptionsFor(spec.Pattern, spec.FirstName, spec.LastName)
	if err != nil {
		return "", apperr.BadRequest(err.Error())
	}
	value, ok := walk(options, excluded)
	if !ok {
		return "", apperr.GenerationExhausted(
			"all letter combinations for this name pattern are taken; use a different pattern")
	}
	return value, nil
}

func (g *Generator) randomPattern(spec domain.PatternSpec, excluded map[string]struct{}) (string, error) {
	for i := 0; i < maxRandomTries; i++ {
		candidate, err := g.patternRenderer.Render(spec.Pattern)
		if err != nil {
			return "", apperr.BadRequest(err.Error())
		}
		if _, taken := excluded[candidate]; !taken {
			return candidate, nil
		}
	}
	return "", apperr.GenerationExhausted(
		"could not produce a free value for this pattern after 1000 tries")
}

// walk is an odometer over the cartesian product of the segments; the rightmost segment advances
// first. Returns the first combination not in excluded.
func walk(options [][]string, excluded map[string]struct{}) (string, bool) {
	idx := make([]int, len(options))
	for {
		var sb []byte
		for s := range options {
			sb = append(sb, options[s][idx[s]]...)
		}
		candidate := string(sb)
		if _, taken := excluded[candidate]; !taken {
			return candidate, true
		}

		p := len(options) - 1
		for p >= 0 {
			idx[p]++
			if idx[p] < len(options[p]) {
				break
			}
			idx[p] = 0
			p--
		}
		if p < 0 {
			return "", false
		}
	}
}
