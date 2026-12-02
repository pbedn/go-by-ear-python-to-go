{
  "title": "Which Python Habits Should You Leave Behind?",
  "weight": 41,
  "module": 10,
  "slug": "41-which-python-habits-should-you-leave-behind",
  "duration": "11:36",
  "duration_label": "11 minutes, 36 seconds"
}

**Go by Ear · Module 10: From Python Expert to Go Engineer**

**Duration:** 1,961 whitespace-delimited words; approximately 13–15 minutes at 135–150 words/minute, allowing short reflective beats. Prerequisites: earlier lessons on interfaces, composition, error handling, packages and HTTP.

## Lesson and objectives

Curriculum outcome: Identify over-generalized abstractions, inheritance translation, exception-shaped control flow, and unnecessary frameworks.

After listening, the learner should be able to:

- Recognize speculative interfaces and generic abstractions; prefer capabilities grounded in actual needs.
- Predict method selection when embedding a Go struct and distinguish it from Python overriding.
- Use ordinary error returns and wrapping instead of mechanically recreating exception flow.
- Choose libraries and frameworks according to requirements, keeping domain behavior independent of transport.

## Technical explanation

| Python intuition | Go alternative | Trade-off |
|---|---|---|
| Abstract base classes or protocols | Concrete types and focused, implicitly satisfied interfaces | Small contracts reduce coupling; too many fragmented contracts also harm clarity. |
| Inherited workflow with overridden hooks | Composition and explicit function or interface dependencies | Dependencies become visible; some forwarding or wiring may be needed. |
| Raise and catch exceptions across layers | Return errors, inspect or wrap them, defer cleanup | Explicit branches add verbosity but expose local decisions. |
| Select an application framework first | Assemble functions and standard-library components, adopt libraries as needed | Less framework coupling, but more responsibility for integration and operational safeguards. |

### Guarantees and contracts

- **Language guarantee:** Interface satisfaction depends on the type set and method set, not an explicit implements declaration. For ordinary method-only interfaces, matching methods suffice. Pointer and value method sets differ; an addressable value's ability to call a pointer-receiver method does not mean its value type implements the corresponding interface.
- **Language guarantee:** Struct embedding promotes eligible fields and methods; the receiver of a promoted method remains the embedded value (or pointer as appropriate). An outer method with the same name does not override calls inside the embedded receiver. Embedding is not subclassing.
- **Language guarantee:** Panic unwinds the current goroutine, invoking deferred functions. Recover stops a panic when called directly by a deferred function in that goroutine under the specified conditions. Recovery does not resume the panicking statement. An unrecovered panic terminates the program after unwinding that goroutine.
- **Library contract:** `io.Reader` supplies bytes through `Read(p []byte) (n int, err error)`. A reader may return bytes and an error together; consume bytes before handling the error when implementing a read loop. `io.ReadAll` handles that loop for bounded inputs.
- **Library contract:** `fmt.Errorf` with `%w` wraps an error; `errors.Is` and `errors.As` support inspection of wrapped errors. Exposing a wrapped error can make that underlying error part of an API contract. Do not compare error strings as a substitute for documented categories.
- **Library contract:** `http.Handler` has a `ServeHTTP` method. `http.HandlerFunc` adapts a matching function, and `http.ServeMux` dispatches requests. These provide composable HTTP primitives, not a full application framework.

### Patterns versus rules

Consumer-owned interfaces, concrete return types, and small packages are common design recommendations, not compiler requirements. An interface may be warranted with a single implementation when a stable seam is useful. Generics are suitable when the same algorithm applies to multiple types; they do not justify inventing a shared business workflow. Returning interface values can be appropriate when hiding implementation or expressing an abstraction is part of the API.

Use explicit dependencies (constructor arguments, function parameters, closures) when they clarify ownership. Avoid universal service locators and lifecycle interfaces unless they solve actual integration requirements. A framework is appropriate when its conventions, security integrations, ecosystem, or maintenance benefits outweigh its costs. Neither Go nor Python requires a particular architectural style.

Python supports composition, explicit error results, structural typing through protocols, and ordinary functions as dependencies. Python exceptions have typed handling, chaining, and cleanup constructs. The lesson compares defaults and trade-offs, not language capabilities in absolute terms.

## Runnable companion example

Copy into `examples.go`. This deliberately small example uses an in-memory string rather than implementing a production CSV importer. It demonstrates the embedding trap, a reader boundary, explicit validation, and error wrapping.

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type Base struct{}

func (Base) Validate() string { return "base" }
func (b Base) Run() string    { return b.Validate() }

