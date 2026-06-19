package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/mankhn/simscore/pkg/simscore"
)

func main() {
	file := flag.String("file", "texts.txt", "path to the input text file (one item per line)")
	limit := flag.Int("limit", 10, "number of results to show")
	flag.Parse()

	lines, err := loadLines(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if len(lines) == 0 {
		fmt.Fprintln(os.Stderr, "error: no items found in", *file)
		os.Exit(1)
	}

	scores := simscore.Score(lines)

	fmt.Printf("loaded %d texts\n", len(lines))
	fmt.Printf("group hash of first text: %s  (%q)\n", simscore.Group(lines[0]), lines[0])
	showMostSimilar(lines, scores, *limit)

	searchLoop(lines, scores, *limit)
}

// showMostSimilar prints the texts most likely to be near-duplicates — highest
// dedup score first.
func showMostSimilar(lines []string, scores []int, limit int) {
	idx := make([]int, len(lines))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return scores[idx[a]] > scores[idx[b]] })

	fmt.Printf("\nmost similar texts (highest dedup score first):\n")
	for n, i := range idx {
		if n >= limit {
			break
		}
		fmt.Printf("  [score=%3d] %s\n", scores[i], lines[i])
	}
}

// searchLoop asks for a threshold and a query, then shows texts that contain all
// query words and whose dedup score is <= threshold, in input order.
func searchLoop(lines []string, scores []int, limit int) {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	fmt.Println("\n(search finds texts with your words; threshold keeps those with dedup score <= threshold)")
	fmt.Println("(enter a threshold and a search text; Ctrl-D or empty threshold to quit)")
	for {
		threshold, ok := askThreshold(in)
		if !ok {
			break
		}
		fmt.Print("search text> ")
		if !in.Scan() {
			break
		}
		query := strings.TrimSpace(in.Text())
		if query == "" {
			continue
		}
		qWords := wordsOf(query)

		type hit struct {
			score int
			line  string
		}
		var hits []hit
		for i, line := range lines {
			if containsAll(line, qWords) && scores[i] <= threshold {
				hits = append(hits, hit{scores[i], line})
			}
		}
		if len(hits) > limit {
			hits = hits[:limit]
		}
		if len(hits) == 0 {
			fmt.Printf("no texts contain %q with score <= %d — raise the threshold or check the words\n\n", query, threshold)
			continue
		}
		fmt.Printf("%d texts containing %q with score <= %d:\n", len(hits), query, threshold)
		for i, h := range hits {
			fmt.Printf("  %2d. [score=%3d] %s\n", i+1, h.score, h.line)
		}
		fmt.Println()
	}
}

// askThreshold reads an integer from the prompt. It returns ok=false on EOF or
// an empty line so the caller can quit.
func askThreshold(in *bufio.Scanner) (int, bool) {
	for {
		fmt.Print("threshold> ")
		if !in.Scan() {
			return 0, false
		}
		line := strings.TrimSpace(in.Text())
		if line == "" {
			return 0, false
		}
		v, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("please enter a whole number, e.g. 60")
			continue
		}
		return v, true
	}
}

// containsAll reports whether line contains every word in want (whole words,
// case-insensitive).
func containsAll(line string, want map[string]struct{}) bool {
	have := wordsOf(line)
	for w := range want {
		if _, ok := have[w]; !ok {
			return false
		}
	}
	return true
}

// wordsOf returns the set of lowercase alphanumeric words in text.
func wordsOf(text string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		set[w] = struct{}{}
	}
	return set
}

func loadLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines, sc.Err()
}
