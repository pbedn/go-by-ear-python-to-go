{
  "title": "Why Does Go Have Methods but No Classes?",
  "weight": 10,
  "module": 3,
  "slug": "10-why-go-has-methods-but-no-classes",
  "duration": "12:47",
  "duration_label": "12 minutes, 47 seconds"
}

Track A · Module 3: Behavior Without Classes · Target 10–15 minutes

## Learning promise

Explain how structs and receiver methods organize data and behavior, choose between pointer and value receivers, and distinguish Go's approach from Python classes.

Prerequisites: episodes 03 (types), 05 (assignment), 06 (pointers), 07 (slices), 09 (zero values). Connections: identity, API design; next: interfaces (11), composition (12).

## Objectives

- Describe a struct as a value with typed fields, and a method as a function associated with a receiver type.
- Predict copying and mutation for value and pointer receivers, including shared backing storage.
- Explain implicit address-taking and its limits, and distinguish call syntax from method sets.
- Design a small concrete type with an appropriate initialization and package boundary, without translating a Python class hierarchy.

## Technical model

Python assignment binds names to objects. Ordinary instance methods receive the instance as their first argument; mutating its attributes affects aliases, while rebinding the local `self` does not. Python supports value-oriented designs, immutable objects, dataclasses, composition and ordinary module functions too. Go separates field layout, defined types, and method declarations. A struct is not required for methods.

**Language guarantees:** a receiver is passed by value like an argument. For a value receiver, the copied receiver has independent direct scalar fields; copying a pointer receiver copies the pointer, not its referent. Copies of slice, map and pointer fields may still share underlying data. A receiver base type must be defined in the method's package and cannot itself be a pointer or interface type. Interface declarations specify methods rather than attaching implementations this way. Methods can be declared on local defined non-struct types, such as a named integer type. No ordinary class inheritance or class declaration is required.

```go
type Counter struct { n int }

func (c Counter) Count() int { return c.n }
func (c Counter) Next() Counter { c.n++; return c }
func (c *Counter) Increment() { c.n++ }
```

`Counter{}` and `var c Counter` begin with zero count. `Next` returns a modified copy; discarding the result leaves the original unchanged. `Increment` changes the pointed-to variable. `c.Increment()` is shorthand for `(&c).Increment()` when `c` is addressable. A pointer can also invoke a value method (requiring a valid dereference).

For this non-embedded type, the method set of `Counter` contains `Count` and `Next`; `*Counter` contains those plus `Increment`. The address-taking shortcut does not add methods to the value type's method set. A map element of type `Counter` and a function result of that type are not addressable, so neither can directly call `Increment`. Retrieve, update, and store a map value, or deliberately store pointers if shared identity is wanted. See episode 11 for interface consequences and 12 for embedding exceptions.

```go
type Samples struct { values []int }
func (s Samples) SetFirst(n int) { s.values[0] = n }
```

This method requires a nonempty slice. It changes shared backing storage despite having a value receiver. It does not replace the original struct's slice field. Returning a new independent value requires a deliberate copy of mutable backing data when appropriate.

**Common patterns:** use pointer receivers for mutation of the receiver, identity-bearing state, large values when copying is undesirable, and types that must not be copied (e.g. locks after first use). Prefer consistent receiver choices across a type's methods unless a specific reason exists. The mixed receivers above are intentionally pedagogical. Use value receivers for small value-oriented types when copying is appropriate. A pointer receiver is not a guarantee of mutation, and a value receiver is not a guarantee of immutability or thread safety.

**Implementation details:** receiver copying is semantic, not a promise of physical memory transfers. The compiler may optimize copies; pointers do not necessarily imply heap allocation. Measure performance rather than choosing pointer receivers on assumed speed.

**API design judgment:** keep behavior close to the type when it naturally belongs to it; use package functions for operations without a natural receiver. Unexported fields are accessible within the package, not just within methods. A `NewCounter` function is optional, not magic syntax; use constructor-like functions for validation or required dependencies. A type's zero value can still exist, so a constructor is not a universal enforcement mechanism. Avoid unnecessary getters/setters or interfaces; expose meaningful operations. Standard-library `bytes.Buffer` demonstrates a usable zero value and pointer methods; `time.Duration` demonstrates methods on a defined integer type.

## Runnable companion and verification

The adjacent `examples.go` is a standalone program, using only the standard library. Run `go run examples.go`. Actual result with Go 1.23.2 linux/amd64:

```text
independent: 0 1
returned value: 1 2
shared: 1 1
slice alias: 99 99
buffer: hello
duration: 2
```

`gofmt -w examples.go`, `go run examples.go`, and `go vet examples.go` completed successfully. The locally installed toolchain is older than the current specification consulted; the examples use longstanding language features. No current-release execution claimed.

## Optional practice (5–10 minutes)

Create a `Progress` type holding a private integer. Make its zero value usable, implement `Advance` to mutate it and `Advanced` to return an independent incremented value. Copy an instance, advance the copy, and verify that the original stays unchanged. Then take the address of the original and advance through that pointer. Expected: independent counts first, shared count afterward. Use Counter in the companion as a working solution (rename Increment to Advance and Next to Advanced). For a real API, normally choose one update style and use consistent receiver types.

## Sources checked

- [Go specification: method declarations](https://go.dev/ref/spec#Method_declarations), [method sets](https://go.dev/ref/spec#Method_sets), [calls](https://go.dev/ref/spec#Calls), [address operators](https://go.dev/ref/spec#Address_operators), [struct types](https://go.dev/ref/spec#Struct_types), [representation of values](https://go.dev/ref/spec#Representation_of_values). Normative reference, consulted December 1, 2026.
- [Effective Go: methods, pointers vs. values](https://go.dev/doc/effective_go#methods). Idiomatic guidance, not a substitute for the specification; the document itself notes its age.
- [Python tutorial: classes](https://docs.python.org/3/tutorial/classes.html). Object aliasing, instance methods and class model.
- [bytes.Buffer](https://pkg.go.dev/bytes#Buffer), zero-value and method API.
- [time.Duration](https://pkg.go.dev/time#Duration), non-struct method example (also executed locally).

## Review and production notes

Status: technically reviewed; audio review pending. Narration uses only spoken paragraphs, two optional mental exercises with answers, one central counter example, one slice aliasing trap, balanced design trade-offs and a forward link. No rendered audio or actual listening test performed. Pronounce `struct` as “struckt”, `nil` as “nil”, API as individual letters, and receiver as “ri-SEE-ver”. No need to pronounce syntax. Technical notes and review are combined here to match the requested two Markdown deliverables; companion code is supplied separately for reproducibility.
