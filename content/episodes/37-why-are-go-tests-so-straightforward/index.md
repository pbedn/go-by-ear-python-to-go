{
  "title": "Why Are Go Tests So Straightforward?",
  "weight": 37,
  "module": 9,
  "slug": "37-why-are-go-tests-so-straightforward",
  "duration": "10:45",
  "duration_label": "10 minutes, 45 seconds"
}

Module 9 — Engineering Practices and Tooling. Target: 10–15 minutes. Prerequisites (editorial): functions, structs, slices, errors, packages, and Episode 36 for concurrency caveats.

## Learning promise

Understand table-driven tests, subtests, examples, benchmarks, and the standard testing package (curriculum outcome).

By the end, learners can:

- Explain how `go test` discovers and builds tests.
- Organize related cases in a typed table and select named subtests.
- Distinguish nonfatal and fatal failures and their scope.
- Write an executable documentation example and a benchmark, and explain what each establishes.

## Mental model and trade-offs

Go's approach integrates a minimal testing API with a standard runner. This is a tooling convention, not a language requirement. Python's standard `unittest` supports discovery, fixtures, assertions and subtests; pytest additionally offers parametrization and assertion rewriting. Go tables are a programming idiom rather than a special runner feature. Explicit comparisons can be verbose, and rich third-party assertions or fixtures may be worthwhile when they genuinely simplify a suite.

## Technical details

- **Tooling contract:** `*_test.go` files are included in test builds; `TestXxx(t *testing.T)` functions are discovered (the character after `Test`, if present, must not be lowercase). `go test ./...` tests packages matched recursively under the working directory. Successful package-list test results can be cached; `-count=1` disables test-result reuse.
- **API contract:** `Errorf` logs and marks failure without stopping execution; `Fatalf` invokes `FailNow`, which exits the current test goroutine and runs its deferred calls. Invoke fatal methods only from the goroutine executing that test, not a worker. Workers must report results back and be accounted for.
- **Pattern:** slices of structs make cases explicit, typed, and ordered. Use `t.Run` for named failure boundaries. A fatal failure in a sequential child does not abort its parent loop, although the parent fails overall. A fatal call directly in the parent loop skips subsequent rows. Parallel subtests are opt-in and may share mutable state; use synchronization and independent fixtures. For code using pre-Go-1.22 loop-variable semantics, explicitly capture the per-iteration variable before a parallel closure.
- **API contract:** `ExampleXxx()` with an `Output:` comment is run and checked against stdout, ignoring leading and trailing whitespace. `Unordered output:` permits output lines in any order. Examples without either comment are compiled, not run as tests. Name examples to associate them with exported declarations in generated documentation.
- **API contract:** benchmarks use `BenchmarkXxx(b *testing.B)` and run when requested with `-bench`. `b.Loop()` (Go 1.24+) manages timed iterations and excludes setup before the first call and cleanup after it returns false. The older `b.N` loop remains supported. Use `b.ResetTimer()` after expensive setup for the older pattern. Allocation reports can be requested with `-benchmem` or `b.ReportAllocs()`.
- **Design judgment:** check behavior rather than internal implementation where practical; separate cases whose setup or assertions are fundamentally different. Test coverage and benchmark results are evidence, not proof of correctness or universal performance.
- **Implementation/performance caveat:** timing depends on hardware, inputs, compiler optimizations and load. A benchmark whose output is discarded may allow optimization of unused work; ensure the measured work actually occurs, inspect results, and compare repeated representative measurements. A zero-allocation report is not a language guarantee.

## Runnable companion example

Create a directory, run `go mod init example.com/name`, then save these two files. No third-party dependencies are required.

### `name.go`

```go
package name

import (
	"errors"
	"strings"
)

var ErrEmpty = errors.New("empty name")

func Normalize(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ErrEmpty
	}
	return s, nil
}

```

### `name_test.go`

