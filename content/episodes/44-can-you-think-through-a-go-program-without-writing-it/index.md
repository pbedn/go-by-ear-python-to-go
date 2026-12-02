{
  "title": "Can You Think Through a Go Program Without Writing It?",
  "weight": 44,
  "module": 10,
  "slug": "44-can-you-think-through-a-go-program-without-writing-it",
  "duration": "11:10",
  "duration_label": "11 minutes, 10 seconds"
}

**Track B, Module 10 — From Python Expert to Go Engineer.** Course finale. Prerequisites: core track and selected deep dives, particularly episodes 40–43. No formal per-episode prerequisites are specified in the curriculum; this recommendation is editorial.

**Curriculum outcome:** Design and explain an end-to-end Go project verbally, articulate trade-offs, and identify what to test after listening.

**Learning promise:** Turn a small operational requirement into a concrete, testable Go design without depending on syntax recall.

### Objectives

- Specify input, output, validation, and error contracts.
- Choose concrete representations and small standard-library interfaces at I/O boundaries.
- Explain streaming, state ownership, deterministic output, and resource cleanup.
- Justify sequential execution before adding concurrency.
- Identify normal, boundary, and failure-path tests.

## Design notes

The teaching project is `logsummary`, a strict line-delimited JSON log summarizer. Each line contains a service string and integer status in 100–599. Count requests and statuses 500–599 by service; sort service names; reject malformed or invalid records, including blank lines. Empty input is valid. No report is emitted on input failure. Output errors propagate, but output is not transactional.

The Python counterpart can use `with open(...)`, line iteration, `json.loads`, dictionaries or counter objects, `sorted`, and outer exception handling. Python can also use structural typing, explicit results and streaming; these are not uniquely Go capabilities. Its insertion-ordered dictionaries still require sorting for the chosen output contract.

### Technical distinctions

| Classification | Point |
|---|---|
| Language guarantee | Map iteration order is unspecified; absent keys yield the value type's zero value. A struct read from a map is a value copy; its fields cannot be assigned directly through a map index. |
| Library contract | Scanner stops at EOF or error; check `Err` after iteration. `Buffer` configures the maximum token buffer, not an exact guaranteed payload length (delimiters and buffering matter). |
| Library contract | `json.Unmarshal` populates exported fields, reports syntax/type errors, and may leave missing fields unchanged. Fresh records and validation are necessary. |
| Library contract | Reader/Writer permit interchangeable input/output implementations; `os.Exit` skips defers. |
| Common pattern | Return errors with context using `%w`, check them at boundaries, use `defer` for owned resources, and test with in-memory streams. |
| Design judgment | Fail on bad input; use sequential processing; sort output; keep one package until reuse warrants another. |
| Complexity reasoning, not benchmark | Retained aggregation state scales with distinct services and their key sizes; scanner memory is bounded by configuration, and sorting requires a slice of keys. Transient allocations and GC affect actual memory use. |

### Architecture and trade-offs

`main` owns process termination and diagnostic output. `run` owns the opened file and calls `summarize` then `report`. Neither core function closes caller-owned streams. The report uses quoted service names, tab-separated counts and no header. The map stores small concrete structs; storing pointers is possible but unnecessary here. There are no external dependencies or goroutines. Profile a realistic workload before introducing workers; if added, coordinate cancellation, error propagation, bounded buffering and map ownership.

**Deliberate limitations:** This is a teaching CLI, not a fully hardened parser. The standard JSON decoder accepts unknown fields, case-insensitive field matches and duplicate keys (later values may replace earlier ones); validation only enforces the stated nonempty name and status range. It does not reject whitespace-only names, impose a total input or distinct-service limit, or guard against integer counter overflow. The configured scanner maximum is 1 MiB, not a promise to accept exactly 1 MiB of payload. Read-only file close errors are intentionally ignored. Output can be partial on write failure; diagnostic write errors are ignored. No context cancellation or HTTP adapter is implemented. Production requirements may call for stricter parsing, resource quotas, or transactional publication.

## Runnable reference implementation

Save as `main.go` in a fresh directory.

```go
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
)

type record struct {
	Service string `json:"service"`
	Status  int    `json:"status"`
}
type tally struct{ Requests, Failures int64 }

func summarize(r io.Reader) (map[string]tally, error) {
	counts := make(map[string]tally)
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 4096), 1024*1024)
	line := 0
	for s.Scan() {
		line++
		var rec record
		if err := json.Unmarshal(s.Bytes(), &rec); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if rec.Service == "" || rec.Status < 100 || rec.Status > 599 {
			return nil, fmt.Errorf("line %d: invalid record", line)
		}
		t := counts[rec.Service]
		t.Requests++
		if rec.Status >= 500 {
			t.Failures++
		}
		counts[rec.Service] = t
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("read after line %d: %w", line, err)
	}
	return counts, nil
}

func report(w io.Writer, counts map[string]tally) error {
	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t := counts[name]
		if _, err := fmt.Fprintf(w, "%q\t%d\t%d\n", name, t.Requests, t.Failures); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	return nil
}

func run(args []string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: logsummary FILE")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer f.Close() // read-only input; close error deliberately ignored in this example
	counts, err := summarize(f)
	if err != nil {
		return err
	}
	return report(out, counts)
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Save the following as `main_test.go` in the same directory.

```go
package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

