{
  "title": "How Are Interfaces Represented Conceptually?",
  "weight": 22,
  "module": 6,
  "slug": "22-how-are-interfaces-represented-conceptually",
  "duration": "12:16",
  "duration_label": "12 minutes, 16 seconds"
}

**Track B · Module 6 — Type and Memory Model**  
**Duration:** approximately 13–15 minutes at 140–155 words per minute, including short reflective beats.  
**Prerequisites (recommended):** Episodes 07–09 (values, pointers and nil), 10–11 (methods and interfaces), 15 (error handling).  
**Curriculum outcome:** Understand dynamic type/value, interface nil traps, type assertions, and type switches.

## Learning objectives

- Distinguish the static interface type from the dynamic concrete type and value.
- Predict when interface assignment creates a non-nil interface containing a nil pointer.
- Use checked assertions to recover concrete values or discover additional capabilities.
- Explain type-switch matching, including nil and overlapping interface cases.
- Choose an interface contract, optional capability check, or type switch according to the actual design requirement.

## Mental model and Python comparison

An ordinary Go interface variable has a fixed static type. Its current value may carry a concrete dynamic type and a value of that type. For example, an `io.Reader` may contain `*os.File` or `*strings.Reader`. Only operations permitted by its static type are directly available. Interface-to-interface assignment preserves the concrete dynamic type and value rather than nesting interface representations.

Python objects likewise have runtime types. Python's `isinstance` recognizes inheritance and can also involve virtual subclasses or customized checks; `hasattr` is not proof of a particular callable signature. Python annotations, including protocols, ordinarily do not enforce member access at runtime. A return annotation allowing `None` does not itself wrap the return value. Go interface satisfaction and concrete type assertions are therefore not simply Python `isinstance` under different syntax.

## Language guarantees versus implementation

| Classification | Rule or implication |
|---|---|
| Language guarantee | An uninitialized interface is nil; assigning a typed nil pointer that implements the interface produces a non-nil interface. Other nil-capable concrete types, such as named slices, maps or functions with suitable methods, can exhibit the same distinction. |
| Language guarantee | An interface's dynamic type, when present, is concrete. A concrete assertion requires identical dynamic type, whereas an interface assertion tests implementation of the requested interface. |
| Language guarantee | A failed single-result assertion panics. A checked assertion returns the target type's zero value and false. A successful assertion can return a nil pointer. |
| Language guarantee | A type switch selects the first matching case; `case nil` matches an interface with no dynamic type. A variable bound by the guard has the case type for a single type case; for multi-type cases, default and nil it retains the guard expression's static type. |
| Language guarantee | Calling a method on a nil interface panics. A nil pointer receiver can be handled explicitly by the method; dereferencing it without protection can panic. |
| Language guarantee | Assignment copies the value, not necessarily all reachable data. Interface assignment of a pointer preserves access to the same pointee; a copied struct may likewise contain references. |
| Implementation detail | The type/value pair is a semantic teaching model, not an ABI guarantee. Do not infer exact header sizes, allocation behavior or dispatch cost from it. Compilers may optimize interface calls. |
| Common pattern | Return explicit `nil` on successful `error` returns; check optional capabilities with the comma-ok form. |
| Design judgment | Prefer a required method contract when a capability is essential. Avoid switches over implementations when a shared behavior can reasonably be expressed as a method. |

### Additional edge cases

- `any` is an alias for the empty interface, not a way to disable static checking. Assertions recover a statically typed result; they do not convert numeric values.
- A concrete assertion must be possible for the source interface at compile time. Pointer and value method sets differ; automatic address-taking in a direct method call does not imply that a value satisfies an interface requiring pointer-receiver methods.
- Interface equality is more subtle than nil checking: comparing two interfaces holding identical non-comparable dynamic types (such as slices) can panic. Comparing an interface with nil is safe. Avoid treating arbitrary `any` values as universally comparable.
- A checked capability assertion does not guarantee that the resulting receiver is usable, or that its operation will succeed. Handle operation errors separately.
- For wrapped errors, use `errors.As` to inspect the error tree, not a direct assertion against the outer error. This example uses a pointer to a pointer as the target because the desired concrete error type is `*ValidationError`.
- The episode discusses ordinary value interfaces; constraint-only interfaces and type parameters are deferred to Episode 23.

## Verified runnable example

