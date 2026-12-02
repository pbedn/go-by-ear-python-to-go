{
  "title": "How Do You Design a Small, Stable Go Library?",
  "weight": 43,
  "module": 10,
  "slug": "43-design-a-small-stable-go-library",
  "duration": "12:12",
  "duration_label": "12 minutes, 12 seconds"
}

**Course:** Go by Ear · Module 10 — From Python Expert to Go Engineer  
**Curriculum outcome:** Choose simple APIs, restrained interfaces, thoughtful error behavior, compatibility constraints, and package boundaries.  
**Prerequisites:** Episodes 41–42, plus earlier lessons on interfaces, errors, packages, modules and testing.  
**Promise:** Design a library around callers' needs while preserving the freedom to improve its implementation.

## Learning objectives

- Select a narrow, useful public API and distinguish representation from behavior.
- Explain consumer-owned interfaces, standard interfaces and concrete return types.
- Specify error identity, partial results and resource ownership deliberately.
- Evaluate source and behavioral compatibility, including changes to signatures, interfaces and defaults.
- Organize a small package and test it from a consumer's perspective.

## Design walkthrough

The teaching example is a deliberately small settings parser, not a production replacement for TOML, JSON or established configuration libraries. Its public surface is `Parse(io.Reader) (Config, error)`, `Config.Get(string) (string, bool)` and `ErrInvalid`.

| Decision | Rationale and cost |
|---|---|
| `io.Reader` input | Reuses a widely implemented byte-reading abstraction; callers own the reader and any closing. No built-in cancellation guarantee. |
| Concrete `Config` result | Allows consumers to define their own interfaces; hides storage but commits to a concrete public type. |
| Unexported map | Prevents ordinary external direct mutation; shallow copies still share the map. The implementation never writes after publication. |
| Useful zero value | Nil-map lookup is valid, so an uninitialized `Config` behaves as empty. |
| `Get` returns a boolean | Distinguishes absent keys from present empty values. |
| `ErrInvalid` sentinel | Stable classification via `errors.Is`; commits the package to that classification. |
| No partial result | Simplifies callers, at the cost of discarding earlier valid settings after an error. |
| One package | Keeps the public type and parser cohesive; avoids speculative package splitting. |

### Language and toolchain guarantees

Go's specification defines export rules, function types, interface satisfaction and nil-map behavior. Capitalized identifiers are exported when declared in the appropriate package-block, field or method context; unexported members remain accessible inside their defining package. Method satisfaction requires the appropriate method set, not just matching names. Go prohibits direct and indirect package import cycles. Go's build tooling enforces `internal` import restrictions: only code within the tree rooted at the parent of the `internal` directory may import such a package.

`Config` has a value receiver, so both `Config` and `*Config` satisfy the example consumer interface. A nil `*Config` is not a supported receiver; the useful zero value is `Config{}`. The map makes `Config` non-comparable: two Config values cannot be compared with `==`. An explicit equality function could provide a separate notion of equality. Concurrent read-only access to the underlying map is safe after correct publication; this does not authorize racing on variables containing Config or modifying the map within the package.

### Common design patterns, not universal rules

Prefer existing narrow interfaces at genuine boundaries. Let consumers specify the methods they need. Returning an interface is reasonable when alternative implementations are intentionally part of the API. Returning concrete types is not a blanket rule. Prefer synchronous functions when concurrency policy belongs to callers. Package names should describe a cohesive responsibility rather than the kind of code contained inside.

### Compatibility review

| Proposed change | Impact |
|---|---|
| Add a method to an exported interface | Can break existing external implementations. |
| Add a method to a concrete type | Usually additive, but embedding can introduce ambiguous selectors or change method promotion and interface satisfaction. |
| Add a required parameter | Breaks existing calls and function-value assignments. |
| Make a function variadic | May preserve ordinary direct calls but changes its function type. |
| Add a new function | Usually preferable to changing the original signature; unusual dot-import name collisions remain possible. |
| Add an options struct field | Keyed literals generally survive; unkeyed literals and comparability assumptions may not. |
| Change duplicate-key behavior | Behavioral break even with identical signatures. |
| Wrap a new underlying error | Exposes a new observable error relationship; decide whether it belongs in the contract. |

For a stable module, use semantic versioning: compatible fixes typically increment patch, compatible features increment minor, incompatible public changes increment major. For ordinary module-aware paths, v2 and higher require a matching major-version suffix (with special rules for gopkg.in and legacy non-module versions). The Go 1 compatibility policy applies to Go itself, not automatically to independently published libraries. Document the compatibility policy of your own module. A v0 module signals an unstable API, not a license to disregard users.

