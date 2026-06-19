// Package simscore scores texts for similarity by double hashing.
//
// It does three things: group texts whose first hash (SimHash64) is within K1
// bits, bucket each group by a second hash (SimHash8) within K2 bits, then in
// each bucket pick the longest text as the top and score the rest against it
// with Levenshtein similarity.
//
// Grouping uses Hamming distance, not hash equality: SimHash is locality
// sensitive, so similar texts get close fingerprints, not identical ones.
package simscore

import (
	"fmt"
	"math"
	"math/bits"
)

// Grouping and bucketing radii: the max differing bits of each hash for two
// texts to share a group / bucket.
const (
	K1 = 16
	K2 = 1
)

// Group returns the grouping hash (SimHash64) of text as a 16-digit hex string.
func Group(text string) string {
	return fmt.Sprintf("%016x", SimHash64(text))
}

// Score groups texts by SimHash64 (within K1 bits), buckets each group by
// SimHash8 (within K2 bits), then scores every text against its bucket's top
// (longest) element. It returns one score per input text, aligned by index: 0
// for a bucket top, otherwise a 0..100 similarity to the top (higher = more
// duplicate-like).
func Score(texts []string) []int {
	items := make([]*item, len(texts))
	for i, t := range texts {
		items[i] = &item{idx: i, text: t, h1: SimHash64(t), h2: SimHash8(t)}
	}

	scores := make([]int, len(texts))
	for _, group := range cluster(items, K1, func(it *item) uint64 { return it.h1 }) {
		for _, bucket := range cluster(group, K2, func(it *item) uint64 { return it.h2 }) {
			top := bucket[0]
			for _, it := range bucket[1:] {
				if len(normalize(it.text)) > len(normalize(top.text)) {
					top = it
				}
			}
			for _, it := range bucket {
				if it != top {
					scores[it.idx] = int(math.Round(Levenshtein(top.text, it.text)))
				}
			}
		}
	}
	return scores
}

type item struct {
	idx  int
	text string
	h1   uint64
	h2   uint64
}

// cluster greedily groups items whose key is within k bits of a group's
// representative (the first item that opened the group).
func cluster(items []*item, k int, key func(*item) uint64) [][]*item {
	type group struct {
		rep   uint64
		items []*item
	}
	var groups []*group
	for _, it := range items {
		placed := false
		for _, g := range groups {
			if bits.OnesCount64(key(it)^g.rep) <= k {
				g.items = append(g.items, it)
				placed = true
				break
			}
		}
		if !placed {
			groups = append(groups, &group{rep: key(it), items: []*item{it}})
		}
	}
	out := make([][]*item, len(groups))
	for i, g := range groups {
		out[i] = g.items
	}
	return out
}
