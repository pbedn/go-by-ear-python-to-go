{
  "title": "What Are Maps, Strings, Bytes, and Runes Really?",
  "weight": 8,
  "module": 2,
  "slug": "08-maps-strings-bytes-and-runes",
  "duration": "13:04",
  "duration_label": "13 minutes, 4 seconds"
}

Track A · Module 2: Values and Data · Editorial version 1.0

**Learning promise:** Predict the behavior of map lookups and iteration, and choose the correct representation and unit for text and binary data.

**Prerequisites:** Episodes 03–07 (types, error results, value copying, pointers, slices). Episode 09 deepens nil; Episode 28 revisits bytes and text.

**Curriculum outcome:** Explain map lookup behavior and iteration order, immutable strings as bytes, UTF-8, and runes as code points.

## Objectives

- Distinguish an absent key from a present zero-valued entry using comma-ok.
- Explain map sharing and why explicit ordering is necessary.
- Predict byte length, indexing, slicing and rune iteration of UTF-8 text.
- Choose string, byte slice or rune slice; distinguish code points from grapheme clusters.

## Teaching notes

### Maps

**Language guarantees:** `map[K]V` has a fixed key and value type. Keys must be comparable; interface keys can panic if their dynamic values are not comparable. Slices cannot be direct map keys. A missing lookup yields the zero value of V, without inserting anything. `v, ok := m[k]` additionally reports presence. `len(m)` counts entries. Assigning a map shares its underlying mapping; reassigning the variable does not change the other variable. Nil maps support lookup, length, iteration and deletion, but writing panics. `make(map[string]int)` or a literal initializes a writable map. Iteration order is unspecified, even across consecutive traversals. Never infer an ordering guarantee from a particular run or formatted output.

**Common patterns:** Count with `counts[key]++`; use comma-ok for optional configuration. For deterministic reports, gather keys and sort. Keep a separate sequence if insertion order is needed. A new map with copied entries is a shallow copy. Avoid concurrent unsynchronized map mutation; coordination is covered later.

**Python comparison:** Python dict indexing raises KeyError when absent; `get`, membership, Counter and defaultdict offer different missing-key policies. Dict insertion order is guaranteed since Python 3.7. Python keys are hashable, which is not identical to Go comparability. Python type annotations can describe homogeneous dictionaries, but do not by themselves enforce types at runtime.

**Design judgment:** Treat ordering and lookup as distinct requirements. This simplifies reasoning about an unordered mapping, but costs additional work when order is important. No performance guarantee follows from this design alone.

### Strings and Unicode

**Language guarantees:** Go string values contain immutable bytes. `len(s)` and `s[i]` operate in byte units; slicing can split UTF-8 encodings. Source is UTF-8, but strings can contain arbitrary bytes, including those introduced by byte escapes or conversions. `byte` aliases `uint8`; `rune` aliases `int32`. A rune can hold integers that are not valid Unicode scalar values. Ranging over a string decodes UTF-8 and produces byte offsets and rune values. Invalid encoding produces U+FFFD and advances one byte. String equality is byte-wise, not Unicode-normalized.

**Library contracts:** `utf8.ValidString` checks encoding; `utf8.RuneCountInString` counts decoded runes, treating each invalid byte as a replacement rune. On valid text this is a code-point count. Use validation before counting if invalid input must be rejected. A genuine U+FFFD is also a valid code point, so replacement alone does not establish malformed input.

**Common patterns:** Use string for immutable text or other immutable byte sequences, `[]byte` for mutable byte buffers, and `[]rune` for indexed or editable code points. Convert explicitly. Mutation of a converted byte slice cannot change the original string. Neither rune iteration nor rune conversion performs normalization or grapheme segmentation. For canonical equivalence consider `golang.org/x/text/unicode/norm`; for user-perceived characters use a suitable Unicode grapheme segmentation implementation. Do not equate grapheme count with terminal display width.

**Python comparison:** `str` is an immutable sequence of Unicode code points; indexing returns a one-code-point string. `bytes` is immutable binary data and indexes to integers, while `bytearray` is mutable. Python does not normalize strings automatically. Python's text/binary split is convenient for code-point operations; Go's byte-oriented string is convenient for byte offsets and protocol processing.

**Implementation details:** Conversions can allocate or copy, but optimization and actual allocation behavior depend on compiler and usage. Do not assume a particular map layout, iteration randomization strategy, or constant-time performance guarantee. Rune counting scans encoded text; it need not materialize a rune slice.

## Runnable companion example

Save the following as `examples.go` and execute `go run examples.go`. It demonstrates the two listening exercises, map sharing, deterministic reporting, UTF-8 offsets and malformed input.

