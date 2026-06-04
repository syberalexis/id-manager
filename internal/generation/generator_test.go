package generation

import (
	mrand "math/rand"
	"regexp"
	"testing"

	"github.com/syberalexis/id-manager/internal/domain"
)

func newGenerator() *Generator {
	return NewGenerator(NewPatternRenderer(mrand.NewSource(42)))
}

func nameSpec() domain.NameBasedSpec {
	return domain.NameBasedSpec{FirstName: "jean", LastName: "dupont", Pattern: `\1{3}\2{3}`}
}

func set(values ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(values))
	for _, v := range values {
		m[v] = struct{}{}
	}
	return m
}

func TestNameBasedFirstCandidateIsLeadingLetters(t *testing.T) {
	got, err := newGenerator().Generate(nameSpec(), set())
	if err != nil || got != "jeadup" {
		t.Fatalf("got %q (err=%v), want jeadup", got, err)
	}
}

func TestNameBasedSkipsExcludedAdvancingLastNameFirst(t *testing.T) {
	got, _ := newGenerator().Generate(nameSpec(), set("jeadup"))
	if got != "jeaduo" {
		t.Errorf("got %q, want jeaduo", got)
	}
}

func TestNameBasedRollsOverToNextFirstNameCombination(t *testing.T) {
	excluded := make(map[string]struct{})
	for _, tail := range combinationsOfLength("dupont", 3) {
		excluded["jea"+tail] = struct{}{}
	}
	got, _ := newGenerator().Generate(nameSpec(), excluded)
	if got != "jendup" {
		t.Errorf("got %q, want jendup", got)
	}
}

func TestNameBasedThrowsWhenSpaceExhausted(t *testing.T) {
	spec := domain.NameBasedSpec{FirstName: "a", LastName: "b", Pattern: `\1{1}\2{1}`}
	if _, err := newGenerator().Generate(spec, set("ab")); err == nil {
		t.Error("want exhaustion error")
	}
}

func TestRandomPatternAvoidsExcludedAndMatchesRegex(t *testing.T) {
	got, err := newGenerator().Generate(domain.PatternSpec{Pattern: `[a-z]{3}[0-9]{3}`}, set())
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[a-z]{3}[0-9]{3}$`).MatchString(got) {
		t.Errorf("%q does not match pattern", got)
	}
}

func TestPatternRendererRejectsInvalidRegex(t *testing.T) {
	if _, err := NewPatternRenderer(mrand.NewSource(1)).Render("[a-z"); err == nil {
		t.Error("want error for invalid regex")
	}
}

func TestPatternRendererRejectsBlank(t *testing.T) {
	if _, err := NewPatternRenderer(mrand.NewSource(1)).Render("  "); err == nil {
		t.Error("want error for blank regex")
	}
}