### Python comparison

Python file-like objects, duck typing and `typing.Protocol` can express narrow consumer needs. Type hints are not generally enforced by the Python runtime. Python keyword/default arguments provide a convenient extension mechanism, although changing defaults or adding arguments can still break callers in some circumstances. Custom exceptions and chaining allow stable error categories and useful diagnostic causes. Python's underscore conventions and name mangling are different from Go's package-level export control. Neither language guarantees good library design simply by its choice of syntax.

## Runnable companion example

Create a directory and save the following three files. The example uses only the standard library. The parser accepts blank lines, trims whitespace, splits on the first equals sign, and rejects empty keys, missing separators and duplicate keys. Empty values are valid. No comment or quoting syntax is implemented. A non-nil, usable reader is required. The scanner can read beyond the offending line before reporting an error, and has a default token-size limit (nominal maximum 64 KiB, actual maximum can be smaller due to buffering). Scanner errors are wrapped rather than classified as syntax errors. Successful scanning consumes input through EOF; failures do not promise a resumable reader position. This choice is intentional and should be revisited before a production API is frozen.

### `go.mod`

```text
module example.com/config

go 1.23
```

### `config.go`

```go
// Package config parses a small line-oriented settings format.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ErrInvalid identifies malformed settings.
var ErrInvalid = errors.New("invalid configuration")

// Config is a read-only collection of settings. Its zero value is empty.
type Config struct{ values map[string]string }

// Get returns the value and whether the key exists.
func (c Config) Get(key string) (string, bool) { v, ok := c.values[key]; return v, ok }

// Parse reads settings through EOF on success without closing r.
// Blank lines are ignored; keys and values are trimmed. Duplicate or empty
// keys and missing separators produce ErrInvalid. Lines are subject to the
// default bufio.Scanner token limit. Scan errors are wrapped. On failure,
// Parse returns an empty Config and may have consumed additional input.
func Parse(r io.Reader) (Config, error) {
	values := make(map[string]string)
	s := bufio.NewScanner(r)
	for line := 1; s.Scan(); line++ {
		text := strings.TrimSpace(s.Text())
		if text == "" {
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return Config{}, fmt.Errorf("line %d: %w", line, ErrInvalid)
		}
		if _, exists := values[key]; exists {
			return Config{}, fmt.Errorf("line %d: duplicate key: %w", line, ErrInvalid)
		}
		values[key] = strings.TrimSpace(value)
	}
	if err := s.Err(); err != nil {
		return Config{}, fmt.Errorf("scan configuration: %w", err)
	}
	return Config{values: values}, nil
}
```

### `config_test.go`

```go
package config_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"example.com/config"
)

type getter interface{ Get(string) (string, bool) }

var _ getter = config.Config{}

type trackedReader struct {
	io.Reader
	closed bool
}

func (r *trackedReader) Close() error { r.closed = true; return nil }

func TestParse(t *testing.T) {
	r := &trackedReader{Reader: strings.NewReader("host = local\nempty=\n")}
	c, err := config.Parse(r)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := c.Get("host"); v != "local" || !ok {
		t.Fatal(v, ok)
	}
	if v, ok := c.Get("empty"); v != "" || !ok {
		t.Fatal(v, ok)
	}
	if _, ok := c.Get("missing"); ok {
		t.Fatal("unexpected key")
	}
	if r.closed {
		t.Fatal("reader closed")
	}
	var zero config.Config
	if _, ok := zero.Get("host"); ok {
		t.Fatal("nonempty zero value")
	}
	if _, err := config.Parse(strings.NewReader("\n")); err != nil {
		t.Fatal(err)
	}
}

func TestFailures(t *testing.T) {
	for _, input := range []string{"a=1\na=2", "a=1\nbad", "=value"} {
		c, err := config.Parse(strings.NewReader(input))
		if !errors.Is(err, config.ErrInvalid) {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, ok := c.Get("a"); ok {
			t.Fatal("partial result")
		}
	}
	cause := errors.New("connection lost")
	_, err := config.Parse(iotest.ErrReader(cause))
	if !errors.Is(err, cause) {
		t.Fatal(err)
	}
	if _, err := config.Parse(strings.NewReader("a=" + strings.Repeat("x", 100000))); err == nil {
		t.Fatal("expected scanner limit")
	}
}
```

