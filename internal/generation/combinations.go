package generation

// combinationsOfLength returns all length-k subsequences of source, in lexicographic order of
// their letter positions (rightmost letter advances first): ofLength("dupont", 3) starts with
// dup, duo, dun, dut, dpo, ...
//
// If k >= len(source) the only result is source itself; if k <= 0 the only result is "".
func combinationsOfLength(source string, k int) []string {
	runes := []rune(source)
	n := len(runes)
	if k <= 0 {
		return []string{""}
	}
	if k >= n {
		return []string{source}
	}

	out := make([]string, 0)
	idx := make([]int, k)
	for i := range idx {
		idx[i] = i
	}
	for {
		buf := make([]rune, k)
		for j := 0; j < k; j++ {
			buf[j] = runes[idx[j]]
		}
		out = append(out, string(buf))

		p := k - 1
		for p >= 0 && idx[p] == n-k+p {
			p--
		}
		if p < 0 {
			return out
		}
		idx[p]++
		for q := p + 1; q < k; q++ {
			idx[q] = idx[q-1] + 1
		}
	}
}
