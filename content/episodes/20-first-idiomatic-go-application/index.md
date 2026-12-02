{
  "title": "How Would You Design Your First Idiomatic Go Application?",
  "weight": 20,
  "module": 5,
  "slug": "20-first-idiomatic-go-application",
  "duration": "12:39",
  "duration_label": "12 minutes, 39 seconds"
}

**Track A · Module 5 — First Steps into Concurrency and Real Programs**  
**Prerequisites:** Episodes 01–19, particularly 10–19 (methods, interfaces, composition, packages, errors, defer, tooling, goroutines and channels).  
**Promise:** Design a small, testable command-line application verbally, without carrying over unnecessary architecture.

## Learning objectives

- Separate command-line responsibilities from processing logic using cohesive packages.
- Model results with a struct and use functions or methods according to actual state and behavior.
- Reuse small standard-library interfaces at meaningful boundaries.
- Define failure, cleanup, and test contracts explicitly.
- Justify sequential execution or bounded concurrency based on the workload.

## Design and contract

The selected example is `csvsummary FILE`, a standard-library-only utility counting records in headerless, comma-delimited CSV with exactly two fields per record. Empty input succeeds with zero; malformed input fails without a partial report. Blank lines are ignored by Go's CSV reader, and quoted multiline fields count as one record. This checks CSV syntax and width, not the semantic validity of fields. It is not a general CSV validator for all dialects. Output failures are propagated; output itself is not transactional.

| Responsibility | Design |
|---|---|
| CLI boundary | `main` and unexported `run`: arguments, open/close, output and exit status |
| Processing | `summary.Read(io.Reader) (Report, error)` |
| Result | Concrete `summary.Report` struct |
| Dependencies | Existing `io.Reader` and `io.Writer`; no custom service interfaces |
| Execution | Sequential, record by record |

**Python intuition:** Python's `csv.reader`, file-like objects, context managers and ordinary functions already support a similarly lightweight architecture. Python's reader takes an iterable of strings; Go's CSV reader takes a byte-oriented `io.Reader`. Python's context managers have lexical scope and may suppress exceptions; Go's `defer` runs on function return (including panic unwinding), not merely at the end of a block. Neither language requires classes or a framework here.

## Technical details and trade-offs

- **Language guarantee:** Interface satisfaction follows method sets and type rules, not an explicit implementation declaration. Exported identifiers begin with a Unicode uppercase letter and must be declared in a package block or be a field or method. A package is not the same as a module: a module groups versioned packages. The two-package layout is a design choice, not a requirement.
- **Documented API:** `csv.Reader.Read` returns `io.EOF` at normal exhaustion and may return a partial record together with an error. Process a record only after checking its error. Setting `FieldsPerRecord = 2` enforces width. Reading records incrementally avoids retaining the whole file, but memory is not bounded independently of record size. `io.Reader` permits bytes and an error in the same call; the CSV reader manages the lower-level byte reads.
- **Documented API:** `%w` in `fmt.Errorf` wraps the underlying error; `errors.Is` and `errors.As` inspect the chain. `io.EOF` is normal here, and the CSV API documents returning that sentinel directly. Do not equate every non-nil error with an exceptional failure at every layer.
- **Ownership convention:** The opener closes the file. The processing API does not close the reader. `defer f.Close()` intentionally ignores close errors for this read-only teaching example; production policy may require checking them. Output errors are checked explicitly. `os.Exit` skips deferred calls, so return through `run` first.
- **Design judgment:** A report struct is chosen for clarity and potential related fields; returning an integer is also sensible. Adding fields is not a blanket compatibility guarantee for external consumers. A small project can start in a single package. Introduce custom interfaces when a consumer has a real abstraction requirement.
- **Concurrency judgment:** Counting records is initially sequential. No speed claim is made. For independent files, measure sequential performance before adding bounded workers; each can own a local report and send a result to an aggregator. Define failure policy, cancellation, ordering, and completion protocol. A mutex is also reasonable for a shared total. The concurrent extension is conceptual, not implemented or benchmarked.

## Runnable reference implementation

Create a directory with the following files. The example uses no external dependencies. The module path is illustrative, not a published module.

### `go.mod`

```text
module example.com/csvsummary

go 1.23

```

### `main.go`

```go
package main

import (
	"example.com/csvsummary/summary"
	"fmt"
	"io"
	"os"
)

func run(args []string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: csvsummary FILE")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return fmt.Errorf("open %q: %w", args[0], err)
	}
	defer f.Close() // read-only input; close errors intentionally ignored in this example
	report, err := summary.Read(f)
	if err != nil {
		return fmt.Errorf("summarize %q: %w", args[0], err)
	}
	_, err = fmt.Fprintf(out, "records: %d\n", report.Records)
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

```

### `summary/summary.go`

