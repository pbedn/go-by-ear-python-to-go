{
  "title": "What Does a Slice Really Contain?",
  "weight": 21,
  "module": 6,
  "slug": "21-what-does-a-slice-really-contain",
  "duration": "12:37",
  "duration_label": "12 minutes, 37 seconds"
}

**Go by Ear · Track B · Module 6: Type and Memory Model**

Target: 10–15 minutes. Prerequisites: Episode 07 (slices), Episode 05–06 (value/pointer reasoning); familiarity with functions. This deep dive revisits Episode 07 through API ownership and storage lifetime rather than syntax.

## Learning promise

Predict the effects of slice operations by tracking the descriptor separately from its backing array.

- Explain the conceptual pointer, length and capacity of a slice descriptor.
- Calculate the length and capacity of a resliced sequence and identify overlapping storage.
- Predict whether append reuses an array or creates another, including across function boundaries.
- Choose between borrowing, limiting capacity, and defensive copying, including shallow-copy limitations.

## Technical model

**Language guarantees.** A slice describes a segment of an array. Assignment and argument passing copy the slice value, not its elements. A simple reslice `s[low:high]` has length `high-low` and capacity `cap(s)-low`; for slice operands, an explicit upper bound can extend to capacity, while ordinary indexing is restricted to length. A full slice expression `s[low:high:max]` sets capacity to `max-low`. Bounds must satisfy `0 <= low <= high <= max <= cap(s)` (for a full expression on a slice). Invalid runtime bounds panic. A valid reslice shares the original array. `append` returns a slice; if the requested length exceeds capacity it obtains a new backing array and preserves the existing elements, otherwise it reuses storage. Existing descriptors are not updated by appending to a copy. `copy(dst, src)` copies the smaller of the two lengths, returns that count, and supports overlap. A nil slice has zero length and capacity and can be appended to. An empty non-nil slice is not necessarily nil.

**Conceptual representation / implementation.** Think of a descriptor as a start reference, element count, and reachable capacity. The standard Go implementation represents these with pointer, length and capacity fields. Do not rely on exact layout, byte size, allocation location or a fixed growth factor; none is required for the predictions here. Allocation of an underlying array does not necessarily mean heap allocation. No `unsafe` is needed.

**Python comparison.** Python list assignment aliases the same list object; `list.append` mutates it, returns `None`, and all aliases see the new length. Python list slicing creates a new list with shallowly copied element references. Go slice assignment creates a separate descriptor over shared elements, and slicing does not copy elements. Python's `memoryview` (for suitable buffer objects, not arbitrary lists) is a closer analogy for borrowed storage, though not equivalent to Go's growable slices.

**Common patterns and design judgments.** Borrow a slice for short-lived processing under a clear mutation contract. Return the resulting slice from functions that change its length. Preallocate with `make([]T, 0, expected)` when a useful estimate exists; measure before tuning. Limit capacity with `s[:len(s):len(s)]` to stop nonempty appends from overwriting the original tail, but do not confuse this with immutability. Use `slices.Clone` or `make` plus `copy` when independent element storage is needed. Clone is shallow and preserves nilness. Nested mutable objects require deliberate further copying. Keeping a short view of a large backing allocation can prolong its lifetime; clipping capacity alone is not a release mechanism. Copying can cost time and memory, but can clarify lifetime and mutation boundaries. A slice does not synchronize concurrent access; overlapping writes/reads require appropriate coordination.

## Runnable companion example

Save as `examples.go` and run `go run examples.go`. Uses standard library only (Go 1.21+ for `slices.Clone`).