var broken = errors.New("broken stream")

type badReader struct{}

func (badReader) Read([]byte) (int, error) { return 0, broken }

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, broken }

func TestSummarize(t *testing.T) {
	input := `{"service":"web","status":503}` + "\n" + `{"service":"api","status":200}` + "\n" + `{"service":"web","status":404}`
	got, err := summarize(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := report(&out, got); err != nil {
		t.Fatal(err)
	}
	if want := "\"api\"\t1\t0\n\"web\"\t2\t1\n"; out.String() != want {
		t.Fatalf("got %q; want %q", out.String(), want)
	}
}
func TestInvalid(t *testing.T) {
	for _, input := range []string{"{", "{}", "null", `{"service":"web","status":600}`, "\n", strings.Repeat("x", 1024*1024+1)} {
		if got, err := summarize(strings.NewReader(input)); err == nil || got != nil {
			t.Fatal("expected failure without partial result")
		}
	}
}
func TestIO(t *testing.T) {
	input := io.MultiReader(strings.NewReader(`{"service":"web","status":200}`+"\n"), badReader{})
	if got, err := summarize(input); got != nil || !errors.Is(err, broken) {
		t.Fatalf("got %v, %v", got, err)
	}
	if err := report(badWriter{}, map[string]tally{"web": {1, 0}}); !errors.Is(err, broken) {
		t.Fatal(err)
	}
}
func TestEmpty(t *testing.T) {
	got, err := summarize(strings.NewReader(""))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}
```

### Run locally

```sh
go mod init example.com/logsummary
go test -v
go vet ./...
go run . sample.jsonl
```

Example `sample.jsonl`:

```json
{"service":"web","status":503}
{"service":"api","status":200}
{"service":"web","status":404}
```

Expected output (columns separated by tabs):

```text
"api"   1   0
"web"   2   1
```

## Optional after-listening challenge (10 minutes)

Add a minimum-request threshold to the report (not the aggregation), then test that services with fewer requests are excluded and that surviving services remain sorted. Hint: filter the service names while building the sortable slice. For a threshold of two and the sample above, only `web` should appear, with two requests and one failure. Reject negative thresholds at the CLI boundary. The reference implementation is the starting solution; the extension is not implemented or tested here.

## Official sources

Reviewed for the episode on 2026-12-01; web documentation may describe a newer release than the locally available compiler. No newer language feature is required by these examples.

- [Go specification — map index expressions](https://go.dev/ref/spec#Index_expressions), [range iteration](https://go.dev/ref/spec#For_statements), [defer](https://go.dev/ref/spec#Defer_statements), [interface types](https://go.dev/ref/spec#Interface_types).
- [bufio.Scanner, Err and Buffer](https://pkg.go.dev/bufio#Scanner) — line scanning, limits and failure handling.
- [encoding/json.Unmarshal](https://pkg.go.dev/encoding/json#Unmarshal) — decoding, matching fields and errors.
- [io.Reader and io.Writer](https://pkg.go.dev/io) — stream contracts and in-memory substitutes.
- [os.Exit](https://pkg.go.dev/os#Exit) — termination without deferred cleanup.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) — interfaces, error handling and synchronous APIs; guidance rather than language guarantees.
- [Python json](https://docs.python.org/3/library/json.html) and [argparse](https://docs.python.org/3/library/argparse.html) — Python comparison.

## Review and verification

**Executed:** Go 1.23.2, linux/amd64. Formatted both source files with `gofmt -w *.go`; in a temporary directory ran `GO111MODULE=off go test -v` and `GO111MODULE=off go vet`. All four test functions passed (`TestSummarize`, `TestInvalid`, `TestIO`, `TestEmpty`); vet exited successfully without diagnostics. Tests cover known totals/order, final line without newline, malformed and missing records, out-of-range status, oversized line, empty input, injected read error after valid input, injected write error. CLI process exit behavior and actual disk failure have not been tested end-to-end; the Python comparison was documentation-reviewed, not executed. No performance benchmark or race-detector run claimed.

**Audio editorial review:** Screen-free narrative, no code, URLs, markup headings or external references in the spoken file. Two optional mental exercises are answered immediately after a spoken beat. Three closing takeaways and a forward connection to independent practice (the curriculum ends here). Pronunciation: JSON = “JAY-sawn” or “JAY-son”; I/O = “eye oh”; CLI = “see ell eye”; goroutine = “go routine”; defer = “dee-FUR”; nil rhymes with “will.” No actual audio generated or listened to. Timing is estimated only.

**Status:** Technically reviewed; written audio review complete; audio/listening approval pending. The requested two-file format consolidates lesson and review here and embeds runnable examples rather than delivering separate source files. Pilot listening feedback was not available in this task.
