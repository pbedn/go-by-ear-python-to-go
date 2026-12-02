{
  "title": "What Does Static Typing Change for a Python Developer?",
  "weight": 3,
  "module": 1,
  "slug": "03-what-does-static-typing-change-for-a-python-developer",
  "duration": "12:55",
  "duration_label": "12 minutes, 55 seconds"
}

- **Track:** Core / Module 1 — Go's Design Philosophy
- **Target:** 10–15 minutes
- **Prerequisites:** Episodes 01–02; experienced Python programming
- **Guiding question:** How does working with declared types change the way you design programs?
- **Curriculum outcome:** Distinguish compile-time checks, inference, conversions, zero values, and type-driven API decisions from Python's runtime model.
- **Promise:** Understand that Go's static types are contracts established before execution, even when their names are inferred, and use that idea to design clearer boundaries.

## Learning objectives

1. Distinguish Python's runtime typing and optional static annotations from Go's enforced compile-time typing.
2. Predict a variable's type when initialized via Go's short declaration, and distinguish inference from dynamic typing.
3. Know why operations involving distinct numeric types often require explicit conversion, and distinguish typed variables from untyped constants.
4. Identify common zero values and their benefits and pitfalls.
5. Choose types that make an API's assumptions visible, including semantic distinctions such as units.

## Central contrast

**Tempting Python mental model:** A name can be rebound to values of unrelated types; annotations are optional and not generally runtime-enforced.

**Correct Go model:** A variable has a fixed static type. The compiler may infer the type from its initializer, but it checks subsequent assignments and operations. Function signatures make types part of the enforced contract. Go also supports interfaces, generics, and dynamic type information; static typing does **not** mean all runtime values must have one concrete type known to the caller.

**Important qualification:** Python has excellent optional static typing tools (mypy, Pyright), and Go programs can still fail at runtime. Compare the language-enforced baseline, not the maximum discipline possible in either ecosystem.

## Technical notes

### 1. Compile-time checks and inference — language guarantees

```go
count := 3     // count is an int
count = 4      // valid
// count = "4" // compile-time error: string is not assignable to int

func total(price float64, tax float64) float64 {
    return price * (1 + tax)
}
```

`:=` declares variables within functions and infers their types. The inferred type remains fixed. For the untyped integer constant `3`, the default type is `int`. Function parameter and result types are declared in the signature. `var count int` is also valid and assigns `count` the integer zero value.

**Nuance:** An interface-typed variable can hold values with different dynamic types, while the *static type of that variable* remains the interface type. Avoid claiming Go has no runtime type checks (type assertions can fail at runtime).

### 2. Conversions versus assignment — language guarantees

```go
var a int = 7
var b int64 = 9
// fmt.Println(a + b) // invalid: mismatched operand types
fmt.Println(int64(a) + b)
```

Explicit conversions are not uniformly safe: narrowing integer conversions can discard high bits, and float-to-integer conversion truncates toward zero (the specification also describes out-of-range cases). Conversions do not imply physical-unit conversions: `Fahrenheit(c)` is not a Celsius-to-Fahrenheit calculation.

**Nuance:** Go has assignability rules, and untyped constants enjoy special treatment. For example, `var x float64 = 3` compiles, and `var x float64 = 3.5` compiles; a variable of type `int` is different from an untyped constant and generally cannot be assigned to `float64` without conversion.

### 3. Named types as semantic boundaries — language guarantees + design judgment

```go
type Celsius float64
type Fahrenheit float64

var c Celsius = 20
var f Fahrenheit = 68
// _ = c + f // invalid: mismatched defined types
```

Go defined types can express distinctions beyond their underlying representations. Whether creating a new type is worth it depends on whether the separation helps prevent mistakes. Go's standard library `time.Duration` demonstrates a useful semantic type for elapsed time.

### 4. Zero values — language guarantees and limitations

```go
type Config struct {
    Retries int
    Verbose bool
    Label   string
}
var cfg Config // fields: 0, false, ""
```