type Customer struct{ Base }

func (Customer) Validate() string { return "customer" }

var ErrEmpty = errors.New("empty input")

func Import(r io.Reader, validate func(string) error) error {
	b, e := io.ReadAll(r)
	if e != nil {
		return fmt.Errorf("read: %w", e)
	}
	if e = validate(string(b)); e != nil {
		return fmt.Errorf("validate: %w", e)
	}
	return nil
}
func main() {
	c := Customer{}
	fmt.Println(c.Run(), c.Validate())
	v := func(s string) error {
		if s == "" {
			return ErrEmpty
		}
		return nil
	}
	fmt.Println(Import(strings.NewReader("Alice"), v))
	fmt.Println(errors.Is(Import(strings.NewReader(""), v), ErrEmpty))
}
```

Observed output:

```text
base customer
<nil>
true
```

`Customer.Run` calls `Base.Validate`; `Customer.Validate` directly calls the outer method. The explicit validation callback in `Import` is instead chosen by the caller. `errors.Is` recognizes the wrapped sentinel.

Production caveats: `io.ReadAll` consumes the whole input, so use only with bounded input or replace with streaming parsing. This example does not validate customer fields, persist records, implement cancellation, or provide an HTTP service. Real endpoints need request limits, timeouts, authentication as appropriate, and deliberate response/error mappings. Do not panic on malformed user input. Do not assume HTTP panic recovery can catch panics in separately launched goroutines.

## Optional practice (5–10 minutes)

Replace the validator callback with a stricter function that rejects whitespace-only input using `strings.TrimSpace`. Run the same import with `"Alice"`, `""`, and `"   "`. Expected: success, wrapped `ErrEmpty`, wrapped `ErrEmpty`.

Suggested replacement:

```go
v := func(s string) error {
    if strings.TrimSpace(s) == "" {
        return ErrEmpty
    }
    return nil
}
```

Add a third invocation: `fmt.Println(errors.Is(Import(strings.NewReader("   "), v), ErrEmpty))`. Expected `true`. This extension is provided as practice and was not separately executed.

## Official sources consulted (2026-12-01)

- [Go specification — struct types](https://go.dev/ref/spec#Struct_types), [method sets](https://go.dev/ref/spec#Method_sets), [interface types](https://go.dev/ref/spec#Interface_types), [handling panics](https://go.dev/ref/spec#Handling_panics): normative semantics.
- [Effective Go — embedding](https://go.dev/doc/effective_go#embedding): receiver behavior and composition. Use as guidance, not an exhaustive modern style manual.
- [Go Code Review Comments — interfaces](https://go.dev/wiki/CodeReviewComments#interfaces): consumer-side interfaces and restraint.
- [Go FAQ](https://go.dev/doc/faq): interface satisfaction and design rationale.
- [Organizing Go code](https://go.dev/blog/organizing-go-code): package boundaries and excessive subdivision.
- [Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility): API evolution and interface trade-offs.
- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors): wrapping and API commitments.
- [io package](https://pkg.go.dev/io#Reader) and [net/http package](https://pkg.go.dev/net/http): library contracts.
- [Python tutorial — classes](https://docs.python.org/3/tutorial/classes.html#inheritance), [errors and exceptions](https://docs.python.org/3/tutorial/errors.html), [typing.Protocol](https://docs.python.org/3/library/typing.html#typing.Protocol): comparison.

## Review and production notes

- **Technical verification:** `gofmt -w /tmp/ep41.go` and `go run /tmp/ep41.go` completed successfully using the available Go 1.23.2 linux/amd64 toolchain. This is an older toolchain; no test on a current supported release was performed. No Python or HTTP integration example was executed. No performance claims are made.
- **Audio review:** script is plain spoken paragraphs, without code, URLs, producer notes, or device-dependent instructions. Two optional mental exercises are answered immediately after a natural transition. Actual TTS generation and listening review remain pending.
- **Editorial:** one running customer-import example unifies the four required outcomes. The closing has three takeaways and connects directly to Episode 42, standard-library source reading.
- **Pronunciation:** Go (English word), nil (rhymes with fill), goroutine (go-roo-teen), HTTP (letter by letter), Reader (reader), middleware (middle-wear), sentinel (sen-tin-ul).
- **Delivery decision:** lesson, example code and review are consolidated into this technical-notes file to honor the requested two Markdown deliverables. No change to curriculum outcomes.
- **Status:** technically reviewed against official sources and the runnable example; not audio-reviewed or approved for publication.
