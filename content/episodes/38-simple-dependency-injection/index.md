{
  "title": "How Does Go Encourage Simple Dependency Injection?",
  "weight": 38,
  "module": 9,
  "slug": "38-simple-dependency-injection",
  "duration": "11:36",
  "duration_label": "11 minutes, 36 seconds"
}

**Course:** Go by Ear · Module 9 — Engineering Practices and Tooling  
**Prerequisites (editorial selection):** 09 (nil), 11 (interfaces), 13 (functions), 14 (packages), 22 (interface representation), 27 (writers), 37 (testing).  
**Duration:** approximately 13–15 minutes at 145–160 words per minute, allowing brief reflective beats.  
**Status:** technically reviewed; audio not rendered or listening-tested.

## Learning promise

Assemble a testable Go application using ordinary constructor functions, concrete dependencies and narrowly scoped interfaces rather than requiring a DI container.

### Learning objectives

- Distinguish dependency injection from interface-based polymorphism and dependency injection containers.
- Use ordinary constructor functions to supply configured dependencies explicitly.
- Define small consumer-owned interfaces when substitution is useful, while keeping concrete dependencies where sufficient.
- Create simple test doubles and explain what their tests establish and what requires integration testing.
- Identify initialization, typed-nil, ownership and lifecycle risks.

## Mental model and design rationale

Python developers can already pass objects into initializers, use duck typing or structural protocols, and patch names with `unittest.mock`. Injection is not unique to Go. The Go-specific combination is explicit typed parameters, ordinary functions and implicit interface satisfaction. Patching Python names can be valuable for legacy code; it introduces coupling to the namespace where lookup occurs. Go has no equivalent general-purpose standard-library monkey-patching mechanism for arbitrary compiled functions.

| Situation | Starting design |
|---|---|
| Deterministic formatter | Inject concrete configured type, or construct locally if there is no configuration decision to separate |
| External mail service | Consumer-defined `Sender` interface |
| Report output | Reuse `io.Writer` |
| One operation such as current time | Inject `func() time.Time` |
| Large startup graph | Explicit assembly first; consider helpers, generation or a container if warranted |

**Language guarantees:** Ordinary functions can return values, pointers and multiple results. Interface satisfaction follows the method-set/type-set rules; a pointer-receiver method belongs to the method set of the pointer type, not the corresponding non-pointer defined struct type. An interface with a dynamic type and a nil pointer value is not a nil interface. Extra methods do not prevent satisfaction of an ordinary method-only interface.

**Common conventions:** `New` or `NewService` names initialization functions, not special language constructs. The Go review guidance favors interfaces defined where consumed and returning concrete types where appropriate. Existing shared contracts such as `io.Writer` are often preferable to inventing identical local interfaces. A constructor is optional for useful zero-value types.

**Design judgment:** Prefer concrete dependencies unless there is a genuine behavioral boundary or substitution need. Keep assembly near the application's entry point; do not hide service lookup behind global state or use context values as a service registry. These are architectural recommendations rather than compiler requirements.

**Trade-offs:** Explicit wiring exposes dependency relationships but may become verbose. A container or generated assembly can reduce repetitive setup for large graphs; it brings tooling, conventions and possibly runtime resolution costs or failure modes. No performance advantage is asserted here. Avoid broad interfaces that couple consumers to unrelated operations. An interface does not guarantee semantic correctness, initialized receivers, concurrency safety or resource cleanup.

## Runnable companion example

The formatter remains concrete; only the external sending operation is abstracted. The recording sender is a test double that both records the call and supports a predetermined error. The second test demonstrates the typed-nil pitfall without invoking a method on a nil receiver.

Save the following as `episode38_test.go` in an empty directory and run `go test -v episode38_test.go`.

```go
package welcome

import (
	"errors"
	"fmt"
	"testing"
)

type Formatter struct{ Prefix string }

func (f Formatter) Message(name string) string { return f.Prefix + name }

type Sender interface {
	Send(address, message string) error
}
type Service struct {
	formatter Formatter
	sender    Sender
}

func NewService(f Formatter, s Sender) *Service { return &Service{formatter: f, sender: s} }
func (s *Service) Welcome(address, name string) error {
	if err := s.sender.Send(address, s.formatter.Message(name)); err != nil {
		return fmt.Errorf("send welcome: %w", err)
	}
	return nil
}

type recordingSender struct {
	address, message string
	err              error
}

func (r *recordingSender) Send(address, message string) error {
	r.address, r.message = address, message
	return r.err
}
func TestWelcome(t *testing.T) {
	r := &recordingSender{}
	s := NewService(Formatter{Prefix: "Welcome, "}, r)
	if err := s.Welcome("a@example.com", "Ada"); err != nil {
		t.Fatal(err)
	}
	if r.address != "a@example.com" || r.message != "Welcome, Ada" {
		t.Fatalf("unexpected recording: %+v", r)
	}
	sentinel := errors.New("offline")
	r.err = sentinel
	if err := s.Welcome("a@example.com", "Ada"); !errors.Is(err, sentinel) {
		t.Fatalf("got %v", err)
	}
}
func TestTypedNil(t *testing.T) {
	var r *recordingSender
	var s Sender = r
	if s == nil {
		t.Fatal("expected non-nil interface")
	}
}
```

