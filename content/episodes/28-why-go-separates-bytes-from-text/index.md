{
  "title": "Why Does Go Separate Bytes from Text?",
  "weight": 28,
  "module": 7,
  "slug": "28-why-go-separates-bytes-from-text",
  "duration": "13:04",
  "duration_label": "13 minutes, 4 seconds"
}

**Track B / Module 7:** Standard Library as Design Education.  
**Suggested prerequisites:** 07 (slices), 21 (slice representation), 25 (allocation pressure), 26–27 (streaming I/O). These prerequisites are editorial suggestions; the curriculum gives a sequential order.  
**Curriculum outcome:** Understand strings, byte slices, UTF-8, Unicode code points, and efficient conversion.

## Learning objectives

- Distinguish Go's immutable `string` from mutable `[]byte`, and compare both with Python 3's `str`, `bytes`, and `bytearray`.
- Predict byte length, indexing, rune iteration, and byte offsets for UTF-8 text.
- Recognize malformed UTF-8, normalization issues, and the difference between runes and grapheme clusters.
- Choose representations and conversions based on ownership, correctness, and measured cost.

## Mental model and guarantees

| Operation | Go | Python 3 |
|---|---|---|
| Text-like value | `string`: immutable arbitrary bytes | `str`: immutable Unicode code-point sequence |
| Binary value | `[]byte`: mutable slice; `string` can also store binary | `bytes`: immutable; `bytearray`: mutable |
| Length of string | Bytes | Code points |
| String indexing | A byte (`uint8`) | A one-code-point `str` |
| String iteration | `range` decodes UTF-8, returns byte offset and rune | Iterates one-code-point strings |
| Encode/decode | `string(b)` preserves bytes; no validation | `encode` / `decode` perform encoding transformations |

**Language guarantees:** `byte` aliases `uint8`; `rune` aliases `int32`. A rune can contain values outside the Unicode scalar range. A string is immutable and comparable; its zero value is empty. Byte slices can be nil and can share storage. Ordinary conversions between strings and byte slices preserve byte contents and observable independence from subsequent mutation. Converting an integer to a string encodes its code point, not its decimal representation; use `strconv.Itoa` for decimal integers.

UTF-8 encodes Unicode scalar values (excluding surrogate code points) in one to four bytes. Go source is UTF-8, but byte escapes can produce invalid UTF-8 even in a literal. UTF-8 is a convention for Go text, not an invariant of the string type. Python `str` can also represent surrogate code points; strict UTF-8 encoding of such strings fails.

### Worked example

```go
s := "Aé世"
fmt.Println(len(s))                    // 6 bytes
fmt.Println(utf8.RuneCountInString(s)) // 3 decoded runes
for i, r := range s {
    fmt.Printf("%d: %U\n", i, r)
}
fmt.Println(utf8.ValidString(s[:2])) // false: partial é
```

Offsets are 0, 1, 3. Indexing is byte-oriented and slicing does not enforce rune boundaries. For valid UTF-8, rune count equals code-point count. For malformed input, each erroneous decoding step contributes one replacement rune and consumes one byte. `utf8.DecodeRuneInString` returns `(utf8.RuneError, 1)` for malformed nonempty input, `(utf8.RuneError, 0)` for empty input, and `(utf8.RuneError, 3)` for a genuinely encoded U+FFFD. Validation and replacement are distinct policies.

### Ownership and efficiency

```go
b := []byte("hello")
s := string(b)
b[0] = 'H'
fmt.Println(s) // hello
```

**Implementation detail:** ordinary conversions may require copying and allocation; compilers can elide them when semantics permit. No guaranteed heap allocation count, zero-copy conversion, or performance ranking follows from the specification. A `[]rune` conversion decodes UTF-8, replacing malformed sequences, and does not preserve arbitrary original bytes. Iteration avoids needing a materialized rune slice. Avoid using `unsafe` for routine text conversion: aliasing writable storage with immutable strings can violate the required lifetime and mutation contracts.

