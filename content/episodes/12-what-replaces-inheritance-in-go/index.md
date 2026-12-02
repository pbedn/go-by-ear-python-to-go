{
  "title": "What Replaces Inheritance in Go?",
  "weight": 12,
  "module": 3,
  "slug": "12-what-replaces-inheritance-in-go",
  "duration": "12:30",
  "duration_label": "12 minutes, 30 seconds"
}

**Track A · Module 3 — Behavior Without Classes**  
**Prerequisites:** Episodes 10 (structs and methods), 11 (interfaces), 06–09 (value/pointer and nil concepts as relevant).  
**Target:** 10–15 minutes; script approximately 1,970 words, about 13–15 minutes at 140–150 words/minute plus short reflective beats. Actual duration requires listening to rendered audio.

## Learning promise

Design reusable behavior without subclass hierarchies, and predict what embedding does and does not provide.

### Learning objectives

- Explain composition using named fields and delegation.
- Explain embedded fields and method promotion.
- Predict receiver behavior, shadowing, ambiguity, and pointer-method satisfaction.
- Choose between named fields, embedding, and small interfaces based on the desired public contract.

## 1. Composition is the design; embedding is an optional language mechanism

**Language guarantee:** a struct may contain concrete values, pointers, and interface values. A named field does not promote its methods. Go has no class subclassing mechanism. Concrete embedding creates no implicit conversion from an outer struct to its component type.

**Common pattern:** use an interface at the consumer boundary when interchangeable implementations are useful; otherwise a concrete dependency may be simpler. A named private field and explicit methods let the outer type control its API.

```go
type Sender interface {
    Send(string) error
}

type Notifier struct {
    sender Sender
}

func (n Notifier) Notify(msg string) error {
    return n.sender.Send("notice: " + msg)
}
```

A production constructor could require a valid sender; this minimal example assumes a properly initialized dependency. A nil interface or an interface containing a typed nil may require different handling, as discussed in the earlier nil lesson. A retrying sender can wrap another sender, but retries need appropriate error classification, limits and idempotency considerations.

**Python comparison:** Python supports the same composition pattern, via ordinary attributes, duck typing or protocols. Its class mechanism additionally enables implementation reuse and dynamic method lookup on the subclass instance. Go separates these concerns; it does not eliminate polymorphism.

## 2. Embedded fields and promoted methods

```go
type Counter struct{ N int }
func (c *Counter) Increment() { c.N++ }
func (c Counter) Count() int { return c.N }

type JobStats struct{ Counter }
```

For an addressable variable `stats`, `stats.Increment()` refers to the embedded counter's method; `stats.Counter.Increment()` makes that relationship explicit. `stats.N` is also a promoted selector. In a composite literal, initialize the field by its actual name: `JobStats{Counter: Counter{N: 3}}`, not `JobStats{N: 3}`.

**Language guarantee:** embedding is still a field declaration. A struct containing `Counter` cannot be passed to a parameter of concrete type `Counter` merely because of embedding. It may satisfy a suitable interface if its method set includes the required methods.

### Method sets (assuming no shadowing or ambiguity)

| Embedded field in S | Method set of S | Method set of *S |
|---|---|---|
| `T` | promoted value-receiver methods | promoted value- and pointer-receiver methods |
| `*T` | promoted value- and pointer-receiver methods | promoted value- and pointer-receiver methods |

An addressable variable of type `S` can call a pointer-receiver method through implicit address-taking even if the value type does not implement an interface requiring it. Interface satisfaction uses the method set, not whether a particular expression is addressable.

Embedding `*T` permits sharing the referenced component and leaves a nil pointer in the zero value. A call may panic if it requires dereferencing that pointer; pointer-receiver methods can deliberately handle nil. Embedding `T` follows ordinary struct value-copy semantics, including shallow copying of reference-bearing fields. Do not copy a component that forbids copying after use.

## 3. The inheritance trap

```go
type Report struct{}
func (Report) Title() string { return "plain" }
func (r Report) Render() string { return "Report: " + r.Title() }

type SalesReport struct{ Report }
func (SalesReport) Title() string { return "sales" }
```

`SalesReport{}.Title()` returns `sales`; `SalesReport{}.Render()` returns `Report: plain`. The receiver of the promoted Render is the embedded Report. The outer Title hides the promoted Title selector, not the method called within Report.Render.

Compare Python:

```python
class Report:
    def title(self):
        return "plain"

    def render(self):
        return "Report: " + self.title()

class SalesReport(Report):
    def title(self):
        return "sales"

assert SalesReport().render() == "Report: sales"
```

Normal Python method lookup on `self` uses the subclass instance. Go supports dynamic dispatch through interface values, but embedding a concrete component does not install subclass-style overrides. For the report, a function taking a title string may be all that is needed; a function or interface dependency is another option when behavior genuinely varies.

### Collisions

```go
type A struct{}
func (A) Reset() string { return "A" }
type B struct{}
func (B) Reset() string { return "B" }
type Both struct{ A; B }
```

