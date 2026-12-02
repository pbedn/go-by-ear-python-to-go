{
  "title": "Why Isn't a Go Slice Just a Python List?",
  "weight": 7,
  "module": 2,
  "slug": "07-why-isnt-a-go-slice-just-a-python-list",
  "duration": "12:23",
  "duration_label": "12 minutes, 23 seconds"
}

Track A · Module 2: Values and Data · Prerequisites: 05 (assignment), 06 (pointers)

**Learning promise:** Predict when slices share storage, when append separates them, and when an explicit copy is necessary.

## Learning objectives

- Distinguish arrays, slice values and underlying arrays.
- Explain length and capacity, including reslicing and preallocation.
- Predict mutations and append behavior across aliased slices.
- Distinguish descriptor copying from element copying and choose appropriate ownership boundaries.

## Mental model and guarantees

A Go array has a fixed length included in its type. A slice describes a segment of an array. A useful conceptual descriptor has a reference to its first element, a length and a capacity. This is a teaching model, not an API promise about the precise binary layout. The current implementation is described in the official Go slice article [2]. Do not use `unsafe` or `reflect.SliceHeader` to implement ordinary slice operations.

The language rules [1] establish these observable behaviors:

| Operation | Effect |
| --- | --- |
| `b := a` (array) | Copies the array value and its elements |
| `b := a` (slice) | Copies the slice value; does not copy underlying elements |
| `a[i]` | Valid only for `0 <= i < len(a)` |
| `a[low:high]` | Shares underlying storage; for a slice operand, high may extend to its capacity |
| `append(a, x)` | Returns a new slice value; uses existing storage if sufficient capacity, otherwise a new underlying array |
| `copy(dst, src)` | Copies `min(len(dst), len(src))` elements; returns count |

A slice's capacity is measured from its own beginning, not necessarily the beginning of the original array. It may also be intentionally restricted. Capacity is not a promise about the amount of physically allocated memory. The growth factor for append is unspecified: avoid assuming it doubles capacity or grows at a particular threshold.

### Length and capacity

```go
s := make([]int, 2, 4)
s[0], s[1] = 10, 20
fmt.Println(len(s), cap(s)) // 2 4
// s[2] would panic at runtime.
t := s[:3]
fmt.Println(t) // [10 20 0]
```

For accumulation, `make([]Record, 0, expectedCount)` reserves room without inserting logical records. Use `make([]Record, expectedCount)` when you want to populate existing positions by index. These are patterns, not universal performance prescriptions. Overestimating capacity may waste memory; profiling should guide optimization.

### Aliasing and append

```go
a := make([]int, 2, 4)
a[0], a[1] = 10, 20
b := a
b[0] = 11
fmt.Println(a) // [11 20]
b = append(b, 30)
fmt.Println(a, b) // [11 20] [11 20 30]
fmt.Println(a[:3]) // [11 20 30]
c := append(a, 40)
fmt.Println(b, c) // [11 20 40] [11 20 40]
```

This outcome is guaranteed by the capacity condition, not an observed allocator quirk. Conversely:

```go
a := []int{10, 20} // len and cap both 2
b := append(a, 30)
b[0] = 99
fmt.Println(a, b) // [10 20] [99 20 30]
```

An append with no additional elements need not allocate. Appending beyond capacity creates separate element storage, but elements containing references can still share nested data.

### Functions and ownership

```go
func add(s []int) []int {
    s[0] = 9 // precondition: nonempty slice
    return append(s, 30)
}
```

The caller's descriptor is not replaced by the function's local assignment. An element write can be visible through aliases. The conventional call is `s = add(s)` when the caller wants the resulting sequence. A pointer to a slice can replace the caller's descriptor, but returning the slice often gives a simpler contract. Document whether functions mutate, retain or return views of input storage. Shared mutable data is not automatically concurrency-safe.

### Independent copies

```go
dst := make([]int, len(src))
n := copy(dst, src)
```

`n` equals `len(src)` here. A common error is making `dst` with zero length but sufficient capacity: `copy` then copies zero elements. The built-in supports overlapping slices, but a copy into an overlapping destination is not an independent clone. `slices.Clone(src)` is a convenient standard-library shallow-copy alternative (see [3]); it preserves nilness. The make-and-copy example may turn a nil input into a non-nil empty slice.

