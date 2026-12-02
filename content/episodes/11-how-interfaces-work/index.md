{
  "title": "How Do Interfaces Work Without Explicit Implementation?",
  "weight": 11,
  "module": 3,
  "slug": "11-how-interfaces-work",
  "duration": "14:01",
  "duration_label": "14 minutes, 1 seconds"
}

Track A · Module 3 — Behavior Without Classes · Target: 10–15 minutes

Prerequisites: episodes 03 (static typing), 07–09 (values, pointers and nil), 10 (structs and methods). Connections: 12 (composition), 22 (interface representation), 26–27 (streaming), 38 (dependency injection).

## Learning promise

Design a Go function around the behavior it needs rather than the concrete implementation it happens to use.

## Objectives

- Explain structural satisfaction of ordinary, method-based interfaces without an implementation declaration.
- Predict satisfaction for value and pointer receiver methods.
- Explain an interface value's static type, dynamic concrete type and dynamic value, including typed nil.
- Define a narrow interface at a consuming package's boundary and use a test double without subclassing.
- Decide when a concrete type or existing interface is preferable.

## Technical model

**Language guarantee.** A basic interface describes a set of acceptable types through required methods. A concrete type satisfies it when its method set contains all required methods, with identical signatures (parameter names need not match). Additional methods do not disqualify it. No explicit `implements` clause or inheritance is necessary. Go's full type-set rules also cover generic constraints, but non-basic interfaces cannot be used as ordinary variable types; defer this topic to episode 23. See [spec: interface types](https://go.dev/ref/spec#Interface_types) and [implementation](https://go.dev/ref/spec#Implementing_an_interface).

```go
type Sender interface {
    Send(string) error
}

type Recorder struct { Messages []string }

func (r *Recorder) Send(message string) error {
    r.Messages = append(r.Messages, message)
    return nil
}

func notify(s Sender) error {
    return s.Send("report ready")
}
```

A different provider with the same method signature can be passed to `notify`. A method returning no result, or returning a particular concrete error type instead of `error`, does not match. Satisfaction does not validate behavioral promises, e.g. that a sender genuinely delivers messages or reports failure reliably. An exported method is needed for independent implementations across packages; unexported method names have package-specific identity.

### Method sets and receiver choice

For an ordinary defined struct type `T` without embedded fields, the method set of `T` includes methods with receiver `T`; that of `*T` includes methods with either receiver. Embedding adds promotion rules (episode 12). An addressable variable `r` may use `r.Send(...)` as shorthand for `(&r).Send(...)`, but `notify(r)` is rejected because `Recorder` does not satisfy `Sender`. Pass `&r` instead. For a value receiver, both the value and pointer types satisfy the matching interface.

```go
var r Recorder
r.Send("direct call")   // valid
notify(&r)             // valid; handle error in production
// notify(r)           // compile-time rejection
var _ Sender = (*Recorder)(nil) // optional compile-time assertion
```