In production, a separate mail package can expose a concrete client with a matching `Send(address, message string) error` method. The application entry point would construct that client, handle initialization errors, and pass it to `NewService`. The concrete client need not import the consumer package. This is a conceptual production wiring example, not a tested real email integration. The constructor in the runnable sample assumes valid non-nil dependencies; it does not attempt to validate every possible interface value. The caller owns that initialization invariant.

### Optional after-listening challenge (5–10 minutes)

Create a `Report` function accepting an `io.Writer` and a string. Write a line to the destination and return any write error. Test it using `bytes.Buffer`, then create a writer that always returns a sentinel error. Verify that both cases behave correctly. For production, use an open file and check relevant write and close errors at the appropriate ownership boundary.

Suggested solution (illustrative, not executed):

```go
func Report(w io.Writer, text string) error {
    _, err := fmt.Fprintln(w, text)
    return err
}
```

Imports: `io`, `fmt`; tests additionally use `bytes`, `errors`, and `testing`. Expect `buffer.String()` to equal the supplied text plus a newline. A failing writer can implement `Write([]byte) (int, error)` and return zero and the sentinel error. Check with `errors.Is`.

## Official sources and verification

Documentation consulted for this episode:

- [Go Code Review Comments — Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces): consumer-owned interfaces, avoiding speculative abstraction, concrete returns.
- [Effective Go — Constructors and composite literals; Interfaces and other types](https://go.dev/doc/effective_go): initialization functions and small behavioral contracts.
- [Go specification — Interface types](https://go.dev/ref/spec#Interface_types) and [Method sets](https://go.dev/ref/spec#Method_sets): formal satisfaction rules.
- [Go FAQ](https://go.dev/doc/faq): implicit interface satisfaction and nil interface values.
- [Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility): adding interface methods versus extending concrete types; compatibility nuances.
- [Compile-time Dependency Injection With Go Cloud's Wire](https://go.dev/blog/wire): explicit constructor injection and generated versus reflection-based wiring. Used as historical design context, not a recommendation to adopt a currently maintained tool.
- [Python unittest.mock](https://docs.python.org/3/library/unittest.mock.html#where-to-patch): patching the namespace of lookup rather than necessarily the original definition.

### Executed verification

Toolchain: `go version go1.23.2 linux/amd64` (available local version; not claimed to be the latest release).

Commands executed on the embedded companion example:

```text
gofmt -w /tmp/episode38_test.go
go test -v /tmp/episode38_test.go
```

Observed result:

```text
=== RUN   TestWelcome
--- PASS: TestWelcome (0.00s)
=== RUN   TestTypedNil
--- PASS: TestTypedNil (0.00s)
PASS
ok   command-line-arguments  0.007s
```

No network provider was contacted. The success and error paths, message recording and typed-nil inequality were exercised. The optional report challenge and Python comparisons were not executed. No performance benchmarks were conducted.

## Editorial and audio review

- Curriculum outcome retained; constructor functions, concrete dependencies, small consumer-owned interfaces and test doubles all covered.
- Two answered listening exercises: extra methods and implicit satisfaction; selecting a writer boundary for report output.
- Narration is standalone, with no code blocks, URLs, visual references or device interaction.
- Pronunciation: `nil` rhymes with “mill”; `io.Writer` may be spoken as “eye oh Writer”; `NewService` as “New Service”; DI as “dee eye”.
- Three closing takeaways and bridge to Episode 39 included.
- Narration length: 2,067 words, slightly above the typical guideline range of 1,350–1,950; estimated 13–15 minutes at a moderate delivery rate. Actual runtime depends on voice and pauses.
- Deliverable decision: combine lesson and review into this technical-notes file, embed the verified example, and deliver the two Markdown files requested rather than four separate files.
- Pending: TTS pronunciation, actual duration, and screen-free listening review. Do not mark the episode audio-approved until those checks are completed.