For ordinary numeric types the zero value is zero; for `bool` false; for `string` `""`; for pointers, interfaces, slices, maps, functions and channels it is `nil`. Struct fields receive their field types' zero values recursively. A nil map can be read but cannot be written to without initialization; a nil slice can be appended to. Some zero-valued library types (e.g. `bytes.Buffer`, `sync.Mutex`) are deliberately useful; not all types' zero values support every operation. Distinguish a legitimate zero from “not configured” in API design.

### 5. Numeric outcomes depend on types — language guarantees

```go
ratio := 3 / 2           // untyped constant expression; result defaults to int: 1
floating := float64(3) / 2 // 1.5
```

Go integer division truncates toward zero. Python 3's `/` performs true division while `//` denotes floor division; for negative numbers, Go integer truncation and Python floor division can differ. Untyped numeric constants allow flexible assignment and expressions, subject to representability and context.

### 6. Type-driven API decisions — common practice + design judgment

At external boundaries, parse and validate text input before passing values into the core. Name important semantic distinctions in parameters or defined types, especially durations, IDs, units and protocol fields. Go's type system cannot decide whether a `float64` is a good representation of money; integer minor units or decimal-aware handling may be more suitable, depending on requirements.

## Python comparison (accurate limits)

```python
def total(price: float, tax: float) -> float:
    return price * (1 + tax)

value = 3
value = "three"   # runtime rebinding is legal; external checker may flag it
```

Python objects have types at runtime; its names are not statically fixed to one type. Standard annotations do not cause the runtime to enforce function parameters. Python's optional checkers can reject many mismatches before execution. Some Python frameworks perform runtime validation, but that is not automatic behavior of the language's annotations.

## Two listening exercises and solutions

1. **Prediction:** `count := 5`; assign `6`; then assign `"six"`. First assignment succeeds; second is rejected because `count` remains `int`.
2. **Design choice:** A timeout API accepts an integer number of seconds or `time.Duration`. A duration type helps prevent confusing seconds, milliseconds and other integers; it costs conversion at call sites. Prefer semantic types where units matter.

## Optional hands-on practice (5–15 minutes)

1. Run `go run examples.go`; identify every inferred type and every zero value.
2. Uncomment one commented-out invalid line at a time, rerun, and read the compiler diagnostic. Re-comment before continuing.
3. Change the division to `float64(3) / 2` and explain why the answer changes.
4. Define `type Seconds int64` and `type Milliseconds int64`; write a conversion function that explicitly multiplies seconds by 1,000. Confirm that a direct assignment between these *defined* types is rejected.

**Expected:** Normal program outputs `count: 4`, zero-value examples, `total: 120`, `sum: 16`, temperature values, integer `ratio: 1`, and `float ratio: 1.5`. Each invalid line should fail compilation. In the unit conversion, `Milliseconds(s * 1000)` can represent a deliberate conversion once bounds and overflow requirements are considered.

## Source notes and verification

Official references (checked 2026-11-14):

- [Go language specification](https://go.dev/ref/spec): variable declarations, types, untyped constants, assignments, conversions, arithmetic, zero values.
- [Effective Go](https://go.dev/doc/effective_go): type inference, initialization and zero-value philosophy (note: some content now describes features newer than locally installed Go 1.23; this episode does not rely on them).
- [Go `time.Duration`](https://pkg.go.dev/time#Duration): named type for nanosecond counts.
- [Python typing documentation](https://docs.python.org/3/library/typing.html): Python runtime does not enforce type annotations.
- [Python language reference — assignment statements](https://docs.python.org/3/reference/simple_stmts.html#assignment-statements): rebinding names.

**Executed companion:** `go version go1.23.2 linux/amd64`; `gofmt -w examples.go` then `go run examples.go` passed after fixing an initially unused `count` variable (Go correctly rejected the first draft). No Go 1.26-only behavior was used.

## Key terms / pronunciation

- `int`: “int” (rhymes with “hint” without the h)
- `float64`: “float sixty-four”
- `int64`: “int sixty-four”
- `nil`: “nil”
- `time.Duration`: “time duration”
- `:=`: describe as “short declaration”; do not read punctuation in narration