The assertion is not a registration mechanism. It checks compatibility without calling a method. See [method sets](https://go.dev/ref/spec#Method_sets), [calls](https://go.dev/ref/spec#Calls), [assignability](https://go.dev/ref/spec#Assignability).

### Interface values

**Language guarantee / conceptual model.** An interface variable has a fixed static type; its non-nil value carries a dynamic concrete type and a corresponding value. Assignment follows normal value semantics: a struct value is copied (not necessarily a deep copy), a pointer value continues to refer to its target. Assigning an interface to another compatible interface preserves the underlying dynamic type/value rather than nesting interface wrappers. Method dispatch selects the implementation for the dynamic type; the operations directly available through the interface are limited by its static contract. This is not a promise about memory layout, allocation or machine-level dispatch; those are implementation concerns.

```go
var s Sender = &r
fmt.Printf("%T\n", s) // *main.Recorder in this example
// s.Reset()          // not available through Sender
```

`any` is an alias for `interface{}`: no required methods. It is not equivalent to Python's unchecked dynamic operation model; arbitrary methods still cannot be called on a variable of type `any`. Episode 22 explores assertions and switches.

### Nil trap

```go
type DeliveryError struct{}
func (*DeliveryError) Error() string { return "delivery failed" }

func badResult() error {
    var e *DeliveryError
    return e // non-nil interface containing a nil pointer
}
func goodResult() error { return nil }
```

A nil interface lacks a dynamic type and value. A typed nil pointer assigned to an interface supplies its dynamic type, so the interface compares unequal to nil. Invoking a method on a nil interface panics; a typed nil pointer can be dispatched to a pointer-receiver method, which may handle nil or panic if dereferenced. Return literal `nil` for successful error-interface results. See [Go FAQ: nil error](https://go.dev/doc/faq#nil_error) and [spec: variables](https://go.dev/ref/spec#Variables).

## Design trade-offs and Python comparison

Python duck typing permits use based on available behavior at runtime. Python `typing.Protocol` also expresses structural compatibility for static checkers without requiring a shared base class. Annotations are not enforced by the ordinary Python runtime. Go's checks are integral to compilation, and the static interface limits available operations. Both approaches support independent providers; neither proves behavioral correctness. See [Python typing documentation](https://docs.python.org/3/library/typing.html#nominal-vs-structural-subtyping).

**Common pattern, not a language requirement:** a consumer needing only sending should define `Sender` in its own package, while a provider exposes its concrete client. The provider does not need to import the consumer. Independent consumers may describe different subsets of the same provider's capabilities. Avoid defining large mirrored interfaces solely to mock every method. Prefer a concrete type when no useful abstraction boundary exists. Returning concrete types is a common default, not an absolute prohibition on interface returns; interface results can be intentional (e.g. hiding interchangeable implementations or representing errors).

Reuse an established contract when its semantics fit: `io.Writer` has `Write([]byte) (int, error)` and documented rules for partial writes and errors. `*bytes.Buffer` and `*os.File` satisfy it. A report function taking `io.Writer` works with both stdout and a buffer. This is not a claim that arbitrary writers provide the same performance, lifetime, or durability guarantees. See [io.Writer](https://pkg.go.dev/io#Writer), [Go Code Review Comments: Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces).

**Design judgment:** start with a concrete dependency unless a real role, standard contract, or useful substitution point is clear. A one-method interface is often enough; adding methods makes satisfaction more restrictive and may break existing implementations. An interface does not automatically make a system testable or fast. Prefer measurement to assumptions about dispatch and allocation.

## Optional practice (5–10 minutes)

Run `go run examples.go`. Add a `FailingSender` with a value receiver whose `Send` returns `errors.New("offline")`. Pass it to `notify` and check that the error is propagated. Then add an unrelated method to `FailingSender` and verify it still satisfies `Sender`. Finally uncomment `notify(r)` in the example and observe the compilation failure; restore it afterwards.

Suggested solution (add import `errors` and the following to the companion):

```go
type FailingSender struct{}
func (FailingSender) Send(string) error { return errors.New("offline") }
func (FailingSender) Reset() {}
// Inside main:
// if err := notify(FailingSender{}); err == nil || err.Error() != "offline" {
//     panic("expected offline error")
// }
```

This extension is illustrative and not separately executed. The baseline companion contains executable checks and expected output below.

## Verification and editorial review

Official references consulted 2026-12-01: Go specification (displayed language version go1.27), Go FAQ, Go Code Review Comments, standard library `io` documentation, Python `typing` documentation. The above links identify the relevant sections. No version-specific behavior is required for this episode beyond ordinary modern Go; the installed execution toolchain is Go 1.23.2 linux/amd64, older than the consulted specification. No claim is made of testing on Go 1.27.

Commands run: `gofmt -w examples.go`, `go run examples.go`, `go vet examples.go` (exit success). Baseline output:

```text
recorded: [report ready]
dynamic type: *main.Recorder
empty is nil: true
typed nil is nil: false
bad error is nil: false
good error is nil: true
label: original
buffer: report ready
report ready
```

Pronunciation: Go (like the English verb); nil (rhymes with will); interface (IN-ter-face); I/O (eye-oh); `io.Writer` (eye-oh writer); receiver (ree-SEE-ver). Narration uses spoken descriptions instead of punctuation or code.

Status: technically reviewed; script editorial review performed; audio rendering, timing measurement, and actual screen-free listening review not performed. Pilot feedback was not available in the attached starter archive, so this episode is not marked audio-approved. Technical notes consolidate the lesson and review into one Markdown file as requested; executable examples are supplied separately.
