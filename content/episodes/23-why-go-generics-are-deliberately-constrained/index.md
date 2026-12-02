{
  "title": "Why Are Go Generics Deliberately Constrained?",
  "weight": 23,
  "module": 6,
  "slug": "23-why-go-generics-are-deliberately-constrained",
  "duration": "12:45",
  "duration_label": "12 minutes, 45 seconds"
}

**Track B · Module 6 — Type and Memory Model**  
**Target:** 10–15 minutes. **Recommended prerequisites:** Episodes 21 (slices), 22 (interfaces), and earlier lessons on concrete types and functions.  
**Curriculum outcome:** Understand type parameters, constraints, and when interfaces or concrete types are more suitable.

## Learning objectives

- Explain type parameters, instantiation, and inference.
- Explain constraints as interfaces defining permissible types and available operations.
- Distinguish exact type terms from underlying-type terms and recognize limitations of `any` and `comparable`.
- Choose concrete types, ordinary interfaces, or generics based on the actual variation in the problem.

## Mental model and Python comparison

Python's dynamic dispatch permits an unannotated function to attempt operations on its arguments at runtime. Python's `TypeVar`, generic annotations, and `Protocol` can express static type relationships and structural behavior; annotations by themselves generally do not enforce types during execution. Go checks generic declarations and their uses during compilation. Generic type parameters are not variables storing arbitrary runtime objects.

```python
from collections.abc import Sequence
from typing import TypeVar

T = TypeVar("T")

def first(values: Sequence[T]) -> T:
    return values[0]
```

This Python illustration raises `IndexError` for an empty ordinary list; the Go example intentionally uses a different, explicit success contract. Python could also implement that contract. The example is illustrative, not executed.

## Runnable Go examples

Save the following as `examples.go`, then run `go run examples.go`. The code below is the exact formatted program executed during preparation.

```go
package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

type Score int
type Count int
type Number interface{ ~int | ~float64 }

func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}
func First[T any](values []T) (T, bool) {
	if len(values) == 0 {
		var zero T
		return zero, false
	}
	return values[0], true
}
func ReadText(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	return string(b), err
}
func Equal[T comparable](a, b T) bool { return a == b }
func main() {
	fmt.Printf("%T %v\n", Sum([]Score{2, 3}), Sum([]Score{2, 3}))
	fmt.Println(Sum([]float64{1.5, 2.5}))
	fmt.Println(First([]string{"go", "python"}))
	fmt.Println(First([]int{}))
	fmt.Println(slices.Contains([]Score{2, 3}, Score(3)))
	fmt.Println(ReadText(strings.NewReader("hello")))
	fmt.Println(Equal(Count(3), Count(3)))
}
```

Observed output:

```text
main.Score 5
4
go true
0 false
true
hello <nil>
true
```

### Language guarantees

- `First[T any]` accepts slices of arbitrary element types and returns the inferred element type. A zero value of T plus `false` signals an empty slice without conflating absence with a legitimate zero value.
- `Sum[T Number]` uses an interface containing a union of underlying-type terms. `~int` permits `int` and defined types whose underlying type is `int`, such as `Score`; `int` alone would exclude `Score`. The example's constraint is intentionally narrow, not a comprehensive numerical abstraction.
- A union joins alternatives; separate interface elements intersect their requirements. A method requirement can further narrow a type set. Operations on a parameter must satisfy the language's rules for the constraint; merely supporting an operator does not automatically grant membership in a specified union.
- Constraints such as `Number` and `comparable` are non-basic interfaces and cannot be used as ordinary variable types. Method-only interfaces like `io.Reader` can be used both as value types and as constraints.
- `any` is an alias for the empty interface. A parameter constrained by `any` is not identical to an ordinary value of interface type `any`. `[]string` is not assignable to `[]any` merely because each string can be assigned to `any`.
- Inference can determine type arguments from function arguments in many cases, but it does not always succeed. `First[string](...)` is an explicit instantiation.

### Subtleties and limitations

`comparable` permits equality and inequality for type parameters. Since Go 1.20, constraint satisfaction has a special allowance for comparable types that are not strictly comparable, including ordinary interface types. Consequently `Equal[any]([]int{1}, []int{1})` compiles but panics when equality compares the two interface values holding slices. This is not a guarantee of total, meaningful, or panic-free equality. Maps and slices themselves cannot be passed directly as type arguments to `Equal`.

A constraint does not encode domain semantics: integer overflow, floating-point rounding, and mixing units are still design concerns. A generic numeric operation is not automatically suitable for money. The sum preserves `Score` but does not validate the business meaning of adding scores.

The language supports generic functions and types, and generic interfaces. The lesson avoids version-specific restrictions on generic methods, which changed in Go 1.27. See the current specification and the official Generic Methods article for that topic. The examples deliberately use features available in Go 1.23.2.

### Practical decision guide (design judgment)

