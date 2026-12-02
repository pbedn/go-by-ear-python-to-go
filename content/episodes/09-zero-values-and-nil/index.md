{
  "title": "How Do Zero Values and Nil Shape Go APIs?",
  "weight": 9,
  "module": 2,
  "slug": "09-zero-values-and-nil",
  "duration": "13:27",
  "duration_label": "13 minutes, 27 seconds"
}

**Go by Ear · Track A · Module 2: Values and Data**  
**Prerequisites:** Episodes 03–08, particularly assignment, pointers, slices, maps and error returns.  
**Duration:** Approximately 14–15 minutes at 150–160 words per minute, including brief reflective beats (2,184 words). Actual duration depends on delivery.

## Learning promise

Predict the behavior of zero-valued Go variables and design APIs that make initial state and absence explicit.

**Curriculum outcome:** Differentiate zero values, nil slices, nil maps, nil pointers, and nil interfaces; recognize common traps.

By the end, the learner should be able to:

- Explain default initialization, including recursive initialization of struct fields.
- Predict which operations work on nil slices, maps and pointers.
- Distinguish an absent value from a present zero value and a typed nil from a nil interface.
- Choose between a useful zero value, lazy initialization and a constructor.

## Technical teaching notes

### 1. Initialization and absence

**Language guarantee:** A declaration without an initializer produces the type's zero value. Numeric values begin at zero, booleans at false, strings empty, and nil-capable types at nil. Arrays and structs are initialized recursively. Nil applies to pointers, slices, maps, channels, function values and interfaces; it is not assignable to ordinary numeric or string types. `nil` is a predeclared identifier, not a universal object. `var x = nil` cannot infer a type. [1]

**Python bridge:** Python names must be bound before they can be read; `None` is a singleton, not an automatic default for every variable. Python permits truth testing of empty containers, zero and `None`; Go conditions require Boolean expressions. Python can explicitly distinguish `None` from empty collections. [1, 5, 6]

### 2. Operation matrix

| Zero-valued type | Operations that work | Important limitation |
|---|---|---|
| `int`, `bool`, `string` | Ordinary operations for the type | Zero may be invalid in the application domain |
| `[]T` | `len`, `cap`, `range`, `append`, `copy` | No valid element index; retain append's result |
| `map[K]V` | `len`, `range`, lookup, `delete`, `clear` | Insertion, including `m[k]++`, panics |
| `*T` | Comparison with nil; assignment | Dereference panics |
| interface | Comparison with nil | Calling a method on a genuinely nil interface panics |
| channel | Nil comparison; `len` and `cap` | Sends/receives block indefinitely; close panics |
| function | Nil comparison | Calling it panics |

**Language guarantees:** [1]. Nil and non-nil empty slices/maps are distinguishable; neither slice nor map values are generally comparable to each other. A missing map key returns the element type's zero value; use the two-result lookup when presence matters. A nil map is not equivalent to a writable empty map.

### 3. Typed nil and errors

```go
var p *ValidationError
var err error = p
fmt.Println(p == nil, err == nil) // true false
```

**Language guarantee:** The interface retains the dynamic pointer type, even though its contained value is nil. A nil interface has neither dynamic type nor dynamic value. [1, 3]

**Common pattern:** Return `nil` directly from the success branch of a function returning `error`. Avoid returning a nil concrete pointer converted to `error`.

**Nuance:** A method with a pointer receiver may intentionally handle a nil receiver. Calling through an interface containing a nil pointer can dispatch to such a method; it need not panic. This differs from calling through a genuinely nil interface. The type/value description is conceptual, not a guarantee of a particular runtime memory layout. Comparing two interface values can also panic if their identical dynamic type is not comparable; comparing an interface with nil does not have that problem. [1, 3]

### 4. API design

**Documented library contracts:** A zero `bytes.Buffer` is ready to accept writes; a zero `sync.Mutex` starts unlocked and must not be copied after first use. These are type-specific contracts, not automatic guarantees for all structs. [2, 4]

**Common pattern:** A struct containing a map can initialize it on its first mutation. Use a pointer receiver to retain the new map in the original struct. Concurrent access requires synchronization; neither lazy initialization nor eagerly allocating a map establishes thread safety.

**Design judgment:** Prefer a useful zero value where an empty initial state has clear semantics. Use a constructor when required configuration, validation or resource acquisition matters. A constructor is an ordinary Go function, not a language-enforced initialization hook. `new(T)` yields a pointer to a zero-valued T; `make` initializes slices, maps or channels and returns a value of that type. Neither calls a user-defined constructor. [1, 2]

For optional numeric settings, use a pointer or a separate presence flag if zero and omission mean different things. Do not add optionality solely out of habit. Document whether nil and empty collections are interchangeable in your public contract.

## Runnable companion example

