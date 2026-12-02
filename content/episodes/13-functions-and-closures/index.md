{
  "title": "How Do Functions and Closures Differ from Python?",
  "weight": 13,
  "module": 3,
  "slug": "13-functions-and-closures",
  "duration": "12:01",
  "duration_label": "12 minutes, 1 seconds"
}

**Go by Ear · Track A · Module 3: Behavior Without Classes**  
**Prerequisites:** Episodes 04–09 (types, values, errors and nil), 10–12 (methods, interfaces and composition).  
**Narration:** 1,949 words; approximately 12.6–13.4 minutes at 145–155 words per minute, before extra pauses.  
**Learning promise:** Transfer useful Python functional techniques to Go without importing unnecessary abstraction.

## Learning objectives

- Distinguish multiple Go results from Python tuple packing and unpacking.
- Pass, store and return statically typed function values.
- Predict closure behavior, including shared variables and per-iteration capture.
- Choose explicit loops or higher-order abstractions based on clarity, reuse and error handling.

## Technical model

### Multiple results

**Language guarantee:** a function signature describes its result types independently. Go has no general tuple value corresponding to a multi-result call.

```go
n, err := strconv.Atoi("42")
if err != nil {
    return err // in a function returning error
}
fmt.Println(n)
```

Python's `return n, err` instead constructs a tuple; explicit error returns are possible in both languages, but Python's `int()` ordinarily raises `ValueError` for invalid text. In Go, an ignored error is not automatically raised. Assign results individually, discard with `_`, or forward them in a matching return statement. A special call form such as `fmt.Println(strconv.Atoi("42"))` can also pass the results directly as the entire argument list when types and arity permit. `pair := strconv.Atoi("42")` does not compile. Use a struct when several fields form a cohesive value. Named result parameters are available, but unnecessary bare returns can hurt readability. Never assume a non-nil error means the other results are always zero or unusable; consult the particular API contract.

### Function values and closures

**Language guarantees:** function values can be assigned, passed, and returned. Their types encode parameter/result types and variadic status; parameter names do not affect type identity. A nil function value panics if invoked. Function values cannot be compared to one another (comparison with `nil` is permitted). A function literal may contain statements, unlike a Python lambda. Python nested `def` provides comparable expressiveness. Generic functions must be instantiated before becoming ordinary function values (inference may accomplish this); function literals cannot declare their own type parameters.

A closure captures access to variables, not necessarily immutable snapshots. A factory call creates its own parameter/local variables; copied function values can share captured state. Copying a slice or pointer into a factory does not deep-copy referenced data. Python can rebind an enclosing function variable using `nonlocal`; Go needs no analogous declaration when assigning to an existing variable (a new short declaration can shadow it). Concurrent unsynchronized mutation is not safe.

**Implementation detail:** the compiler/runtime preserve reachable captured variables. Heap versus stack placement and inlining are implementation decisions, not promised by the closure syntax. Do not infer allocation or speed without measurement.

### Loop capture: version-sensitive guarantee

Go 1.22 and later language semantics give each iteration its own variables when declared by the loop (`:=` in a range clause, or variables declared in a three-clause for initializer). Assignment to an already declared variable (`=`) does not do that. The package language version, normally determined by the module's `go` directive, matters; older modules may retain old semantics even with a newer toolchain. Python loop closures generally resolve the same variable later; default-argument binding or a factory can preserve the intended iteration value.

### Explicit loops or abstractions?

**Common pattern / editorial recommendation:** start with a loop when filtering, error handling, early exits and accumulation belong to the same operation. Pass a function when the policy changes but the mechanism is stable. For example, `slices.SortFunc` sorts in place using a comparator returning negative, zero or positive; the comparator must define a strict weak ordering. Unlike Python's `sorted(..., key=...)`, which returns a new list and computes a key per element, the Go comparator receives two elements. `slices.SortFunc` is not guaranteed stable; use `slices.SortStableFunc` when necessary. These APIs are available from Go 1.21. Go has no comprehension syntax or built-in universal collection map/filter, but generic helpers and Go 1.23 range-over-function iterators offer useful alternatives. No performance guarantee follows from choosing a loop or callback.

## Runnable examples

Save the following as `examples.go`. Run in a module declaring `go 1.23` or later, e.g. `go mod init example.com/episode13`, `go mod edit -go=1.23`, then `go run .`.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

func counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func above(minimum int) func(int) bool {
	return func(n int) bool { return n > minimum }
}