## Optional after-listening challenge (5–15 minutes)

Add `Options` with a boolean field `AllowDuplicateKeys` and a new function `ParseWithOptions(r io.Reader, opts Options) (Config, error)`. Make existing `Parse` delegate with the zero options value. Keep the existing behavior unchanged, and explicitly document last-value-wins when the option is enabled.

Suggested solution: rename the current implementation to `ParseWithOptions`, add the options argument, and change the duplicate-key condition to `exists && !opts.AllowDuplicateKeys`. Define the wrapper and option type as follows:

```go
type Options struct { AllowDuplicateKeys bool }

func Parse(r io.Reader) (Config, error) {
    return ParseWithOptions(r, Options{})
}
```

Expected tests: all existing tests continue to pass; parsing `a=1\na=2` with the option enabled succeeds and returns `2`; parsing the same input with default options still returns an error matching `ErrInvalid`. Also test that `var parse func(io.Reader) (config.Config, error) = config.Parse` compiles. The exercise solution is a suggested modification, not a separately executed test.

## Sources and verification

Official documentation consulted for this episode:

- [Go specification](https://go.dev/ref/spec): exported identifiers, method sets, interface types, map indexing, function types and imports.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments): interfaces, package names, error handling and synchronous functions.
- [Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility): signature changes, interfaces, option patterns and additive evolution.
- [Package names](https://go.dev/blog/package-names): package cohesion and caller-facing names.
- [Go doc comments](https://go.dev/doc/comment): public API documentation.
- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) and [errors](https://pkg.go.dev/errors): wrapping and error classification as API commitments.
- [bufio](https://pkg.go.dev/bufio): Scanner limits, read-ahead and error reporting.
- [Go Modules Reference](https://go.dev/ref/mod) and [Publishing Go Modules](https://go.dev/blog/publishing-go-modules): semantic versions and import compatibility.
- [Go 1 compatibility](https://go.dev/doc/go1compat): caveats involving exported fields, methods and names.
- [Python typing](https://docs.python.org/3/library/typing.html), [classes](https://docs.python.org/3/tutorial/classes.html), [function arguments](https://docs.python.org/3/tutorial/controlflow.html), [errors and exceptions](https://docs.python.org/3/tutorial/errors.html): comparison with Python's protocols, privacy conventions, call syntax and exception model.

### Executed verification

Local compiler: `go version go1.23.2 linux/amd64`. This is the available toolchain, not a claim that it is the latest or currently supported release. The example was formatted with `gofmt -w *.go`, compiled and tested with `go test -v ./...`, and checked using `go vet ./...` (no diagnostics). Actual test output:

```text
=== RUN   TestParse
--- PASS: TestParse (0.00s)
=== RUN   TestFailures
--- PASS: TestFailures (0.00s)
PASS
ok  \texample.com/config\t0.003s
```

The tests exercise the public API from an external test package, including implicit interface satisfaction, empty and missing values, zero value, resource ownership, malformed input, duplicate rejection, discarded partial results, wrapped read errors and scanner limit. No benchmark, race test, compatibility checker or newer-toolchain execution is claimed.

## Editorial and audio review

- **Curriculum coverage:** all five specified design dimensions addressed through one continuous example. Episode 41's restraint and Episode 42's distinction between API and implementation are reinforced. Forward link: Episode 44, verbal end-to-end program design.
- **Listening exercises:** two optional, answered questions: expanding a public interface and changing duplicate-key policy. Neither requires interaction or visual syntax.
- **Trade-offs:** concrete vs interface returns, error wrapping vs abstraction, defaults vs flexibility, private representation vs direct access.
- **Pronunciation:** `io.Reader` → “I O Reader”; API → individual letters; `nil` → rhymes with “ill”; `ErrInvalid` → “error invalid”; `errors.Is` → “the Is function in the errors package”; EOF → individual letters or “end of file.”
- **Delivery decision:** lesson and review content combined here to honor the requested two Markdown files. The code is embedded so it can be reproduced without additional downloads.
- **Status:** technically reviewed on the available toolchain; script editorially reviewed, but no TTS sample, rendered audio, screen-free playback review or learner feedback. Not audio-approved.

**Length:** 2,151 spoken words; approximately 14–15 minutes at 150–155 words per minute with brief reflective beats. Slower delivery may exceed the target. The script runs slightly above the guideline’s usual word-count range.
