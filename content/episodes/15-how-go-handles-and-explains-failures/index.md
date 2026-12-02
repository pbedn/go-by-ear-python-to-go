{
  "title": "How Should a Go Program Handle and Explain Failures?",
  "weight": 15,
  "module": 4,
  "slug": "15-how-go-handles-and-explains-failures",
  "duration": "12:58",
  "duration_label": "12 minutes, 58 seconds"
}

**Track A · Module 4 — Reliable Everyday Go**  
**Prerequisites:** Episode 04 (explicit errors), 09 (nil), 11 (interfaces), 14 (package boundaries).  
**Learning promise:** Preserve useful failure information while letting the appropriate caller decide what to do.

## Learning objectives

- Distinguish propagation from recovery and boundary-level reporting.
- Wrap errors with meaningful context and explain `%w` versus `%v`.
- Use `errors.Is` for a documented match and `errors.As` to extract structured errors.
- Select sentinel or typed errors and decide which underlying details belong in a public contract.

## Mental model and design

Python's exception mechanism transfers control to a matching handler, supports traceback information and explicit exception chaining (`raise NewError(...) from exc`). Go's ordinary `error` returns leave control flow with the caller; neither automatic stack capture nor automatic propagation is a property of the built-in error interface. Python can also use explicit result values. Go has panic/recover, but they are not the standard mechanism for anticipated operational failures.

**Language guarantee:** `error` is an interface with the method `Error() string`. A concrete type with that method in its method set satisfies it implicitly. A nil interface is distinct from an interface containing a typed nil pointer; return literal `nil` on success rather than a nil `*SettingError` converted to `error`.

**Common pattern:** Check the returned error before using a result, according to the particular API contract. Some APIs (notably readers) can return usable data and an error together. Propagate when no local recovery is appropriate. Recover only when the caller can establish a valid alternative outcome. At a command boundary, report errors and choose an exit status; at an HTTP boundary, map errors to appropriate responses without exposing sensitive internals.

## Wrapping and classification

| Mechanism | Purpose | Important nuance |
|---|---|---|
| `return err` | Preserve failure unchanged | Appropriate if no useful context to add |
| `fmt.Errorf("load config: %w", err)` | Add context while retaining cause | Call after checking `err != nil` |
| `fmt.Errorf("load config: %v", err)` | Include human-readable error text | Does not itself preserve the wrapped relationship |
| `errors.Is(err, target)` | Match a known error | Can traverse wrappers and use custom `Is` methods; target must be comparable |
| `errors.As(err, &target)` | Find and extract a matching error | Target must be a non-nil pointer to a suitable error type or interface variable; invalid targets panic |

**Standard-library contract:** `Is` and `As` search the error tree, including the outer error first. The ordinary one-cause wrapper forms a chain; modern Go also supports multiple causes through `errors.Join` and multiple `%w` verbs. Traversal is depth-first, pre-order. `As` finds the first match, using assignability or custom `As` behavior. `errors.Unwrap` only invokes `Unwrap() error`, not the slice-returning form. Multiple-cause handling is outside the core narration.

A sentinel is a documented value, typically a package variable created once with `errors.New`. Independent calls to `errors.New` return distinct errors even when their messages agree. A typed error is useful when callers need structured data; the two approaches can coexist, including through custom matching or wrapping.

**Design judgment:** Wrap when you intend underlying classifications to remain inspectable. At abstraction boundaries, consider translating failures to your own documented contract instead. Merely switching to `%v` does not sanitize sensitive text. Keep diagnostic logging and safe external messages separate. Avoid redundant logging at every layer; this is a convention, not a language guarantee.

## Runnable demonstration

Save the following as `main.go`, then run `go run main.go`. It needs no external dependencies and creates a temporary directory to ensure the configuration file is absent.


