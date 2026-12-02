{
  "title": "When Does Go Allocate on the Heap?",
  "weight": 24,
  "module": 6,
  "slug": "24-when-does-go-allocate-on-the-heap",
  "duration": "11:27",
  "duration_label": "11 minutes, 27 seconds"
}

**Track B / Module 6 — Type and Memory Model**  
**Curriculum outcome:** Understand escape analysis at a conceptual level without inventing deterministic stack/heap rules.  
**Prerequisites:** Value and pointer semantics, slices (21), interfaces (22), goroutines (18).  
**Promise:** Reason about lifetime requirements without mistaking compiler heuristics for language guarantees.

## Learning objectives

- Distinguish source-level scope, value semantics and storage lifetime.
- Explain why returning the address of a local variable is safe.
- Explain escape analysis as conservative compile-time data-flow analysis.
- Recognize why pointers, `new`, `make`, interfaces and closures do not imply fixed placement rules.
- Use compiler diagnostics and benchmarks to investigate allocation behavior.

## Technical model

| Classification | Explanation |
|---|---|
| Language guarantee | Returning the address of a local variable is valid; ordinary safe Go code can continue using it. Scope does not determine storage lifetime. |
| Implementation | The standard compiler analyzes references and their potential lifetimes. It uses stack or heap storage where appropriate, and can eliminate storage altogether. Goroutine stacks can grow. |
| Implementation | The compiler may reject stack placement for size or other implementation constraints, even without an obvious reference escape. Inlining can change the conclusion at a call site. |
| Common pattern | Use value or pointer semantics to express copying, identity and mutation. |
| Design judgment | Investigate allocation-heavy hot paths before changing clear APIs. |

Python comparison: Python names bind objects; returning an object preserves access to it. CPython uses reference counting supplemented by cyclic garbage collection, but Python does not mandate that memory-management strategy. Do not equate Python local names with Go stack slots or assume that every Python expression creates a new heap object.

### Important nuances

- A pointer itself is a value; its storage and the storage of its pointee are separate questions.
- A returned struct may contain references to shared storage. Returning a value is not a deep copy.
- Slice headers and backing arrays have distinct storage considerations. `make` is not a heap-placement directive.
- Interface conversions and closures may involve additional storage but do not necessarily allocate on the heap. Closure variables may be captured by value or reference as an implementation choice consistent with semantics.
- A pointer's validity does not imply synchronization or race freedom. The discussion excludes deliberately unsafe pointer manipulation.
- Heap allocation, object retention, garbage collection and memory returned to the operating system are distinct phenomena.

## Runnable demonstration

Save as `examples.go`.

```go
package main

var saved *int

func increment(p *int) { *p++ }
func local() int { n := 40; increment(&n); return n }
func pointer() *int { n := 42; return &n }
func main() { if local() != 41 || *pointer() != 42 { panic("bad result") }; saved = pointer(); if *saved != 42 { panic("bad saved value") }; println("OK") }
```

Run `gofmt -w examples.go`, then `go run -gcflags=-m examples.go`. The built-in `println` is used here solely for a minimal diagnostic example; prefer `fmt` for regular application output. The expression `*p++` increments the pointed-to integer, not the pointer.

### Actual verification

Executed using `go1.23.2 linux/amd64`:

```sh
go run -gcflags=-m /tmp/ep24.go
```

Selected output (source location prefixes omitted):

```text
can inline increment
can inline local
can inline pointer
inlining call to pointer
inlining call to pointer
p does not escape
moved to heap: n
moved to heap: n
OK
```

The two heap reports refer to the standalone `pointer` function and its inlined call used to assign `saved`. No such report appears for the inlined immediate dereference. This is evidence of this compiler's analysis, not a measured allocation count or a guarantee about future releases. The example executed successfully and checked both returned values and the retained pointer. The available toolchain is older than the current release; no newer toolchain was tested.

## Optional after-listening challenge (5–15 minutes)

Create a temporary Go module, save the following as `escape_test.go`, and run `go test -bench=. -benchmem -gcflags=-m`.

```go
package escape

import "testing"

var sinkInt int
var sinkPtr *int

func number() *int {
    n := 42
    return &n
}

func BenchmarkImmediate(b *testing.B) {
    for i := 0; i < b.N; i++ {
        sinkInt = *number()
    }
}

func BenchmarkRetained(b *testing.B) {
    for i := 0; i < b.N; i++ {
        sinkPtr = number()
    }
}
```

Prediction: the immediate case can avoid heap allocation; the retained case typically allocates per iteration. Compare the measured allocations per operation and bytes per operation. The global sinks make the results observable, but the retained pointer is overwritten on every iteration; this is not a benchmark of permanently growing live memory. Repeat with `-gcflags='-m -l'` to examine how disabling inlining changes the experiment. Do not generalize exact counts to production code or other compiler versions. This exercise is deliberately synthetic.

Actual benchmark verification on the same toolchain: `go test -bench=. -benchmem -benchtime=100ms` passed. Immediate: 0 B/op, 0 allocs/op; retained: 8 B/op, 1 alloc/op. These are measurements of this synthetic example only. The disabled-inlining variant was not run.

## Primary sources

Reviewed 1 December 2026:

- [Go FAQ — stack or heap allocation](https://go.dev/doc/faq#stack_or_heap): language-level independence from storage placement and compiler considerations.
- [Go garbage collector guide](https://go.dev/doc/gc-guide): implementation scope, stack/heap and allocation costs; the guide identifies its GC description as Go 1.19-era, so avoid version-sensitive collector claims.
- [Go compiler escape analysis source](https://go.dev/src/cmd/compile/internal/escape/escape.go): static data-flow analysis, lifetime invariants and interprocedural summaries. Implementation evidence, not a language contract.
- [Python data model](https://docs.python.org/3/reference/datamodel.html#objects-values-and-types): identity, references, reachability and CPython-specific reference counting.

## Editorial and audio review

- Two optional mental exercises: retained pointer prediction and parser API design.
- Screen-free narration: no code blocks, citations, links, visual references or producer instructions.
- Three closing takeaways and bridge to Episode 25 (garbage collection).
- Pronunciation: heap (heep), escape analysis (ordinary English), goroutine (go roo-teen), CPython (see Python), inlining (in-lining).
- Duration estimate: 1,807 words; approximately 12–14 minutes at 135–155 words/minute, allowing for brief natural pauses; actual audio not rendered or listened to.
- Status: technically reviewed against official sources and demonstration executed; listening approval pending.
- Deliverable decision: lesson and review content combined into these technical notes to satisfy the requested two-file format; executable example included inline.