For an advanced boundary, `a[:len(a):len(a)]` limits the new slice's capacity to its length. Appending at least one element then requires a new array; existing elements still alias until that append. It is not a general substitute for copying when existing elements must be protected. Reserve deeper treatment for Episode 21.

### Buffers and retention

A small view can retain a much larger underlying allocation; copying a short retained fragment can allow that allocation to become collectible when no other references remain. No guarantee about collection timing is implied. A reused buffer also presents an ownership problem: a saved view may observe subsequent writes. Copy before retaining when stable independent bytes are required. Borrowing a view for immediate processing can avoid data movement, provided mutation and lifetime are controlled.

## Python comparison

Python built-in list assignment aliases the same list object; list append mutates that object and returns `None`. Ordinary list slicing creates a new list with references to selected objects, so slot replacement is isolated but mutations to nested objects may be shared. Python has explicit shallow-copy facilities and buffer views (`memoryview`); it is not inherently incapable of shared views. Go slices instead expose a statically typed sequence with independent slice descriptors and potentially shared underlying elements. Both models support efficient designs, but their default operations have different contracts.

## Optional practice (5–10 minutes)

Run `go run examples.go`. Predict the result of the two branches appending to the same original slice before running it. Then change the initial capacity from four to two in a separate experiment (the original checks intentionally assume four). Print both branches after both appends. Expected: with capacity two, each append from the original creates independent backing storage; the branches end in thirty and forty respectively. Next restore capacity four and make an independent copy of the original before building each branch. The results should again be separate. Hint: allocate a destination with the original length, not only capacity, and call `copy`.

## Sources and verification

Official references consulted 2026-12-01:

1. [Go language specification](https://go.dev/ref/spec): [array types](https://go.dev/ref/spec#Array_types), [slice types](https://go.dev/ref/spec#Slice_types), [slice expressions](https://go.dev/ref/spec#Slice_expressions), [assignments](https://go.dev/ref/spec#Assignments), [append and copy](https://go.dev/ref/spec#Appending_to_and_copying_slices).
2. [Go Slices: usage and internals](https://go.dev/blog/slices-intro): conceptual descriptor, reslicing, allocation, retention. Older growth examples in the article should not be read as current runtime guarantees.
3. [Package slices](https://pkg.go.dev/slices#Clone): optional companion API reference; not needed in narration.
4. [Python built-in types](https://docs.python.org/3/library/stdtypes.html#mutable-sequence-types): list slicing, mutable sequence operations, shallow copies; [memoryview](https://docs.python.org/3/library/stdtypes.html#memoryview).

**Executed:** `gofmt -w examples.go`, `go run examples.go` using installed Go 1.23.2 linux/amd64. Output: `All slice checks passed`. This locally available toolchain is older than current supported releases; no claim of testing against the newest release. Assertions cover descriptor assignment, shared writes, append with and without capacity, competing appends, independent copies, capacity restriction and function behavior. Python assertions for list assignment, append and slice slot replacement also passed. No benchmarks were performed.

## Editorial and audio review

- All five curriculum concepts covered. Two self-contained listening questions include answers and explanations. The narrative uses one recurring numeric example and one buffer ownership example.
- Three closing takeaways and bridge to Episode 08 included. No code, headings, links or stage directions in narration.
- Pronunciation: Go (rhymes with show), slice (rhymes with nice), nil (rhymes with hill), append (uh-PEND), aliasing (AY-lee-uh-sing).
- Narration: approximately 2,026 words; estimated 13–15 minutes at 140–155 words per minute, with modest pauses. Actual duration depends on voice and pacing. Slightly above the guideline's typical word range.
- Technical review: completed for core behavior. Listening review: text-only; no TTS sample, rendered audio, or passive-listening trial performed. Status: technically reviewed, pending audio review and pilot feedback.

**Packaging decision:** lesson and review notes are combined in this file to match the requested two-Markdown-file format. Runnable Go source is supplied as an optional companion.
