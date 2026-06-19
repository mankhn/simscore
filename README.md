# simscore

*Score text similarity instead of deleting duplicates.*

`simscore` is a small Go library that gives every text a **similarity score** in
`0..100` against the most representative text it looks like, so the caller can
decide what to keep with a threshold — rather than hard-deleting duplicates.

It works in two steps — one per public function:

1. **Group** texts whose `SimHash64` fingerprints are within `K1` bits.
2. **Score** each group: bucket it by a second hash (`SimHash8`, within `K2`
   bits), then score every text against its bucket's *top* (longest) element with
   Levenshtein similarity — the top scores `0`, the rest `0..100` (higher = more
   duplicate-like).

Grouping uses **Hamming distance**, not hash equality — SimHash is locality
sensitive, so similar texts get *close* fingerprints, not identical ones.

For a plain-language walk-through of each step, see
[`algorithm.md`](./algorithm.md).

## Install

```bash
go get github.com/mankhn/simscore/pkg/simscore
```

Requires Go 1.26+. No third-party dependencies.

## Library usage

The package surface is two functions:

```go
func Group(text string) string   // the grouping hash (SimHash64) as 16-hex
func Score(texts []string) []int  // one score per input index
```

```go
package main

import (
	"fmt"

	"github.com/mankhn/simscore/pkg/simscore"
)

func main() {
	texts := []string{
		"John Smith joined the marketing team at the London office",
		"John Smith joined the marketing team at the London offices",
		"Dr Smith presented the quarterly results to the whole board",
	}

	scores := simscore.Score(texts) // => [98 0 0]
	// index 1 is the bucket top (longest) -> 0
	// index 0 is 98% similar to it        -> a near-duplicate
	// index 2 is unrelated, its own top   -> 0

	for i, s := range scores {
		fmt.Printf("%3d  %s\n", s, texts[i])
	}

	fmt.Println(simscore.Group(texts[0])) // => 00d899532049df5c
}
```

`Score` is **index-aligned** with the input. A score of `0` marks the top
(canonical) element of a bucket; everything else is its similarity to that top.
So you can use it both ways:

```go
scores := simscore.Score(texts)
for i, s := range scores {
	switch {
	case s == 0:
		keep(texts[i])          // representative / distinct enough
	case s >= 90:
		drop(texts[i])          // near-duplicate of its group's top
	default:
		review(texts[i])        // somewhere in between — your threshold decides
	}
}
```

`Group` returns the grouping fingerprint if you want to inspect or pre-bucket
texts yourself (texts with a *close* — not necessarily equal — `Group` value
belong together).

### Building blocks

The defaults are exported, so you can call them directly or compose your own
pipeline: `SimHash64`, `SimHash8`, `Levenshtein`, and the `K1` / `K2` constants.

### Why group at all?

Grouping is what makes the scores *meaningful*. The idea is to bucket look-alike
texts together and pick one of them as the **representative** (the "top"), so the
others have something to compare against. Without grouping there is no per-cluster
representative — you'd have a single global top at `0` and every other text scored
against that one item, getting less and less similar even when they have nothing
to do with it. By bucketing similar content first, each text is scored against the
top of *its own* bucket.

It also keeps the work simple: because a bucket already holds near-identical
content, you don't compare every text with every other — comparing each one
against its bucket's top is enough.

### Why a second hash?

Before picking a top, the group is fingerprinted again with a second, smaller
hash (`SimHash8`) and split accordingly. The first hash groups loosely, so two
unrelated texts can occasionally land close by *accident*; this lighter second
pass catches those — texts that only coincidentally shared the first fingerprint
fall into different buckets and never get scored against the same top. It's a
confirmation step that keeps accidental matches out of a bucket.

## Try it locally

A tiny interactive CLI lives in `internal/example`. It loads a text file (one
item per line), scores it, then lets you search: enter a threshold, then a word;
it shows the texts containing that word whose score is `<= threshold`.

```bash
cd internal/example
go run .
```

Lowering the threshold drops the near-duplicates (high scores) and keeps the
distinct ones (the bucket tops, score `0`):

```
search text> smith
10 texts containing "smith" with score <= 100:
   1. [score= 88] John Smith joined the marketing team at the London office
   2. [score= 88] John Smith joined the marketing team at the London offices
   3. [score=  0] John Smith joined the marketing team at our London office
   4. [score= 97] John Smith joined the marketing team at the London branch
   5. [score=  0] John Smith joined the marketing team at the London branch 1
   6. [score= 98] John Smith joined the marketing team at the London branch 2
   7. [score= 98] John Smith joined the marketing team at the London branch 3
   8. [score= 93] Jon Smith joined the marketing team at the London office
   9. [score= 76] John Smith joined the sales team at the London office
  10. [score=  0] Dr Smith presented the quarterly results to the whole board

threshold> 80
search text> smith
6 texts containing "smith" with score <= 80:
   1. [score=  0] John Smith joined the marketing team at our London office
   2. [score=  0] John Smith joined the marketing team at the London branch 1
   3. [score= 76] John Smith joined the sales team at the London office
   4. [score=  0] Dr Smith presented the quarterly results to the whole board
   5. [score=  0] Mr Smith signed the contract
   6. [score=  0] Smith
```

At `<= 80` the near-duplicates scoring 88–98 fall away; the more distinct
`sales` variant (76) and the unrelated `Smith` lines (their own tops, `0`) stay.

## Tests

```bash
go test ./...
```

## Layout

```
pkg/simscore/      the library (Group, Score, SimHash64/8, Levenshtein)
internal/example/  local CLI + sample texts.txt
```
