{
  "title": "What Does Effective Performance Work Look Like in Go?",
  "weight": 40,
  "module": 9,
  "slug": "40-effective-performance-work-in-go",
  "duration": "11:29",
  "duration_label": "11 minutes, 29 seconds"
}

Module 9 — Engineering Practices and Tooling. Curriculum outcome: explain measurement-first profiling, benchmarks, allocation awareness, and avoiding premature optimization. Suggested prerequisites: episodes 37–39, slices and memory concepts. The lesson uses a service slowdown and a synthetic integer filter to connect system-level measurement to isolated experiments.

## Objectives

- Define a baseline and workload-specific throughput, latency, and memory goals.
- Choose CPU, heap/allocation, synchronization, or tracing diagnostics according to symptoms.
- Interpret benchmark timing and allocation metrics without confusing them with end-to-end performance.
- Explain escape analysis and slice capacity trade-offs without assuming specific compiler decisions.
- Validate correctness and repeat measurements before accepting an optimization.

## Technical teaching notes

Python's `cProfile` and `timeit` provide familiar analogues, though the former is deterministic profiling and the latter disables cyclic garbage collection by default during timing. Go's standard tooling integrates benchmarking and sampled profiling. Neither language guarantees a particular speed advantage; algorithms, native libraries, data layout and workload dominate many comparisons.

**Documented tooling behavior:** CPU profiles sample executing stacks; flat cost represents direct attribution, cumulative cost includes descendants. Heap profiles support `inuse_space`/`inuse_objects` and `alloc_space`/`alloc_objects`; the latter represent cumulative sampled allocation activity, not peak memory. Profiles are estimates. Collect representative profiles separately when possible to reduce interference. For off-CPU problems, use application telemetry, block/mutex profiles or execution traces; none provides a complete distributed latency breakdown on its own. Restrict HTTP profiling endpoints to authorized operators; do not expose them publicly.

**Language guarantee:** `append` reuses backing storage when capacity suffices, otherwise allocates a sufficiently large new underlying array. The growth factor is not specified. A zero-length slice with capacity N can accept N elements without growth. A nil slice and an initialized empty slice can differ observably (e.g. JSON encoding); the example treats only element contents and length as its contract.

**Implementation details:** stack vs heap placement depends on compiler analysis; `-gcflags=-m` can report escape/inlining decisions. Allocation rate is a major influence on GC frequency under comparable conditions, but live heap size, pointer scanning, runtime settings and workload also matter. `B/op` and `allocs/op` are average heap allocation metrics, not retained memory or peak RSS. `ns/op` measures elapsed time per benchmark iteration, not necessarily CPU time. Go 1.24 introduced `testing.B.Loop`; the example uses the older compatible `b.N` idiom because the available compiler is Go 1.23.2.

**Common practice and design judgment:** start with correct idiomatic code, profile representative traffic, choose an improvement, use a focused benchmark, and remeasure the original workload. Preallocation is a useful candidate when output sizes are predictable, not a universal rule. A two-pass filter trades scanning time for exact capacity; reuse introduces ownership and synchronization concerns. The narration's five-percent example is Amdahl-style reasoning under fixed other costs, not a guarantee under changing contention or GC behavior.

## Runnable companion example

Save the following as `episode40_test.go`. The benchmark forces the result to escape via a package-level sink and excludes input construction from subbenchmark timing. It uses a dense input deliberately; it does not model production traffic or concurrent requests.

```go
package perf

import (
	"reflect"
	"testing"
)

func collect(in []int, reserve bool) []int {
	var out []int
	if reserve {
		out = make([]int, 0, len(in))
	}
	for _, n := range in {
		if n > 0 {
			out = append(out, n)
		}
	}
	return out
}

func TestCollect(t *testing.T) {
	for _, reserve := range []bool{false, true} {
		if got := collect([]int{-1, 2, 0, 3}, reserve); !reflect.DeepEqual(got, []int{2, 3}) {
			t.Fatal(got)
		}
		if got := collect([]int{-1, 0}, reserve); len(got) != 0 {
			t.Fatal(got)
		}
	}
}

var sink []int

func BenchmarkCollect(b *testing.B) {
	in := make([]int, 1024)
	for i := range in {
		in[i] = i + 1
	}
	for _, tc := range []struct {
		name    string
		reserve bool
	}{{"grow", false}, {"reserve", true}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				sink = collect(in, tc.reserve)
			}
		})
	}
}
```