Save the following as `examples.go` and run `go run examples.go`. The panic-catching helper exists only to demonstrate expected failures without terminating the demonstration; it is not an ordinary error-handling pattern.

```go
package main

import (
	"bytes"
	"fmt"
	"sync"
)

type ValidationError struct{}

func (*ValidationError) Error() string { return "invalid configuration" }
func bad() error                       { var p *ValidationError; return p }
func good() error                      { return nil }

type Counter struct{ counts map[string]int }

func (c *Counter) Add(word string) {
	if c.counts == nil {
		c.counts = make(map[string]int)
	}
	c.counts[word]++
}
func (c *Counter) Count(word string) int { return c.counts[word] }
func panics(f func()) (yes bool)         { defer func() { yes = recover() != nil }(); f(); return }
func main() {
	var s []string
	fmt.Println("slice:", s == nil, len(s), cap(s))
	s = append(s, "log")
	fmt.Println(s)
	var m map[string]int
	v, ok := m["error"]
	delete(m, "error")
	fmt.Println("map:", v, ok, panics(func() { m["error"]++ }))
	var p *int
	z := 0
	fmt.Println("pointer:", p == nil, *(&z), panics(func() { _ = *p }))
	fmt.Println("error:", bad() == nil, good() == nil)
	var b bytes.Buffer
	b.WriteString("report")
	var mu sync.Mutex
	mu.Lock()
	mu.Unlock()
	fmt.Println(b.String())
	var c Counter
	fmt.Println(c.Count("go"))
	c.Add("go")
	c.Add("go")
	fmt.Println(c.Count("go"))
}
```

### Observed output

```text
slice: true 0 0
[log]
map: 0 false true
pointer: true 0 true
error: false true
report
0
2
```

## Optional after-listening practice (5–10 minutes)

Extend the counter in the example with a `Lookup(word string) (int, bool)` method. Check that the zero counter returns `(0, false)` for a missing word, that adding a word twice returns `(2, true)`, and that looking up another word still returns `(0, false)`.

Hint: the two-result map lookup works even before initialization.

Suggested solution (exercise extension, not executed):

```go
func (c *Counter) Lookup(word string) (int, bool) {
    n, ok := c.counts[word]
    return n, ok
}
```

## Sources and verification

Official references consulted 2026-12-01:

1. Go Language Specification — [zero value](https://go.dev/ref/spec#The_zero_value), [index expressions](https://go.dev/ref/spec#Index_expressions), [slice types](https://go.dev/ref/spec#Slice_types), [map types](https://go.dev/ref/spec#Map_types), [comparison operators](https://go.dev/ref/spec#Comparison_operators), [allocation](https://go.dev/ref/spec#Allocation), [making slices, maps and channels](https://go.dev/ref/spec#Making_slices_maps_and_channels), [append and copy](https://go.dev/ref/spec#Appending_and_copying_slices).
2. [Effective Go — allocation and constructors](https://go.dev/doc/effective_go#allocation). Design guidance, not a normative specification.
3. [Go FAQ — Why is my nil error value not equal to nil?](https://go.dev/doc/faq#nil_error).
4. Standard library documentation: [bytes.Buffer](https://pkg.go.dev/bytes#Buffer), [sync.Mutex](https://pkg.go.dev/sync#Mutex).
5. [Python documentation — truth value testing](https://docs.python.org/3/library/stdtypes.html#truth-value-testing).
6. [Python execution model — naming and binding](https://docs.python.org/3/reference/executionmodel.html#naming-and-binding) (additional reference; not separately retrieved during this review).

## Editorial and technical review

- **Status:** Technically reviewed; audio approval pending.
- **Execution:** `gofmt -w /tmp/ep09.go` followed by `go run /tmp/ep09.go`, using Go 1.23.2 linux/amd64, exited successfully with the output above. This older locally available toolchain verifies the demonstrated longstanding semantics, not compatibility with every current Go release. No benchmarks or current-toolchain test claimed.
- **Coverage:** All five requested zero/nil categories covered. Channels and function values are briefly introduced, with detail deferred. Two answered listening exercises address prediction and API design.
- **Audio QA:** Text reviewed for screen independence, natural spoken identifiers and optional mental exercises. Estimated 14–15 minutes at the specified delivery rate; slower narration may exceed 15 minutes. No audio sample was generated or listened to.
- **Pronunciation:** nil rhymes with hill; mutex is MYOO-teks; goroutine is GO-roo-teen; API is spoken letter by letter; Boolean is BOO-lee-un.
- **Three takeaways:** Zero initialization is a guarantee, usefulness is a design choice; nil behavior depends on type; a typed nil inside an interface does not make the interface nil.
- **Forward connection:** Episode 10, methods and structs; deeper interface treatment in Episodes 11 and 22.
- **Packaging decision:** The requested two-file format consolidates lesson notes, runnable example and review into this companion Markdown file. No separate audio or Go source file is delivered.