```go
package main

import (
	"fmt"
	"slices"
)

func extend(s []int) []int {
	s[0] = 11
	return append(s, 99)
}

func main() {
	a := []int{10, 20, 30, 40}
	window := a[1:3]
	window[0] = 21
	fmt.Println("window:", window, len(window), cap(window), "array:", a)
	b := append(window, 99)
	fmt.Println("reuse:", b, "array:", a)
	c := append(window[:len(window):len(window)], 77)
	c[0] = 88
	fmt.Println("detach:", c, "array:", a)
	s := make([]int, 1, 2)
	s[0] = 10
	t := extend(s)
	fmt.Println("call:", s, t, s[:2])
	d := slices.Clone(a[:2])
	d[0] = 0
	fmt.Println("clone:", d, "array:", a)
	nested := [][]int{{1, 2}}
	shallow := slices.Clone(nested)
	shallow[0][0] = 9
	deep := make([][]int, len(nested))
	for i := range nested {
		deep[i] = slices.Clone(nested[i])
	}
	deep[0][0] = 7
	fmt.Println("nested:", nested, shallow, deep)
	// Practice: independent prefix.
	p := make([]int, 2)
	copy(p, a[:2])
	p[0] = -1
	p = append(p, -2)
	fmt.Println("practice:", p, "array:", a)
}
```

### Observed output

```text
window: [21 30] 2 3 array: [10 21 30 40]
reuse: [21 30 99] array: [10 21 30 99]
detach: [88 30 77] array: [10 21 30 99]
call: [11] [11 99] [11 99]
clone: [0 21] array: [10 21 30 99]
nested: [[9 2]] [[9 2]] [[7 2]]
practice: [-1 21 -2] array: [10 21 30 99]
```

The first window starts at index one, has length two and capacity three. Its append overwrites the original fourth element. The capacity-limited append must detach; changing the detached first element does not change the original. The call demonstrates that the caller's length remains one although its first element and spare capacity were modified. The shallow nested clone shares the inner slice; the per-row clone separates the integer storage.

## Optional practice (5–10 minutes)

Write `prefix(s []int, n int) []int` returning an independent first `n` elements (assume valid n). Verify that changing the returned first element and appending to it never changes the original. Start with a reslice and observe failure, then use `make([]int, n)` and `copy(result, s[:n])`. The final practice block in the tested program demonstrates the corrected approach. For nilness-sensitive APIs, specify desired behavior separately; `make` with length zero returns a non-nil slice.

## Sources and verification

Official documentation consulted December 1, 2026:

- [Go specification: slice types](https://go.dev/ref/spec#Slice_types), [slice expressions](https://go.dev/ref/spec#Slice_expressions), [append and copy](https://go.dev/ref/spec#Appending_and_copying_slices), [assignments](https://go.dev/ref/spec#Assignments). Normative semantics; the retrieved spec identifies language version Go 1.27.
- [Go Slices: usage and internals](https://go.dev/blog/slices-intro) — descriptor model and retained backing storage.
- [Arrays, slices (and strings): The mechanics of append](https://go.dev/blog/slices) — descriptor passing and growth rationale; historical illustrations, not ABI guarantees.
- [slices.Clone](https://pkg.go.dev/slices#Clone) — shallow copy contract; retrieved docs Go 1.26.5.
- [Python tutorial: lists](https://docs.python.org/3/tutorial/introduction.html#lists) — aliasing and shallow slicing.
- [Python mutable sequence operations](https://docs.python.org/3/library/stdtypes.html#mutable-sequence-types) — additional reference for append semantics.

## Review and production notes

- **Technical:** `gofmt -w /tmp/ep21.go` and `go run /tmp/ep21.go` succeeded on `go version go1.23.2 linux/amd64`. Output is reproduced verbatim above. This local toolchain is older than the retrieved specification; examples were not run on Go 1.27. No benchmark or heap-allocation measurements performed.
- **Editorial:** All five curriculum concepts covered; two answered mental exercises; design trade-offs and connection to Episode 24. Code and QA consolidated here rather than separate lesson/review/example files, to match the requested two Markdown deliverables.
- **Pronunciation:** slice (rhymes with ice), alias (AY-lee-us), nil (rhymes with fill), cap (like a hat), append (uh-PEND), descriptor (dih-SKRIP-ter). Narration uses plain spoken descriptions rather than syntax.
- **Audio:** Text-only editorial review; no TTS rendering or listening test performed. Status: technically reviewed, pending listening approval.