Save the following as `main.go` and run `go run main.go`. This single program reproduces the central examples without third-party dependencies.

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid field: " + e.Field }
func broken(valid bool) error {
	var e *ValidationError
	if !valid {
		e = &ValidationError{Field: "port"}
	}
	return e
}
func validate(valid bool) error {
	if !valid {
		return &ValidationError{Field: "port"}
	}
	return nil
}
func kind(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil interface"
	case *ValidationError:
		if v == nil {
			return "nil validation pointer"
		}
		return "validation error"
	case int:
		return "int"
	case string:
		return "string"
	default:
		return "other"
	}
}
func main() {
	err := broken(true)
	fmt.Println("broken success:", err == nil)
	fmt.Println("fixed success:", validate(true) == nil)
	p, ok := err.(*ValidationError)
	fmt.Println("assertion:", p == nil, ok)
	var x any = 7.0
	n, ok := x.(int)
	fmt.Println("float to int assertion:", n, ok)
	fmt.Println("switch:", kind(nil), "/", kind(err), "/", kind(7))
	var r io.Reader = strings.NewReader("abc")
	s, ok := r.(io.Seeker)
	if ok {
		_, e := s.Seek(1, io.SeekStart)
		if e != nil {
			panic(e)
		}
	}
	b, e := io.ReadAll(r)
	if e != nil {
		panic(e)
	}
	fmt.Println("seek:", ok, string(b))
	wrapped := fmt.Errorf("load config: %w", validate(false))
	_, direct := wrapped.(*ValidationError)
	var target *ValidationError
	fmt.Println("wrapped:", direct, errors.As(wrapped, &target), target.Field)
}
```

Actual output:

```text
broken success: false
fixed success: true
assertion: true true
float to int assertion: 0 false
switch: nil interface / nil validation pointer / int
seek: true bc
wrapped: false true port
```

The first two lines demonstrate the broken and corrected success paths. The third demonstrates that type identity and pointer validity are independent. The numeric example distinguishes an assertion from a conversion. The switch distinguishes absence of an interface value from a typed nil. The seeker example shows optional structural capability detection; the wrapped-error example shows why inspecting the error tree matters.

## Optional after-listening practice (5–10 minutes)

Write a `classify(v any) string` function with cases for nil, a pointer to `ValidationError`, string, and a default. In the pointer case, check for nil before reading fields. Test it with `nil`, `(*ValidationError)(nil)`, `&ValidationError{Field: "port"}`, `"port"`, and `42`.

Expected results: `nil interface`, `nil validation pointer`, `validation error`, `string`, `other`. The `kind` function above is a runnable solution with an additional integer case; remove that case to obtain the exact exercise behavior. Then add an overlapping `error` case after the concrete error pointer case and predict what would change if you reversed those two cases.

**Hint:** interface cases match by implementation; the first matching case wins. With the broad `error` case first, even the typed nil validation pointer matches it, so the more specific branch is not selected.

## Official sources and verification

Documentation consulted on 1 December 2026:

- [Go specification — Variables](https://go.dev/ref/spec#Variables): static and dynamic type distinctions.
- [Go specification — Interface types](https://go.dev/ref/spec#Interface_types) and [Method sets](https://go.dev/ref/spec#Method_sets): satisfaction and available methods.
- [Go specification — Type assertions](https://go.dev/ref/spec#Type_assertions): exact concrete matching, interface matching and checked form.
- [Go specification — Type switches](https://go.dev/ref/spec#Type_switches): cases, guard variable and nil.
- [Go specification — Comparison operators](https://go.dev/ref/spec#Comparison_operators): interface equality and comparability.
- [Go FAQ — Why is my nil error value not equal to nil?](https://go.dev/doc/faq#nil_error): the typed-nil error pitfall and explicit nil success path.
- [Go standard library — errors](https://pkg.go.dev/errors): wrapped error inspection with `As`.
- [Python built-in functions](https://docs.python.org/3/library/functions.html#isinstance): `isinstance`, `hasattr`, and `type` comparison.

The retrieved Go specification identifies itself as language version Go 1.27. Execution was performed with the locally available Go 1.23.2 toolchain on linux/amd64; the examples use established language features and no 1.27-specific behavior. They were formatted using `gofmt` and executed with `go run /tmp/ep22.go`, which exited successfully. Output was captured and reproduced above. No tests on Go 1.27 or intentional panic cases were executed; the optional exercise extension was not separately run.

## Editorial and audio review

- **Technical:** reviewed against official documentation; central runnable example compiled and executed successfully. The pair is explicitly conceptual, and no ABI or allocation guarantees are invented.
- **Audio:** approximately 1,975 words, no code blocks, URLs, production cues, or visual dependencies. Two optional mental exercises include spoken solutions. Actual listening and TTS pronunciation review remain pending.
- **Pronunciation:** nil rhymes with will; `io` is eye-oh; `errors.As` is spoken as “errors As”; `int` is pronounced as a single syllable.
- **Editorial:** connects earlier interface and error lessons to generics in Episode 23. Python comparison avoids treating its dynamic typing as a defect. The three closing ideas correspond to the required learning outcome.
- **Status:** technically reviewed; audio not yet reviewed or approved.

**Packaging decision:** per the request for two Markdown files, the usual lesson, example and review materials are combined here. The narration is supplied separately and contains only spoken text.
