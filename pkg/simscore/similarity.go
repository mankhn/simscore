package simscore

// Levenshtein is the default similarity metric: it returns how similar a and b
// are on a 0..100 scale (100 = identical) from their normalized edit distance.
// It satisfies SimilarityFunc.
func Levenshtein(a, b string) float64 {
	return similarityScore(normalize(a), normalize(b))
}

// similarityScore returns how similar two strings are on a 0..100 scale, where
// 100 means identical and 0 means completely different. It is derived from the
// Levenshtein edit distance normalized by the longer string's length.
func similarityScore(a, b string) float64 {
	if a == b {
		return 100
	}
	ra, rb := []rune(a), []rune(b)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	if maxLen == 0 {
		return 100
	}
	dist := levenshtein(ra, rb)
	return (1 - float64(dist)/float64(maxLen)) * 100
}

// levenshtein returns the edit distance between two rune slices using the
// standard two-row dynamic-programming algorithm.
func levenshtein(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			curr[j] = min3(del, ins, sub)
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

func min3(a, b, c int) int {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}
