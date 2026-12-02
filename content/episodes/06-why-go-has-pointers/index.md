{
  "title": "Why Does Go Have Pointers?",
  "weight": 6,
  "module": 2,
  "slug": "06-why-go-has-pointers",
  "duration": "12:42",
  "duration_label": "12 minutes, 42 seconds"
}

- **Track:** Core, Module 2 — Values and Data
- **Target:** 10–15 minutes, audio-first
- **Prerequisites:** Episode 03 (types), Episode 05 (copying and reference-containing values)
- **Curriculum outcome:** Explain addressability, mutation via pointers, pointer receivers, and the absence of routine pointer arithmetic.
- **Promise:** Predict when a Go function or method can change a caller's data without confusing pointers with pass-by-reference.

## Learning objectives

1. State why every parameter is passed by value, including pointers.
2. Distinguish copying a struct from sharing a variable through a pointer.
3. Explain addressability and why an ordinary map entry's address cannot be taken.
4. Decide when pointer versus value receivers are appropriate.
5. Explain nil pointers, ordinary lack of pointer arithmetic, and why pointers do not imply heap allocation.

## Core misconception and mental model

**Python intuition:** Names refer to objects; argument passing binds local names to the same objects. Mutation of a shared mutable object is visible; rebinding a local parameter is not.

**Go rule (language guarantee):** Arguments are copied. For `func f(p *T)`, the copy of `p` still points at the same variable; assignment to `*p` mutates that variable, while assignment to `p` only changes the local pointer variable. Struct assignments copy struct fields, though slice/map/pointer fields may still refer to shared data. See [Go specification](https://go.dev/ref/spec), [Go FAQ: Pointers and Allocation](https://go.dev/doc/faq).

## Technical examples

Runnable companion: [`examples.go`](examples.go). Run with `go run examples.go` from this directory.

```go
n := 3
incrementCopy(n)       // n remains 3
incrementPointed(&n)  // n becomes 4
```

`&n` obtains the address of addressable `n`; `*p` dereferences pointer `p`. `*p++` is parsed as `(*p)++`, **not** incrementing the pointer. Prefer `(*p)++` when teaching to avoid ambiguity.

```go
type Counter struct { Value int }
func (c Counter) Read() int { return c.Value }
func (c *Counter) Add() { c.Value++ }

c := Counter{Value: 5}
c.Add() // shorthand for (&c).Add() because c is addressable
```

**Language guarantee:** The method set of `T` includes methods with receiver `T`; the method set of `*T` includes receiver methods of both `T` and `*T`. An addressable `T` variable may use the call shorthand for pointer receiver methods; this does **not** make `T` satisfy every interface implemented by `*T`. See [specification: Method sets](https://go.dev/ref/spec#Method_sets), [Effective Go: Pointers vs. Values](https://go.dev/doc/effective_go#pointers_vs_values).

```go
type Bucket struct { Items []int }
func (b Bucket) ChangeFirst() { b.Items[0] = 99 }
```

**Language guarantee:** Value receiver copies the struct and slice descriptor, not the slice's backing array. Changing existing elements is visible to other slices sharing that storage. Replacing `b.Items` or appending and assigning to the copied field does not directly replace the caller's slice field. See [Effective Go: Slices](https://go.dev/doc/effective_go#slices).

## Addressability and memory

- **Language guarantee:** Address-of `&x` requires addressable `x`, with a special case permitting `&T{...}` for a composite literal; examples of addressable operands include variables, pointer indirections, slice indexing, and fields of addressable structs. Map indexing expressions are **not** addressable. See [specification: Address operators](https://go.dev/ref/spec#Address_operators).
- **Language guarantee:** Ordinary pointer values support equality comparisons in the allowed cases and dereferencing, but not arithmetic such as `p + 1`. Specialized `unsafe` operations exist outside routine safe pointer use. See [specification: Arithmetic operators](https://go.dev/ref/spec#Arithmetic_operators), [`unsafe`](https://pkg.go.dev/unsafe).
- **Language guarantee:** The zero value of a pointer is `nil`; dereferencing a nil pointer causes a runtime panic (absent special cases such as checking nil in a method before accessing fields).
- **Implementation detail:** Escape analysis helps decide allocation placement; a pointer does not guarantee heap allocation and returning a pointer to a local variable is safe. See [Go FAQ](https://go.dev/doc/faq#stack_or_heap).

## Practical design guidance and trade-offs

- **Common pattern:** Use pointer receivers for methods that mutate receiver state; avoid copying structs with mutexes; maintain receiver consistency across the type where appropriate. See [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments#receiver-type).
- **Common pattern:** Small, read-only, value-like types can use value receivers; a pointer receiver can be reasonable for consistency across all methods of a type.
- **Design judgment:** Favor simple values when independence helps reasoning; use pointers when shared identity or in-place modification is intended. Consider optionality carefully: nil may represent absence, but returning a value plus a boolean or error can sometimes clarify the API.
- **Trade-off:** Pointers reduce certain copies and permit mutation, but introduce aliasing, potential nil panics, and concurrency synchronization concerns. Do not assume pointer-heavy code is faster without measurement.
- **Python comparison:** Python's object references offer convenient shared mutable objects; rebinding a parameter does not update the caller's name. Go exposes a pointer-versus-value choice for many types, while slices/maps already contain shared references.

## Optional 5–15-minute practice

1. Run `go run examples.go` and predict each line before checking output.
2. Add `func (c Counter) BadAdd() { c.Value++ }`, call `c.BadAdd()` and confirm `c.Value` does not change.
3. Try taking the address of a map entry, such as `&m["x"]`, and record the compile error. Then copy the element into a local variable and take its address; explain why that pointer does not refer to the map entry.
4. Change `Counter` to a `Point` with `X` and `Y`. Write a value-receiver `DistanceSquared()` and a pointer-receiver `Move(dx, dy int)`; test both.

**Expected:** `copy: 3`, `pointer: 4`, `redirect: 4`, `receiver: 6`, `slice field: 99`. For the map exercise, `&m["x"]` is invalid: cannot take address of map index expression.

## Sources and verification

Official sources checked November 14, 2026:

- [Go language specification](https://go.dev/ref/spec), especially Properties of types and values, Address operators, Method sets, Calls, Arithmetic operators.
- [Effective Go](https://go.dev/doc/effective_go), Pointers vs. Values; Slices.
- [Go FAQ](https://go.dev/doc/faq), Pointers and Allocation; Functions and Methods.
- [Go Code Review Comments: Receiver Type](https://go.dev/wiki/CodeReviewComments#receiver-type).

**Executed locally:** `go version go1.23.2 linux/amd64`; `go run examples.go` completed successfully. This tests the companion example under Go 1.23.2, not the latest Go release.

## Pronunciation

- `nil`: “nill”
- `struct`: “strukt”
- `receiver`: “ri-SEE-ver”
- `dereference`: “dee-REF-er-ens”
- `addressable`: “uh-DRESS-uh-bul”
- `slice`: “slice” (rhymes with ice)