```go
package summary

import (
	"encoding/csv"
	"fmt"
	"io"
)

type Report struct{ Records int }

// Read counts records in a headerless, two-column CSV stream.
// On failure it returns a zero Report and an error. The caller owns r.
func Read(r io.Reader) (Report, error) {
	c := csv.NewReader(r)
	c.FieldsPerRecord = 2
	var result Report
	for {
		_, err := c.Read()
		if err == io.EOF {
			return result, nil
		}
		if err != nil {
			return Report{}, fmt.Errorf("read record %d: %w", result.Records+1, err)
		}
		result.Records++
	}
}

```

### `summary/summary_test.go`

```go
package summary

import (
	"encoding/csv"
	"errors"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		count       int
		bad         bool
	}{
		{"empty", "", 0, false},
		{"valid", "a,b\nc,d\n", 2, false},
		{"quoted newline", "\"a\nb\",c\n", 1, false},
		{"bad width", "a,b\nc\n", 0, true},
		{"bad quote", "a,b\n\"c,d", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Read(strings.NewReader(tc.input))
			if (err != nil) != tc.bad || got.Records != tc.count {
				t.Fatalf("got %+v, %v", got, err)
			}
			if tc.bad {
				var pe *csv.ParseError
				if !errors.As(err, &pe) {
					t.Fatalf("expected parse error: %v", err)
				}
			}
		})
	}
}

```

### `main_test.go`

```go
package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("output unavailable") }

func TestRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.csv")
	if err := os.WriteFile(path, []byte("a,b\nc,d\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{path}, &out); err != nil || out.String() != "records: 2\n" {
		t.Fatalf("output %q, err %v", out.String(), err)
	}
	if err := run([]string{path}, failingWriter{}); err == nil {
		t.Fatal("expected output error")
	}
	if err := run(nil, &out); err == nil {
		t.Fatal("expected usage error")
	}
	if err := run([]string{path + "missing"}, &out); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing file: %v", err)
	}
}

```

## Optional practice (5–15 minutes)

Extend the report with a count of records whose first field equals `active`. Keep the existing contract and streaming design. Add a test with `active,x\ninactive,y\nactive,z\n`; expect three records and two active records. Add a malformed final record and check that both counts are zero on error. Hint: retain the slice returned by `Read` instead of discarding it; increment the new field only after the error checks, when indexing field zero is safe under the configured width. Do not add a goroutine or interface for this change. The supplied reference tests provide a runnable starting point; this extension has not been executed.

## Official sources

Consulted for this episode:

- [Effective Go](https://go.dev/doc/effective_go) — naming, interfaces, errors and defer; its examples are guidance rather than a complete modern style manual.
- [Organizing a Go module](https://go.dev/doc/modules/layout) — simple commands and supporting packages.
- [encoding/csv](https://pkg.go.dev/encoding/csv) — reader contract, record width, parsing and EOF.
- [io](https://pkg.go.dev/io) — Reader and Writer contracts.
- [testing](https://pkg.go.dev/testing) — package tests and subtests.
- [Python csv](https://docs.python.org/3/library/csv.html) — iterable input and CSV parsing.

Additional authoritative reference links: [Go specification](https://go.dev/ref/spec), [os](https://pkg.go.dev/os), [fmt](https://pkg.go.dev/fmt), [errors](https://pkg.go.dev/errors), [Python with statement](https://docs.python.org/3/reference/compound_stmts.html#the-with-statement).

## Review and verification

**Technical:** The exact embedded files were formatted and tested locally using `go1.23.2 linux/amd64`. This is an older toolchain, not the current supported release; no newer-toolchain execution is claimed.

Commands executed in the example module:

```text
$ go test ./...
ok  example.com/csvsummary          0.003s
ok  example.com/csvsummary/summary  0.003s
$ go build ./...
$ go vet ./...
```

Build and vet completed without diagnostics. Tests cover empty input, valid records, quoted newline, invalid width, invalid quoting, wrapped parse errors, normal CLI output, output failure, missing arguments and missing file. Process exit status and actual file-close failure were not independently tested. No performance benchmarks or concurrency tests were performed.

**Audio/editorial:** Two optional mental exercises with spoken answers; no code, URLs, headings or visual references in narration. Python comparison is deliberately symmetric. Three closing ideas connect the core course to Episodes 21 and 26. The narration has been text-reviewed, not rendered or listening-tested.

**Pronunciation:** Go (rhymes with “show”); CSV (C S V); CLI (C L I); I O Reader (eye oh reader); nil (rhymes with “will”); goroutine (go roo-teen); mutex (myoo-teks).

**Status:** Technically reviewed against listed documentation and local example tests; audio approval pending. Technical teaching notes, source code and review are consolidated here to satisfy the requested two-file format.
