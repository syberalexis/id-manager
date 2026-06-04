package generation

import (
	"fmt"
	"strconv"
	"strings"
)

// NameOptionsFor parses a name pattern into the candidate space it describes. Syntax (regex spirit):
//
//	\1        — the whole first name        \2        — the whole last name
//	\1{n}     — n letters from the first name (any in-order combination)
//	\\        — a literal backslash; any other character is a literal
//
// Returns one list of options per segment. A \g{n} segment lists every order-preserving letter
// combination (first one = the leading letters); a literal segment is a singleton. The caller walks
// the cartesian product to enumerate identifiers.
func NameOptionsFor(pattern, firstName, lastName string) ([][]string, error) {
	if strings.TrimSpace(pattern) == "" {
		return nil, fmt.Errorf("name pattern must not be blank")
	}
	first := Normalize(firstName)
	last := Normalize(lastName)

	runes := []rune(pattern)
	var segments [][]string
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			segments = append(segments, []string{literal.String()})
			literal.Reset()
		}
	}

	i := 0
	for i < len(runes) {
		c := runes[i]
		if c != '\\' {
			literal.WriteRune(c)
			i++
			continue
		}

		flush()
		if i+1 >= len(runes) {
			return nil, fmt.Errorf("dangling '\\' at end of pattern")
		}
		g := runes[i+1]
		i += 2
		if g == '\\' {
			literal.WriteRune('\\')
			continue
		}

		var component, label string
		switch g {
		case '1':
			component, label = first, "firstName"
		case '2':
			component, label = last, "lastName"
		default:
			return nil, fmt.Errorf("unsupported group \\%c (only \\1 and \\2)", g)
		}

		count := len([]rune(component)) // no {n} → whole component
		if i < len(runes) && runes[i] == '{' {
			closeIdx := indexRune(runes, '}', i)
			if closeIdx < 0 {
				return nil, fmt.Errorf("unterminated '{' in pattern")
			}
			n, err := parseCount(string(runes[i+1:closeIdx]), len([]rune(component)))
			if err != nil {
				return nil, err
			}
			count = n
			i = closeIdx + 1
		}

		if component == "" {
			return nil, fmt.Errorf("%s has no usable letters after normalization", label)
		}
		segments = append(segments, combinationsOfLength(component, count))
	}
	flush()

	if len(segments) == 0 {
		return nil, fmt.Errorf("empty pattern")
	}
	return segments, nil
}

func parseCount(raw string, componentLength int) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("invalid count {%s}", raw)
	}
	if n < 1 {
		return 0, fmt.Errorf("count must be >= 1")
	}
	if n > componentLength {
		return componentLength, nil
	}
	return n, nil
}

func indexRune(runes []rune, target rune, from int) int {
	for i := from; i < len(runes); i++ {
		if runes[i] == target {
			return i
		}
	}
	return -1
}
