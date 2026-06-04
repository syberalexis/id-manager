package generation

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"

	regen "github.com/zach-klippenstein/goregen"
)

// maxRepetitions caps open-ended quantifiers (+, *, {n,}) to keep output bounded.
const maxRepetitions = 16

// PatternRenderer generates a random string matching a regular expression, e.g. `[a-z]{3}[0-9]{3}`
// yields something like `kqf729`.
type PatternRenderer struct {
	mu  sync.Mutex
	src rand.Source
}

func NewPatternRenderer(src rand.Source) *PatternRenderer {
	return &PatternRenderer{src: src}
}

// Render returns a random value matching regex, or an error if the regex is blank or invalid.
func (r *PatternRenderer) Render(regex string) (string, error) {
	if strings.TrimSpace(regex) == "" {
		return "", fmt.Errorf("pattern (regex) must not be blank")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	gen, err := regen.NewGenerator(regex, &regen.GeneratorArgs{
		RngSource:               r.src,
		MaxUnboundedRepeatCount: maxRepetitions,
	})
	if err != nil {
		return "", fmt.Errorf("invalid pattern regex: %w", err)
	}
	return gen.Generate(), nil
}
