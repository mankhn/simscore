package simscore

import (
	"math/bits"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Hello, World!", "hello world"},
		{"  multiple   spaces ", "multiple spaces"},
		{"MixedCASE123", "mixedcase123"},
		{"punct!!!uation", "punct uation"},
		{"", ""},
	}
	for _, c := range cases {
		if got := normalize(c.in); got != c.want {
			t.Errorf("normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestTokens(t *testing.T) {
	if got := tokens(""); got != nil {
		t.Errorf(`tokens("") = %v, want nil`, got)
	}
	if got := tokens("a b c"); len(got) != 3 {
		t.Errorf(`tokens("a b c") len = %d, want 3`, len(got))
	}
}

func TestSimHash64Deterministic(t *testing.T) {
	if a, b := SimHash64("the quick brown fox"), SimHash64("the quick brown fox"); a != b {
		t.Errorf("SimHash64 not deterministic: %x != %x", a, b)
	}
	if h := SimHash64(""); h != 0 {
		t.Errorf(`SimHash64("") = %x, want 0`, h)
	}
}

func TestSimHash8Range(t *testing.T) {
	if h := SimHash8("anything goes here at all"); h > 0xff {
		t.Errorf("SimHash8 = %x, want <= 0xff", h)
	}
}

// TestSimHash64Locality checks the core property the pipeline relies on: a
// near-duplicate has a small Hamming distance, a distinct text a large one.
func TestSimHash64Locality(t *testing.T) {
	base := SimHash64("John Smith joined the marketing team at the London office")
	near := SimHash64("John Smith joined the marketing team at the London offices")
	far := SimHash64("a completely unrelated sentence about cooking pasta tonight")

	dNear := bits.OnesCount64(base ^ near)
	dFar := bits.OnesCount64(base ^ far)
	if dNear >= dFar {
		t.Errorf("near (%d bits) should be closer than far (%d bits)", dNear, dFar)
	}
	if dNear > K1 {
		t.Errorf("near-duplicate distance %d exceeds K1=%d, would not group", dNear, K1)
	}
}

func TestLevenshtein(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"abc", "abc", 100},
		{"", "", 100},
		{"abc", "", 0},
		{"Hello, World!", "hello world", 100}, // normalized before comparing
	}
	for _, c := range cases {
		if got := Levenshtein(c.a, c.b); got != c.want {
			t.Errorf("Levenshtein(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
	if got := Levenshtein("kitten", "sitting"); got <= 0 || got >= 100 {
		t.Errorf("Levenshtein(kitten, sitting) = %v, want in (0,100)", got)
	}
}

func TestGroup(t *testing.T) {
	g := Group("John Smith")
	if len(g) != 16 {
		t.Errorf("Group length = %d, want 16", len(g))
	}
	for _, r := range g {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			t.Errorf("Group %q contains non-hex rune %q", g, r)
		}
	}
	if Group("John Smith") != Group("John Smith") {
		t.Error("Group is not deterministic")
	}
}

func TestScoreEmptyAndSingle(t *testing.T) {
	if got := Score(nil); len(got) != 0 {
		t.Errorf("Score(nil) = %v, want empty", got)
	}
	if got := Score([]string{"hello world"}); len(got) != 1 || got[0] != 0 {
		t.Errorf("Score single = %v, want [0]", got)
	}
}

// TestScoreDuplicates: identical (after normalization) texts land in one bucket;
// the first is the top (0) and the rest score 100 against it.
func TestScoreDuplicates(t *testing.T) {
	got := Score([]string{"hello world", "hello world", "Hello, World!"})
	want := []int{0, 100, 100}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("score[%d] = %d, want %d (full %v)", i, got[i], want[i], got)
		}
	}
}

// TestScoreGroupsNearDuplicates: near-duplicates must group and score high, not
// all collapse to 0 (the bug we fixed when grouping moved to hash equality).
func TestScoreGroupsNearDuplicates(t *testing.T) {
	texts := []string{
		"John Smith joined the marketing team at the London office",
		"John Smith joined the marketing team at the London offices",
		"John Smith joined the marketing team at our London office",
	}
	got := Score(texts)
	if len(got) != len(texts) {
		t.Fatalf("len = %d, want %d", len(got), len(texts))
	}

	zeros, max := 0, 0
	for _, s := range got {
		if s == 0 {
			zeros++
		}
		if s > max {
			max = s
		}
	}
	if zeros == len(texts) {
		t.Errorf("all scored 0 — near-duplicates were not grouped: %v", got)
	}
	if max < 80 {
		t.Errorf("max near-duplicate score = %d, want >= 80: %v", max, got)
	}
}

// TestScoreInRange: every score is a valid 0..100 value, index-aligned.
func TestScoreInRange(t *testing.T) {
	texts := []string{"alpha one", "alpha two", "beta three", "gamma four five"}
	got := Score(texts)
	if len(got) != len(texts) {
		t.Fatalf("len = %d, want %d", len(got), len(texts))
	}
	for i, s := range got {
		if s < 0 || s > 100 {
			t.Errorf("score[%d] = %d, out of [0,100]", i, s)
		}
	}
}