```go
package main

import (
	"fmt"
	"sort"
	"unicode/utf8"
)

func main() {
	m := map[string]int{"search": 0}
	a, ok := m["search"]
	b, missing := m["billing"]
	fmt.Println(a, ok, b, missing, len(m))
	alias := m
	alias["billing"]++
	fmt.Println(m["billing"])
	var n map[string]int
	fmt.Println(n["x"], len(n))
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println(keys)
	s := "José"
	fmt.Println(len(s), utf8.RuneCountInString(s), utf8.ValidString(s[:4]))
	for i, r := range s {
		fmt.Printf("%d:%U ", i, r)
	}
	fmt.Println()
	t := "Jose\u0301"
	fmt.Println(s == t, len(t), utf8.RuneCountInString(t))
	raw := string([]byte{0xff, 0xfe})
	fmt.Println(utf8.ValidString(raw), utf8.RuneCountInString(raw))
	for i, r := range raw {
		fmt.Printf("%d:%U ", i, r)
	}
	fmt.Println()
	buf := []byte(s)
	buf[0] = 'R'
	fmt.Println(s, string(buf))
	counts := make(map[rune]int)
	for _, r := range "éaé" {
		counts[r]++
	}
	fmt.Println(counts['é'], counts['a'])
}
```

Observed output:

```text
0 true 0 false 1
1
0 0
[billing search]
5 4 false
0:U+004A 1:U+006F 2:U+0073 3:U+00E9
false 6 5
false 2
0:U+FFFD 1:U+FFFD
José Rosé
2 1
```

The first line confirms that presence differs even when both values are zero, and that lookup does not insert. The two spellings of José have different byte sequences (5 versus 6 bytes) and code-point counts (4 versus 5). Neither the sorted keys nor the rune offsets rely on map iteration order.

## Optional practice (5–10 minutes)

Write a function to count code points in a string. Reject malformed UTF-8, then return a map of rune counts. Test the input `éaé` (two occurrences of é, one of a), empty input (empty map), and `"\xff"` (error). Do not normalize the input: the goal is counting code points, not canonical equivalents.

Suggested solution (add to a file with the same package and imports as the companion example):

```go
func countRunes(s string) (map[rune]int, error) {
    if !utf8.ValidString(s) {
        return nil, fmt.Errorf("invalid UTF-8")
    }
    counts := make(map[rune]int)
    for _, r := range s {
        counts[r]++
    }
    return counts, nil
}
```

## Sources and verification

Official references consulted on 2026-12-01:

- [Go specification: map types](https://go.dev/ref/spec#Map_types), [index expressions](https://go.dev/ref/spec#Index_expressions), [range clauses](https://go.dev/ref/spec#For_range), [string types](https://go.dev/ref/spec#String_types), [conversions](https://go.dev/ref/spec#Conversions): language semantics.
- [Go blog: Strings, bytes, runes and characters in Go](https://go.dev/blog/strings): text mental model and Unicode distinctions.
- [unicode/utf8](https://pkg.go.dev/unicode/utf8): decoding, counting and validation contracts.
- [Python built-in types](https://docs.python.org/3/library/stdtypes.html): dict ordering, text and binary sequences.
- Further reading (not independently checked during this review): [Unicode grapheme segmentation](https://unicode.org/reports/tr29/), [Unicode normalization](https://unicode.org/reports/tr15/).

**Execution:** `gofmt -w /tmp/ep08.go` followed by `go run /tmp/ep08.go` completed successfully using Go 1.23.2 linux/amd64. This is the installed toolchain, not a current supported release; the stable language rules were cross-checked against the current online specification. The optional exercise solution has not been executed separately. No benchmark or concurrency test was performed. Nil-map write panic is documented rather than triggered in the example.

## Editorial and audio review

- Two self-contained listening exercises, with answers: retry configuration presence and Unicode code-point counting.
- Reinforces value sharing, slices, explicit outcomes and zero values; connects to Episode 09.
- Narration is plain speech without code, URLs, headers or stage directions. Includes practical costs and Python strengths.
- Pronunciation: rune rhymes with moon; UTF-8 is “you tee eff eight”; nil rhymes with will; Unicode is “you-ni-code”; José is “ho-ZAY”; comma-ok is spoken as ordinary words. Confirm pronunciation in TTS sample before release.
- Status: technically reviewed, written audio review only. TTS rendering and actual screen-free listening review have not been performed. Approval remains pending.
- Packaging decision: technical lesson, runnable code and review are combined in this file to satisfy the request for exactly two Markdown files.