**Common patterns:** use `bytes` operations for byte slices, `strings` for string operations, `unicode/utf8` for explicit UTF-8 validation/decoding, and `unicode` for rune classification. Use `strings.Builder` for incremental string construction, `bytes.Buffer` for mutable byte accumulation and I/O. Prefer existing APIs over speculative conversion optimization. Streaming input may split a UTF-8 sequence across reads; don't independently decode arbitrary read chunks. A `bufio.Reader.ReadRune` can handle decoding across its internal buffer boundaries.

**Design judgment:** preserve bytes for protocols and binary formats, and establish explicit encoding/validation policies for human text at trust boundaries. Python's separate decoded string model is helpful when code-point operations dominate. Go's byte-oriented strings fit I/O-heavy workloads, but require careful choice of units. Neither is intrinsically faster for all workloads.

### Human text

`"é"` (U+00E9) and `"e\u0301"` (U+0065 followed by U+0301) compare unequal in both languages despite canonical equivalence. Neither ordinary string comparison nor length performs normalization. Grapheme clusters are a more useful default unit for user-perceived character limits (not a guarantee of display width); use Unicode grapheme segmentation and an explicit normalization policy if needed. Avoid normalizing opaque identifiers or protocol bytes indiscriminately.

## Optional practice (5–10 minutes)

Write `prefixRunes(s string, n int) (string, error)` that rejects invalid UTF-8 and negative limits, returns at most n code points, and never cuts a valid UTF-8 sequence. Test ASCII, `Aé世`, empty input, zero limit, and malformed bytes. This is deliberately not a grapheme-aware truncator.

Suggested solution (requires `fmt` and `unicode/utf8` imports):

```go
func prefixRunes(s string, n int) (string, error) {
    if n < 0 || !utf8.ValidString(s) {
        return "", fmt.Errorf("invalid limit or UTF-8")
    }
    count := 0
    for i := range s {
        if count == n { return s[:i], nil }
        count++
    }
    return s, nil
}
```

Expected: `prefixRunes("Aé世", 2)` gives `"Aé"`; a zero limit gives the empty string; `prefixRunes("\xff", 1)` returns an error. This solution validates the entire input before truncation, intentionally rejecting invalid data even after the desired prefix. The returned substring can retain original storage in typical implementations; consider `strings.Clone` only when retention matters. Practice solution reviewed by inspection, not executed.

## Primary sources and verification

Official references consulted on December 1, 2026:

- [Go specification: string types](https://go.dev/ref/spec#String_types), [range](https://go.dev/ref/spec#For_range), [conversions](https://go.dev/ref/spec#Conversions) — semantics, indexing, iteration and conversions.
- [Rob Pike: Strings, bytes, runes and characters in Go](https://go.dev/blog/strings) — conceptual distinction and text interpretation.
- [Go standard library: unicode/utf8](https://pkg.go.dev/unicode/utf8) — validation, rune counting, decoding widths.
- [Python built-in types](https://docs.python.org/3/library/stdtypes.html) — Python text and binary sequence behavior.

Additional references for further study: [Unicode grapheme boundaries (UAX #29)](https://www.unicode.org/reports/tr29/), [Unicode normalization (UAX #15)](https://www.unicode.org/reports/tr15/), [strings](https://pkg.go.dev/strings), [bytes](https://pkg.go.dev/bytes), [bufio](https://pkg.go.dev/bufio).

## Review and reproducibility

Example program supplied as `examples.go`. Executed `gofmt -w examples.go` and `go run examples.go` using installed Go **1.23.2 linux/amd64**. Output:

```text
0: U+0041
1: U+00E9
3: U+4E16
All checks passed
```

Assertions cover length, rune count, offsets, broken UTF-8, conversion independence in both directions, invalid-byte decoding versus valid replacement rune, canonical-equivalent strings, case conversion, and integer-to-string conversion. The installed toolchain is older than the current documentation; no test on a current supported release was performed. No allocation benchmarks were conducted.

**Editorial and audio QA:** two optional answered mental exercises; no code blocks, headings, links, or visual dependencies in narration; clear comparison with Python; practical protocol and display-name limits; three concluding takeaways and bridge to episode 29. Pronunciation: UTF-8 = “you tee eff eight”; rune rhymes with moon; Unicode = “you-ni-code”; grapheme = “graf-eem”. TTS rendering and actual listening review remain outstanding. Status: technically reviewed, not audio-approved.
