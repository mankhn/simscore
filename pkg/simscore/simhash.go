package simscore

import "strings"

// SimHash64 is the default grouping hash: a 64-bit SimHash of the normalized,
// tokenized text. It satisfies HashFunc.
func SimHash64(text string) uint64 {
	return simHashBits(tokens(normalize(text)), 64)
}

// SimHash8 is the default bucketing hash: an 8-bit SimHash, returned in a uint64.
// It satisfies HashFunc.
func SimHash8(text string) uint64 {
	return simHashBits(tokens(normalize(text)), 8)
}

// normalize lowercases the text, replaces every non-alphanumeric character with
// a space, and collapses runs of whitespace. Normalization makes the hashing and
// similarity steps robust to punctuation, casing and irregular spacing.
func normalize(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	prevSpace := false
	for _, r := range strings.ToLower(text) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevSpace = false
		} else if !prevSpace {
			b.WriteByte(' ')
			prevSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

// tokens splits a normalized string into word tokens.
func tokens(norm string) []string {
	if norm == "" {
		return nil
	}
	return strings.Fields(norm)
}

// fnv1a is a 64-bit FNV-1a hash of a single token.
func fnv1a(s string) uint64 {
	const offset = 14695981039346656037
	const prime = 1099511628211
	h := uint64(offset)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime
	}
	return h
}

// simHashBits computes a SimHash fingerprint of the given width (in bits).
// For every bit position it keeps a signed counter: a token pushes the counter
// up when its hash has that bit set and down when it does not. The final bit is
// 1 when the counter is positive. Similar token sets produce fingerprints with a
// small Hamming distance, which is the property the pipeline relies on.
func simHashBits(toks []string, width int) uint64 {
	if len(toks) == 0 {
		return 0
	}
	v := make([]int, width)
	for _, t := range toks {
		h := fnv1a(t)
		for i := 0; i < width; i++ {
			if (h>>uint(i))&1 == 1 {
				v[i]++
			} else {
				v[i]--
			}
		}
	}
	var fp uint64
	for i := 0; i < width; i++ {
		if v[i] > 0 {
			fp |= 1 << uint(i)
		}
	}
	return fp
}