Run:

```sh
go test episode40_test.go -bench=. -benchmem -benchtime=100ms -count=3
```

For profiling separately:

```sh
go test episode40_test.go -run='^$' -bench='BenchmarkCollect/grow' -cpuprofile=cpu.prof -benchtime=2s
go tool pprof -top cpu.prof
go test episode40_test.go -run='^$' -bench='BenchmarkCollect/grow' -memprofile=mem.prof -benchtime=2s
go tool pprof -top -alloc_space mem.prof
```

These profile commands are suggested follow-up commands, not yet verified in this review. For real comparisons use longer runs, multiple repetitions, controlled conditions and optionally `benchstat` (golang.org/x/perf).

### Actual verification

Go 1.23.2, linux/amd64. Executed `go test /tmp/episode40_test.go -bench=. -benchmem -benchtime=100ms -count=3` successfully. Actual output:

```text
goos: linux
goarch: amd64
cpu: INTEL(R) XEON(R) PLATINUM 8573C
BenchmarkCollect/grow-5         	    3493	     33899 ns/op	   25208 B/op	      12 allocs/op
BenchmarkCollect/grow-5         	    4792	     33482 ns/op	   25208 B/op	      12 allocs/op
BenchmarkCollect/grow-5         	   10000	     21880 ns/op	   25208 B/op	      12 allocs/op
BenchmarkCollect/reserve-5      	   10000	     16617 ns/op	    8192 B/op	       1 allocs/op
BenchmarkCollect/reserve-5      	   10000	     12768 ns/op	    8192 B/op	       1 allocs/op
BenchmarkCollect/reserve-5      	   13024	     14520 ns/op	    8192 B/op	       1 allocs/op
PASS
ok  	command-line-arguments	1.329s
```

The measured allocation reduction is specific to this toolchain, input, and benchmark. Timing varies substantially across repetitions; do not extrapolate to production. Correctness tests cover mixed input and zero matches by length, not every possible contract.

## Optional hands-on exercise (5–10 minutes)

Change the benchmark input so only every hundredth integer is positive. Compare the two strategies again. Predict that reserving the full capacity still allocates a large array despite returning few results. Add a third variant that counts positive integers first and reserves exactly that number, then fills the result. Test element ordering and length; benchmark dense and sparse input separately. Suggested solution: first loop increments a counter for each positive value, then `make([]int, 0, count)`, followed by the same append loop. Expect reduced reserved capacity for sparse input at the expense of an extra scan. Do not assume which variant wins on elapsed time. This extension was not executed.

## Sources

Official references consulted for research:

- [Go diagnostics](https://go.dev/doc/diagnostics): profile types, tracing, measurement interference.
- [Go garbage collector guide](https://go.dev/doc/gc-guide): allocation rates, GC cost, escape analysis.
- [testing package](https://pkg.go.dev/testing): benchmark iterations, allocation reporting, B.Loop.
- [runtime/pprof](https://pkg.go.dev/runtime/pprof): profile types and collection.
- [Profiling Go programs](https://go.dev/blog/pprof): reading CPU and allocation profiles; historical example, not current runtime guarantees.
- [Go compiler optimizations](https://go.dev/wiki/CompilerOptimizations): escape diagnostics.
- [Python profilers](https://docs.python.org/3/library/profile.html) and [timeit](https://docs.python.org/3/library/timeit.html): profiling versus benchmarking and timing behavior.
- [Go specification, append](https://go.dev/ref/spec#Appending_and_copying_slices): language guarantee; additional reference.

## Editorial and audio review

- Curriculum outcome covered; two fully answered optional listening exercises; realistic trade-offs and three final takeaways.
- Narration is plain spoken paragraphs, without code, URLs, or visual dependencies. Suggested pronunciation: pprof = “P prof”; cProfile = “C profile”; GC = “G C”; P99 = “P ninety-nine”; mutex = “myoo-teks”.
- Status: technically reviewed and benchmark executed; no audio rendered or listening QA performed. Pilot listening feedback was not available for this episode. The local Go toolchain is older than the current documentation; no claim of testing the latest Go release is made.
- Deliverable decision: lesson and review are combined into these technical notes, with the runnable code embedded, to meet the requested two-file format.