| Actual requirement | Starting point |
|---|---|
| One domain type and algorithm | Concrete function or type |
| Call the same behavior on different implementations | Ordinary small interface |
| Preserve a type relationship across identical algorithms or data structures | Type parameters |
| Vary a policy such as equality or ordering | Function argument, potentially alongside generics |

`ReadText` demonstrates a behavior-only interface. A generic alternative is possible but unnecessary for this contract. The example reads all bytes to keep the abstraction focused; for large or unbounded input use streaming or enforce appropriate limits. `slices.Contains` illustrates standard-library reuse instead of writing another generic helper. For policy-specific equality, see `slices.ContainsFunc` or `slices.IndexFunc`.

**Implementation detail:** Go compilers may choose how to generate and share machine code for different instantiations. Neither a speed advantage over interfaces nor a particular allocation strategy is guaranteed by the language. Benchmark representative workloads with the actual compiler before making performance claims.

## Optional after-listening challenge (5–10 minutes)

Write `ContainsFunc` that accepts a slice, a target of the same element type, and an equality function. Use it with customer records that contain a slice of addresses (making the record itself non-comparable). Compare only IDs. Expect true for a matching ID with different addresses, and false for a missing ID or empty slice.

Suggested solution (standalone program):

```go
package main

import "fmt"

type Customer struct {
    ID int
    Addresses []string
}

func ContainsFunc[T any](items []T, target T, equal func(T, T) bool) bool {
    for _, item := range items {
        if equal(item, target) {
            return true
        }
    }
    return false
}

func main() {
    items := []Customer{{ID: 1, Addresses: []string{"A"}}}
    byID := func(a, b Customer) bool { return a.ID == b.ID }
    fmt.Println(ContainsFunc(items, Customer{ID: 1, Addresses: []string{"B"}}, byID))
    fmt.Println(ContainsFunc(items, Customer{ID: 2}, byID))
    fmt.Println(ContainsFunc([]Customer{}, Customer{ID: 1}, byID))
}
```

Expected output: `true`, `false`, `false` on separate lines. In production, consider `slices.ContainsFunc(items, func(c Customer) bool { return c.ID == target.ID })` instead.

## Official sources

Checked 2026-12-01. The curriculum and guidelines determine the learning objectives; the external references support technical explanations.

- [Go specification — type parameter declarations](https://go.dev/ref/spec#Type_parameter_declarations), [interface types](https://go.dev/ref/spec#Interface_types), [instantiations](https://go.dev/ref/spec#Instantiations), [comparison operators](https://go.dev/ref/spec#Comparison_operators): normative rules.
- [Go tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics): examples of constraints and inference.
- [Go Blog: An Introduction To Generics](https://go.dev/blog/intro-generics): conceptual background.
- [Go Blog: When To Use Generics](https://go.dev/blog/when-generics): design advice, including avoiding unnecessary generic replacements for interfaces.
- [Go Blog: All your comparable types](https://go.dev/blog/comparable): the constraint satisfaction exception.
- [Go FAQ](https://go.dev/doc/faq): compiler strategy and design background.
- [Go Blog: Generic Methods](https://go.dev/blog/generic-methods): version-sensitive context; not required for narration.
- [Python typing documentation](https://docs.python.org/3/library/typing.html): generic annotations, type variables, protocols and runtime limitations.
- Standard-library APIs: `io.Reader`, `io.ReadAll`, `slices.Contains`, `slices.ContainsFunc` (used or discussed here; the main example verifies availability of the APIs it calls in the installed compiler).

## Review and production notes

- **Technical status:** Official documentation researched; main example compiled and executed on `go1.23.2 linux/amd64` with `go run examples.go`. Current documentation includes later language versions; no claim that the latest compiler was tested. The challenge and negative examples are separately checked below where indicated.
- **Editorial status:** Two optional mental exercises with answers; three closing takeaways; connection to Episode 24 (escape analysis). Python comparison distinguishes optional static checking from runtime behavior. The curriculum title is preserved.
- **Audio status:** Written for screen-free listening, with no citations, code fences, headings, or stage directions in the narration. No TTS rendering or listening test was performed. Estimated duration: about 13–15 minutes at 140–155 words/minute, allowing for natural pauses.
- **Pronunciation:** `io.Reader` → “I O Reader”; `any` → “any”; `T` → letter “tee”; `~` → “tilde”; `float64` → “float sixty-four”; `nil` → “nil”.
- **Packaging:** Technical lesson, source references, practice and review are combined in this file, in accordance with the requested two Markdown deliverables. The complete runnable example is embedded instead of requiring a third download.

**Additional execution checks:** The standalone challenge returned `true`, `false`, `false` as expected. Minimal separate programs confirmed that an exact `int` constraint rejects `Score`, equality under `any` fails compilation, and equality of interface-held slices via `Equal[any]` panics at runtime. All used `go run` with the same installed Go 1.23.2 compiler.