```go
package name

import (
	"errors"
	"fmt"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		name, input, want string
		err               error
	}{
		{"normal", "Ada", "Ada", nil},
		{"padded", "\tAda \n", "Ada", nil},
		{"internal", "Ada Lovelace", "Ada Lovelace", nil},
		{"blank", " \t", "", ErrEmpty},
		{"unicode", "\u00a0Łucja\u00a0", "Łucja", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Normalize(tc.input)
			if !errors.Is(err, tc.err) {
				t.Fatalf("Normalize(%q) error = %v; want %v", tc.input, err, tc.err)
			}
			if got != tc.want {
				t.Errorf("Normalize(%q) = %q; want %q", tc.input, got, tc.want)
			}
		})
	}
}

func ExampleNormalize() {
	got, err := Normalize("  Ada  ")
	fmt.Println(got, err)
	// Output: Ada <nil>
}

func BenchmarkNormalize(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = Normalize("  Ada  ")
	}
}
```

Commands to try:

```sh
go test -v -count=1
go test -run '^TestNormalize$/^blank$' -v -count=1
go test -run '^$' -bench . -benchmem
```

The benchmark deliberately demonstrates the compatible `b.N` form because the available compiler is Go 1.23.2. On Go 1.24 or newer, the modern form is:

```go
func BenchmarkNormalize(b *testing.B) {
    for b.Loop() {
        _, _ = Normalize("  Ada  ")
    }
}
```

The modern alternative was documentation-checked but not compiled locally. Neither benchmark is intended as a rigorous performance comparison. For serious measurement, vary inputs, ensure the work is retained and collect repeated runs.

## Optional hands-on exercise (5–10 minutes)

Add a case for a string containing only nonbreaking spaces. Expect an empty result and `ErrEmpty`. Then deliberately change the expected error in that row to `nil` and add a subsequent valid case. Run the tests and observe that the named child fails while the later child still runs. Restore the correct expectation.

Suggested solution (insert into the cases slice):

```go
{"unicode-blank", "\u00a0\u00a0", "", ErrEmpty},
{"after-blank", "  Grace  ", "Grace", nil},
```

Expected final result: both new subtests pass. With the deliberate incorrect expectation, `unicode-blank` fails and `after-blank` still runs. Exercise variants are proposed, not executed.

## Sources and verification

Official references consulted on December 1, 2026:

- [Go testing package](https://pkg.go.dev/testing) — discovery, failure methods, examples, benchmark APIs and flags.
- [Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests) — table-driven tests, named cases and failure boundaries. Historical examples may use older loop-variable conventions.
- [Testable Examples in Go](https://go.dev/blog/examples) — executable documentation and naming conventions.
- [Python unittest](https://docs.python.org/3/library/unittest.html) — standard Python testing alternatives.

Additional references for readers: [Go command documentation](https://pkg.go.dev/cmd/go), [Python doctest](https://docs.python.org/3/library/doctest.html), [pytest parametrization](https://docs.pytest.org/en/stable/how-to/parametrize.html).

### Actual execution

Go 1.23.2, linux/amd64. Files formatted with `gofmt -w *.go`. Tested in an isolated temporary directory using module-off mode:

```sh
GO111MODULE=off go test -v -count=1
GO111MODULE=off go test -run '^$' -bench . -benchmem -benchtime=100ms -count=1
```

Both commands passed. All five named cases and `ExampleNormalize` passed. The benchmark executed and reported 9.101 ns/op, 0 B/op and 0 allocs/op on this host in one short run; these are incidental observations, not a performance claim. The filtering command and exercise variants above were not separately executed. The current documented `b.Loop` API is newer than the local compiler.

## Editorial and audio review

- Two optional, fully answered mental exercises; no device interaction required.
- Recap: standard runner, typed tables and subtests, different purposes of tests/examples/benchmarks.
- Connection: Episode 38, simple dependency injection.
- Pronunciation: `pytest` = pie test; `Errorf` = error eff; `Fatalf` = fatal eff; `t.Run` = tee dot run; `b.N` = bee dot en; `nil` rhymes with fill. Exact syntax stays here, not in narration.
- Two-file delivery requested: lesson and review consolidated here; executable examples embedded as complete files.
- Status: technically reviewed, text-only audio review. No TTS rendering or listening test performed; final audio approval remains outstanding.