func filter(values []int, keep func(int) bool) []int {
	var result []int
	for _, n := range values {
		if keep(n) {
			result = append(result, n)
		}
	}
	return result
}

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println("parse:", n, err == nil)
	_, err = strconv.Atoi("bad")
	fmt.Println("invalid:", err != nil)
	a := counter()
	b := counter()
	alias := a
	fmt.Println("counters:", a(), a(), b(), alias())
	limit := 10
	keep := func(n int) bool { return n > limit }
	fmt.Println("before:", keep(15))
	limit = 20
	fmt.Println("after:", keep(15))
	var fresh, reused []func() int
	for _, n := range []int{1, 2, 3} {
		fresh = append(fresh, func() int { return n })
	}
	var n2 int
	for _, n2 = range []int{1, 2, 3} {
		reused = append(reused, func() int { return n2 })
	}
	fmt.Println("fresh:", fresh[0](), fresh[1](), fresh[2]())
	fmt.Println("reused:", reused[0](), reused[1](), reused[2]())
	fmt.Println("filter:", filter([]int{5, 15, 25}, above(10)))
	type record struct {
		Name string
		Size int
	}
	records := []record{{"large", 20}, {"small", 5}}
	slices.SortFunc(records, func(a, b record) int { return cmp.Compare(a.Size, b.Size) })
	fmt.Println("sort:", records)
}
```

Observed output:

```text
parse: 42 true
invalid: true
counters: 1 2 1 3
before: true
after: false
fresh: 1 2 3
reused: 3 3 3
filter: [15 25]
sort: [{small 5} {large 20}]
```

The `filter` function preserves order, returns a nil slice when no records pass, and does not mutate the input. Its callback is assumed non-nil. The `sort` example deliberately uses `cmp.Compare` rather than subtracting integers, which could overflow. The factory `above` copies an integer parameter, giving a stable threshold independent of the caller's variable. The two counter calls create independent state; the alias shares the first counter's state.

## Optional after-listening challenge (5–10 minutes)

Write a `between(low, high int) func(int) bool` factory, then reuse `filter` to keep values inclusively within a range. Test `[5, 10, 15, 20, 25]` with bounds 10 and 20; expect `[10, 15, 20]`. Check that changing the caller's integer bound after constructing the predicate does not change its behavior. Hint: use the parameters directly inside the returned function.

Suggested solution (add to the example program):

```go
func between(low, high int) func(int) bool {
    return func(n int) bool { return n >= low && n <= high }
}
```

Inside `main`:

```go
low := 10
p := between(low, 20)
low = 30
fmt.Println(filter([]int{5, 10, 15, 20, 25}, p))
// Expected: [10 15 20]
```

## Sources and verification

Official documentation consulted on 2026-12-01:

- [Go specification: function types](https://go.dev/ref/spec#Function_types), [function literals](https://go.dev/ref/spec#Function_literals), [calls](https://go.dev/ref/spec#Calls), [return statements](https://go.dev/ref/spec#Return_statements), [for statements](https://go.dev/ref/spec#For_statements): function contracts, closure scope, results and iteration semantics.
- [Go team: Fixing For Loops in Go 1.22](https://go.dev/blog/loopvar-preview): migration and per-module language version.
- [Go standard library: strconv.Atoi](https://pkg.go.dev/strconv#Atoi), [slices.SortFunc](https://pkg.go.dev/slices#SortFunc): concrete API examples.
- [Python language reference: return](https://docs.python.org/3/reference/simple_stmts.html#the-return-statement), [Python FAQ: loop lambdas](https://docs.python.org/3/faq/programming.html#why-do-lambdas-defined-in-a-loop-with-different-values-all-return-the-same-result): tuple returns and late lookup.

## Review and production notes

- **Technical:** main example formatted with `gofmt` and executed with `GOTOOLCHAIN=local go run .` using Go 1.23.2 linux/amd64, module language version 1.23. Output reproduced above. This is older than the current spec consulted; no claim of testing on Go 1.27. Challenge solution checked separately if noted below. No allocation benchmarks performed.
- **Audio:** plain paragraphs; two optional mental exercises with answers; no code, URLs, screen references or producer instructions. Pronounce `nil` as “nil”, `func` as “funk” if needed, `Boolean` as “BOO-lee-un”, `goroutine` as “go routine”, and Go 1.22 as “Go one point twenty-two”.
- **Editorial:** covers all four curriculum outcomes; compares Python without treating functional style as inferior; connects errors, value semantics and packages. Main three takeaways are multiple results, shared captured variables, and purposeful abstraction.
- **Status:** technically reviewed; written audio QA only. No rendered audio or actual listening test. Pilot listening feedback was not available in this task.
- **Deliverable decision:** technical lesson and review combined in this file to satisfy the requested two Markdown files; standalone runnable example also provided for the project layout.