```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

var ErrMissing = errors.New("configuration missing")

type SettingError struct{ Field, Reason string }

func (e *SettingError) Error() string { return e.Field + ": " + e.Reason }
func load(path string) ([]byte, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, fmt.Errorf("load configuration: %w", e)
	}
	return b, nil
}
func main() {
	d, e := os.MkdirTemp("", "ep15-")
	if e != nil {
		panic(e)
	}
	defer os.RemoveAll(d)
	_, err := load(d + "/missing")
	var pe *fs.PathError
	fmt.Println("missing:", errors.Is(err, fs.ErrNotExist))
	fmt.Println("path error:", errors.As(err, &pe))
	fmt.Println("text only:", errors.Is(fmt.Errorf("%v", err), fs.ErrNotExist))
	s := fmt.Errorf("validate: %w", &SettingError{"port", "out of range"})
	var se *SettingError
	if errors.As(s, &se) {
		fmt.Println("field:", se.Field)
	}
	fmt.Println("same text:", errors.Is(errors.New("configuration missing"), ErrMissing))
	fmt.Println("wrapped sentinel:", errors.Is(fmt.Errorf("startup: %w", ErrMissing), ErrMissing))
}
```

Observed output:

```text
missing: true
path error: true
text only: false
field: port
same text: false
wrapped sentinel: true
```

Note why `var pe *fs.PathError` followed by `errors.As(err, &pe)` passes a pointer to a pointer: the matching error is itself a pointer, and `As` needs to assign it to the caller's variable. The custom `SettingError` uses the same pattern. Do not compare the text of either error for program control flow.

## Optional practice (5–10 minutes)

Extend the demonstration with a startup policy that falls back to default configuration only when the default file is absent. An explicitly requested missing file, or any other error, must propagate. Test permission failure using a synthetic wrapped `fs.ErrPermission` rather than relying on OS permissions (which vary with privilege).

Suggested solution (add to the same file):

```go
func chooseConfig(data []byte, err error, explicitlyRequested bool) ([]byte, error) {
    if err == nil {
        return data, nil
    }
    if !explicitlyRequested && errors.Is(err, fs.ErrNotExist) {
        return []byte("port=8080"), nil
    }
    return nil, fmt.Errorf("startup: %w", err)
}
```

Expected behavior: success retains data; wrapped absence with an implicit path returns defaults and nil; explicit absence remains classifiable via `errors.Is`; wrapped permission failure never falls back. This policy deliberately assumes complete file reads, not a streaming API that permits partial results. The extension is a suggested exercise, not a separately executed test.

## Sources and verification

Reviewed 1 December 2026:

- [Go errors package](https://pkg.go.dev/errors): wrapping, tree traversal, Is, As, New, Unwrap; the retrieved documentation was tagged Go 1.27.4.
- [Working with Errors in Go 1.13 — official Go blog](https://go.dev/blog/go1.13-errors): interface, wrapping with `%w`, comparison with ordinary formatting, API commitments.
- [Python tutorial: Errors and Exceptions](https://docs.python.org/3/tutorial/errors.html): exception propagation, handlers, traceback, chaining.
- Additional reference: [Go specification, Errors](https://go.dev/ref/spec#Errors); [fmt.Errorf](https://pkg.go.dev/fmt#Errorf) (direct retrieval of the fmt page failed; wrapping semantics cross-checked against the errors documentation and Go blog).

**Execution:** `go version` reported `go1.23.2 linux/amd64`. `gofmt -w /tmp/ep15.go` and `go run /tmp/ep15.go` completed successfully; observed output is reproduced above. The available compiler is older than the retrieved documentation; examples use established APIs and no recent language features. No performance or implementation-internal claims are made.

## Editorial and listening review

- Curriculum outcomes: all five topics covered; connections to interfaces, package boundaries and observability retained.
- Two screen-free exercises: wrapped missing-file recognition and optional-file permission policy; answers follow in the narration.
- No raw syntax, links, citations, stage directions or screen references in narration. Two formatting verbs are spoken aloud because the distinction is essential.
- Pronunciation: `nil` = “nil”; `Errorf` = “Error F”; `%w` = “percent double-u”; `%v` = “percent vee”; `errors.Is` = “errors Is”; `errors.As` = “errors As”; `PathError` = “Path Error”.
- Three closing takeaways and bridge to Episode 16 (defer).
- Status: technically reviewed; written audio suitability reviewed, not rendered or listening-tested. Actual duration will depend on narration speed and pauses.
- Deliverable decision: lesson notes and review are combined here, and the executable example is embedded, to meet the requested two-file format. No changes to the curriculum or guidelines.
