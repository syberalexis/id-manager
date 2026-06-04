package generation

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"stripsAccentsAndLowercases1", "Élodie", "elodie"},
		{"stripsAccentsAndLowercases2", "Rivière", "riviere"},
		{"joinsHyphenatedParts", "Jean-Pierre", "jeanpierre"},
		{"dropsParticles1", "du jardin", "jardin"},
		{"dropsParticles2", "von Neumann", "neumann"},
		{"dropsElidedParticleAfterApostrophe", "d'Artagnan", "artagnan"},
		{"keepsComposedPartsConcatenated", "Garcia Marquez", "garciamarquez"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Normalize(c.in); got != c.want {
				t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