`Both{}.A.Reset()` and `Both{}.B.Reset()` work. The declaration of Both itself is valid, but `Both{}.Reset()` is ambiguous and rejected. A method declared directly on Both can resolve the ambiguity explicitly. Unlike Python's multiple inheritance, declaration order is not a tie breaker for equally shallow Go selectors.

## 4. Standard library example: bufio.ReadWriter

The documented type embeds `*bufio.Reader` and `*bufio.Writer`. It combines buffered reading and writing and satisfies `io.ReadWriter`. Initialize with `bufio.NewReadWriter` and the appropriate reader/writer. Flush buffered output explicitly when required, handling errors. The runnable companion uses separate in-memory input and output and checks the round trip.

```go
var out bytes.Buffer
rw := bufio.NewReadWriter(
    bufio.NewReader(strings.NewReader("hello")),
    bufio.NewWriter(&out),
)
var _ io.ReadWriter = rw
```

**Design judgment:** embedding makes sense where the exposed capabilities of the components are genuinely part of the outer type. A private named field is often preferable for an audit log's buffer; promoting operations such as Reset could undermine the intended contract. Embedding is not a security boundary, and private fields alone are insufficient if methods return aliases to mutable storage.

**Trade-offs:** explicit forwarding adds code but limits coupling to a component's API; promotion reduces boilerplate but may expose methods unintentionally, and changes to embedded types may affect the outer API or produce new name collisions. Neither approach automatically improves performance or guarantees good architecture. No implementation-specific allocation or speed claim is made in this lesson.

## 5. Optional hands-on practice (5–10 minutes)

Run the companion program, then replace the report's implicit customization with an explicit rendering function that accepts a title. Expected output for a sales report: `Report: sales`.

Suggested solution (add to the companion and call from main):

```go
func render(title string) string { return "Report: " + title }
// In main:
// check(render(SalesReport{}.Title()) == "Report: sales")
```

Next, change the call to `Both{}.Reset()` and observe a compile-time error. Restore the explicit component selectors. Finally, try assigning `ValueCounter{}` directly to `Incrementer`; contrast with `&ValueCounter{}`. These negative experiments are intentionally not part of the successful runnable file.

## 6. Sources and verification

Official references consulted December 1, 2026:

- [Go specification — Struct types](https://go.dev/ref/spec#Struct_types): embedded fields, promotion and method sets.
- [Go specification — Selectors](https://go.dev/ref/spec#Selectors): shallowest-depth lookup and ambiguity.
- [Go specification — Method sets](https://go.dev/ref/spec#Method_sets) and [Calls](https://go.dev/ref/spec#Calls): interface-relevant method sets and addressable receivers.
- [Effective Go — Embedding](https://go.dev/doc/effective_go#embedding): receiver distinction and standard library example. This is older guidance, used here for stable core semantics rather than current tooling advice.
- [bufio.ReadWriter API](https://pkg.go.dev/bufio#ReadWriter): actual embedded types and interface contract.
- [Python tutorial — Inheritance](https://docs.python.org/3/tutorial/classes.html#inheritance): overriding and method lookup on subclass instances.

The local Go toolchain is **go1.23.2 linux/amd64**, older than the current online specification. The examples use longstanding language features, not new release-specific functionality. See execution results below. No claims are made about testing on the newest Go release.

## 7. Review and production QA

**Technical:** reviewed against the sources above. Companion includes runtime checks for receiver behavior, interface satisfaction, pointer embedding, explicit selectors, delegation and buffered I/O.

**Audio:** narration has only spoken paragraphs, no code, URLs, citations or visual instructions. Two optional, fully answered mental exercises; the opening report puzzle is resolved in the first exercise. Three closing takeaways and a forward connection to package design. Estimated duration only; no audio rendered or listened to.

**Editorial:** Python inheritance is treated as useful for appropriate designs; named fields and embedding both have costs. Main examples are deliberately small and not production-ready services. Technical notes combine the curriculum's lesson and review documents to meet the requested two-Markdown-file format; the Go file is an additional optional companion.

**Pronunciation:** `bufio` — “buff eye oh”; `nil` — rhymes with “will”; `API` — individual letters; `ReadWriter` — “read writer.” Check the chosen TTS voice for identifiers and pause lengths.

**Status:** technically reviewed; listening review and final audio approval pending.

### Execution record

`gofmt -w examples.go` and `go run examples.go` succeeded. Output:

```text
sales Report: plain
value implements Incrementer: false ; pointer embedding count: 1
A B
notice: ready
hello
```

The Python inheritance example was executed with an equivalent assertion. Negative Go compiler checks were performed by adding a temporary file containing one invalid declaration at a time; see the verified results below.

| Invalid declaration (tested separately with `go build examples.go negative.go`) | Observed compiler rejection |
|---|---|
| `var _ Incrementer = ValueCounter{}` | Increment has pointer receiver |
| `var _ = Both{}.Reset()` | ambiguous selector |
| `var _ Counter = ValueCounter{}` | cannot use ValueCounter as Counter |

Python version: 3.13.5. Observed result: `Report: sales`.
