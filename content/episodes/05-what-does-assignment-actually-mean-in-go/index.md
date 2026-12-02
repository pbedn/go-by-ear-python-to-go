{
  "title": "What Does Assignment Actually Mean in Go?",
  "weight": 5,
  "module": 2,
  "slug": "05-what-does-assignment-actually-mean-in-go",
  "duration": "12:14",
  "duration_label": "12 minutes, 14 seconds"
}

- **Track / module:** Core / Module 2 — Values and Data
- **Target duration:** 10–15 minutes
- **Prerequisites:** Episodes 01–04, especially basic Go types from 03
- **Learning promise:** Predict when assignment and function calls create independent values and when copies still expose shared data.

## Learning objectives

1. Explain Python name binding versus Go assignment of values.
2. Predict independent mutation after copying scalars, structs, and arrays.
3. Explain why copying slice and map values does not duplicate their data.
4. Identify shallow sharing inside a struct whose fields include slices or maps.
5. Select explicit element copying when an API must not mutate the caller's slice.

## The mental-model shift

Python assignment binds a name to an object; it does not itself copy that object. In Go, assigning a value to a variable copies the value. A slice value can describe shared elements, a map value can refer to shared map data, and a pointer value can point to shared storage. Therefore *copying a Go value is not synonymous with deep copying the data reachable through it*.

## Technical notes

### 1. Plain values and composite values

```go
a := 10
b := a
b = 20 // a is 10
```

Struct and array assignment are equally value-based:

```go
type User struct { Score int }
a := User{Score: 5}
b := a
b.Score++ // a.Score remains 5

x := [2]int{1, 2}
y := x
y[0] = 7 // x[0] remains 1
```

**Language guarantee:** Assignment replaces the destination variable with a copy of the assigned value; for struct or array values, the value includes their field or element values. Strings are immutable; copying a string value does not provide a mechanism for mutating its contents.

### 2. Function calls use parameter values

```go
func increment(u User) { u.Score++ }
```

Calling `increment(a)` does not change `a.Score`. However, this **does not** imply that functions cannot affect caller-owned data: a copied pointer or slice can still access shared storage.

### 3. Slices

```go
numbers := []int{1, 2, 3}
alias := numbers
alias[0] = 9
// numbers[0] is now 9
```

**Language guarantee:** A slice describes a segment of an underlying array. Assigning a slice copies its slice value; it does not copy the elements. Length and capacity belong to each slice value. An append may reuse the existing backing array if capacity permits or allocate a new one if necessary. A change to a callee's local slice length does not update the caller's slice length.

**Conceptual model:** A slice carries a reference to elements, a length, and a capacity. Treat this as an explanatory model, not a promise about the precise internal machine representation.

### 4. Maps

```go
first := map[string]int{"a": 1}
second := first
second["a"] = 8
// first["a"] is now 8
```

**Language guarantee:** A map is a reference to its underlying data structure. Assignment of a map value does not copy its entries. To obtain an independent map, allocate one and copy entries. If map values themselves contain pointers, slices, or maps, entry copying alone will not recursively isolate the reachable objects.

### 5. A struct copy can contain shared state

```go
type Team struct {
    Name string
    Members []string
}

a := Team{Name: "Core", Members: []string{"Ada"}}
b := a
b.Name = "Support"
b.Members[0] = "Grace"
// a.Name == "Core", a.Members[0] == "Grace"
```

**Language guarantee:** All fields of `Team` are copied as values, including the slice field. The copied slice still shares the underlying elements. “Structs are copied” does **not** imply deep copy.

### 6. Defensively copy elements

```go
func normalizedCopy(input []string) []string {
    out := append([]string(nil), input...)
    for i := range out {
        // Replace this with a real normalization rule.
        out[i] = "normalized:" + out[i]
    }
    return out
}
```

Alternative: `out := make([]string, len(input)); copy(out, input)`; newer Go versions also provide `slices.Clone`. For a slice of strings, copying its elements gives independent element slots, and strings themselves cannot be mutated. For nested mutable values, inspect and copy the nested state as necessary.

**Common pattern / design judgment:** Prefer a defensive copy when an API promises not to mutate its caller's collection; avoid unnecessary copying when an API intentionally mutates in place or the caller already grants exclusive access. Do not categorically label pointers faster; measuring workload-specific costs matters.

## Misconceptions and trade-offs

- **False:** “Go slices are passed by reference.” **Better:** A slice value is copied; its elements can remain shared.
- **False:** “Copying a struct creates independent copies of every nested object.” **Better:** Fields are copied as values, and some values retain shared access.
- **False:** “Append always changes the caller's slice.” **Better:** The caller's slice length is unchanged by updating a callee's local slice; the underlying array may or may not be shared after append.
- **False:** “Go is more efficient because it copies values.” **Better:** Copying large values has costs, while sharing can create mutation hazards; APIs should choose intentionally, and performance should be measured.
- **Python advantage:** Name binding and flexible object graphs are natural for shared mutable domain objects; Python also offers shallow and deep copy tools. **Go advantage:** Explicit value copying for ordinary structs and arrays can simplify mutation reasoning.

## Optional 5–15-minute practice

**Challenge:** Write a function that accepts a `[]string`, returns a new slice whose strings are uppercased, and never changes elements of the caller's slice. Predict what changes if you replace your allocation with a plain assignment.

**Hint:** `out := make([]string, len(input))`, then `copy(out, input)`; `strings.ToUpper` returns a string.

**Solution:**

```go
func uppercaseCopy(input []string) []string {
    out := make([]string, len(input))
    copy(out, input)
    for i := range out {
        out[i] = strings.ToUpper(out[i])
    }
    return out
}
```

Add `import "strings"` to use the solution in a program. The separate `examples.go` demonstrates the underlying copy and sharing behavior directly.

## Verification / source notes

- [Go language specification — Assignments](https://go.dev/ref/spec#Assignment_statements) and [Calls](https://go.dev/ref/spec#Calls): assignment and function arguments.
- [Go language specification — Slice types](https://go.dev/ref/spec#Slice_types): backing arrays and sharing.
- [Go language specification — Map types](https://go.dev/ref/spec#Map_types): map reference semantics.
- [Go language specification — Appending and copying slices](https://go.dev/ref/spec#Appending_and_copying_slices): append/copy behavior.
- [Go blog — Slices: usage and internals](https://go.dev/blog/slices-intro): arrays, slices, and conceptual description.
- [Python language reference — Naming and binding](https://docs.python.org/3/reference/executionmodel.html#naming-and-binding): names refer to objects.
- [Python `copy` module](https://docs.python.org/3/library/copy.html): assignment versus shallow and deep copy.

Official Go specification consulted online on 2026-11-14 (site indicated language version Go 1.27). Runnable `examples.go` actually executed using **go1.23.2 linux/amd64**, a toolchain older than the online spec; the examples use established features supported by that toolchain. See `review.md` for observed output. No Go 1.27 compiler was used.

## Pronunciation and terms

- **struct:** “struct”; short for structure.
- **slice:** “slice”; a view of an underlying array.
- **nil:** “nill”; Go's zero value for a slice, map, or pointer, among other types.
- **append:** ordinary English “append”; may extend using available capacity or allocate.
- **aliasing:** “AY-lee-uh-sing”; shared access to the same storage.
