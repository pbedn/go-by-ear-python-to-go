{
  "title": "What Do Go Formatting, Vetting, and Tooling Buy You?",
  "weight": 39,
  "module": 9,
  "slug": "39-go-formatting-vetting-and-tooling",
  "duration": "11:09",
  "duration_label": "11 minutes, 9 seconds"
}

**Go by Ear · Module 9: Engineering Practices and Tooling**  
**Target:** 10–15 minutes · **Prerequisites:** Episodes 34–37 (mutexes, lifecycle, races, testing); Episode 38 provides additional engineering context.

## Learning promise

Use the standard Go toolchain to establish a repeatable workflow and select the right diagnostic tool for a particular engineering question.

Curriculum outcome: Understand `gofmt`, `go vet`, race detection, profiling entry points, and standardized workflows.

After listening, learners should be able to:

1. Explain why canonical formatting reduces team coordination costs.
2. Distinguish compiler checks, vet diagnostics, and test assertions.
3. Explain what race detection can establish and what a clean run cannot establish.
4. Identify CPU, memory, and contention profiling entry points.
5. Assemble an appropriate development and CI workflow without confusing correctness checks with performance measurements.

## Mental model and trade-offs

The Python intuition is that projects choose their own development stack. Python has built-in testing and profiling tools, and mature third-party formatters and analyzers can offer a similarly standardized workflow. Go makes a shared baseline readily available through its distribution. The benefit is fewer decisions to coordinate, not the elimination of project-specific requirements.

| Tool | Question | Important limit |
|---|---|---|
| `gofmt` | Does the code follow the formatter's layout? | Does not establish readability of architecture or correctness |
| `go build` | Can this target be built? | Does not prove business logic |
| `go vet` | Does code contain recognized suspicious patterns? | Incomplete analysis, possible false positives |
| `go test` | Do the selected tests pass? | Coverage and assertions determine evidence |
| `go test -race` | Were data races detected in exercised execution? | Cannot prove race freedom or detect every concurrency bug |
| `go tool pprof` | What costs appear in collected profile data? | Sampling, workload and instrumentation affect interpretation |

### Formatting and static checks

**Tool behavior:** `gofmt file.go` prints formatted source; `gofmt -w file.go` writes it back. `gofmt -l file.go` lists files requiring formatting. `go fmt ./...` applies the formatter to packages selected by the pattern. `gofmt` is not an import dependency resolver; `goimports` is a separate tool. Formatter output may evolve with the toolchain.

**Common practice:** format on save; enforce a clean formatting check in CI. A formatter's output is not itself a language requirement. Pin a suitable Go toolchain for reproducibility.

**Tool behavior:** the compiler accepts a variadic `fmt.Printf` argument of type string even when the format verb expects an integer. Vet has specialized checks for recognized formatting calls, among other analyzers. Ordinary `go test` invokes a high-confidence subset of vet checks by default; explicit `go vet ./...` invokes the default vet checks over the selected packages. The precise analyzer set can evolve. Neither tool is a general proof system.

### Race detection

**Memory-model guarantee:** conflicting accesses to shared memory, at least one a write, require appropriate ordering (or suitable atomic operations). A wait group can synchronize completed worker operations with the waiting goroutine, but does not serialize workers against each other. A mutex can establish ordering between protected critical sections.

**Tool behavior:** `-race` instruments a supported build and detects races during execution. Reports identify conflicting accesses and relevant goroutine stacks. A passing test assertion can coexist with a race report. Race-free programs can still deadlock or violate higher-level invariants. The detector has significant time and memory overhead and platform/toolchain requirements; consult its official documentation for the supported combinations.

### Profiling entry points

**Tool behavior:** CPU profiles sample CPU activity, rather than total request wall-clock latency. Heap profiles distinguish live allocation estimates (`inuse_space`, `inuse_objects`) from cumulative allocation estimates (`alloc_space`, `alloc_objects`). The latter include objects that have already been collected. Memory profiles are sampled, not an exact allocation ledger.

- Test and benchmark flags: `-cpuprofile`, `-memprofile`, `-blockprofile`, `-mutexprofile`.
- Standalone program: `runtime/pprof.StartCPUProfile`, `StopCPUProfile`, and `WriteHeapProfile`.
- Running HTTP service: `net/http/pprof` handlers, commonly under `/debug/pprof/`. Importing the package registers handlers on the default HTTP mux; do not inadvertently expose that mux on a public listener. Use a protected administrative interface and appropriate access controls.
- Analysis: `go tool pprof -top cpu.prof` or interactive pprof; `-alloc_space` selects cumulative allocated bytes in a memory profile. Block/mutex profiling requires suitable sampling settings; the runtime and test flags provide controls.

**Design judgment:** start with a concrete symptom and choose evidence accordingly. A slow request may be waiting on I/O rather than using CPU. Use an uninstrumented normal build for performance comparisons; collect diagnostics separately where possible. Profiling itself can perturb execution. Do not equate time spent in a function with a mandate to optimize it.

## Runnable companion example

Create a fresh directory, run `go mod init example.com/tooling`, and save this as `counter_test.go`. No external dependencies are required.

```go
package tooling

import (
	"sync"
	"testing"
)

func count() int {
	n := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				mu.Lock()
				n++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return n
}
func TestCount(t *testing.T) {
	if got := count(); got != 2000 {
		t.Fatalf("got %d", got)
	}
}
func BenchmarkCount(b *testing.B) {
	for i := 0; i < b.N; i++ {
		count()
	}
}
```

Run from that module directory:

```sh
gofmt -w counter_test.go
gofmt -l counter_test.go
go vet ./...
go test ./...
go test -race ./...
go test -run '^$' -bench . -benchtime=100ms -cpuprofile cpu.prof -memprofile mem.prof
go tool pprof -top cpu.prof
go tool pprof -top -alloc_space mem.prof
```

The benchmark deliberately uses the traditional `b.N` loop for compatibility with the available Go toolchain. It includes goroutine creation, synchronization and counting; it is not an isolated measurement of mutex overhead. The short profiling interval is for demonstrating mechanics, not drawing performance conclusions. A realistic profile needs a suitable duration and representative workload.

### Optional exercise (5–15 minutes)

1. Remove the mutex declaration and the two lock/unlock calls. Leave the wait group in place. Run ordinary tests, then race-enabled tests. Predict why the final count alone cannot establish correctness.
2. Restore the original code. As a separate experiment, create `bad.go` with the following content:

```go
package tooling

import "fmt"

func bad() {
    fmt.Printf("%d", "text")
}
```

3. Run `go build ./...` and `go vet ./...`. The build can succeed while vet reports the format mismatch. Replace `%d` with `%s`, or remove `bad.go`. Run the original test and profile workflow again.

**Solution:** The mutex-protected implementation above orders increments; waiting joins the workers. Changing the printing verb to `%s` matches the argument type. Neither an ordinary test pass nor a clean vet result alone is evidence of race freedom.

## Suggested team workflow

- On save: formatting.
- Pull request: formatting check, explicit vet, ordinary tests, target build as needed.
- CI: race-enabled tests on a supported environment, with sufficient exercised concurrency; additional integration or security checks according to project risk.
- Performance investigation: representative benchmarks or service workload, separate profiling runs, comparison against a baseline.

`./...` selects packages recursively subject to Go's package-pattern rules; it does not automatically cover separate nested modules or every build-tag/platform combination. CI should target relevant configurations explicitly.

## Sources and claim verification

Official documentation consulted on 2026-12-01:

- [gofmt command](https://pkg.go.dev/cmd/gofmt) and [Go formatting rationale](https://go.dev/blog/gofmt) — canonical formatting and command behavior.
- [Go command](https://pkg.go.dev/cmd/go) — package patterns, test flags, vet integration, profiling flags.
- [Vet command](https://pkg.go.dev/cmd/vet) — purpose and analyzer scope.
- [Race detector](https://go.dev/doc/articles/race_detector) and [Go memory model](https://go.dev/ref/mem) — dynamic coverage, report semantics, synchronization, overhead.
- [Diagnostics](https://go.dev/doc/diagnostics), [runtime/pprof](https://pkg.go.dev/runtime/pprof), and [net/http/pprof](https://pkg.go.dev/net/http/pprof) — profile types and collection entry points.
- [Python unittest](https://docs.python.org/3/library/unittest.html) and [Python profiling](https://docs.python.org/3/library/profile.html) — Python standard tooling comparison.

## Review and verification log

**Executed:** Go 1.23.2, linux/amd64, local environment. This is older than the current documentation version; no claim is made of testing on the latest Go release. All demonstrated commands use established features.

| Actual command or experiment | Observed result |
|---|---|
| `gofmt -w counter_test.go` | Formatted source successfully |
| `go vet ./...` (original) | Exit success, no diagnostic |
| `go test ./...` | PASS, 0.002s |
| `go test -race ./...` | PASS, 1.009s |
| Benchmark with CPU and memory profile flags above | PASS; both profile files created |
| `go tool pprof -top cpu.prof` | Readable CPU profile, 120ms of samples |
| `go tool pprof -top -alloc_space mem.prof` | Readable allocation profile |
| Remove mutex declaration, lock and unlock; `go test -race ./...` | `WARNING: DATA RACE`, conflicting reads/writes in worker code |
| Add mismatched `bad.go`; `go build ./...` | Build succeeded |
| `go vet ./...` with `bad.go` | Reported wrong string type for `%d` |

The memory profile included profiler-related allocations, illustrating why short, combined-profile runs should not be used for precise application performance conclusions. No performance superiority or speedup is claimed. HTTP and standalone runtime profiling entry points were checked against documentation but not executed. The optional `%s` correction is straightforward but was not separately executed; the bad file was removed after the experiment.

**Editorial:** Curriculum outcome retained. Narration uses a request-counter investigation, two answered optional mental exercises, balanced Python comparison, and three closing takeaways with a transition to Episode 40. Prerequisite references connect to the curriculum rather than asserting exact prior narration wording.

**Audio:** Text-only review; no visual dependencies, code fences, commands requiring listener interaction, or URLs in narration. Pronunciation guide: `gofmt` = “go fmt” (say “go format” if TTS struggles), `vet` as in veterinary, `pprof` = “pee prof”, `cProfile` = “see profile”, `CI` = “see eye”, `mutex` = “myoo-teks”. Actual TTS pronunciation and pacing have not been verified.

**Status:** Technically reviewed; audio rendering and listening approval pending. The requested two-file format combines lesson, example and review into these technical notes rather than creating separate example and review files.

**Length:** 1,945 spoken words by whitespace count; approximately 12.5–13.9 minutes at 140–155 words per minute, before any extended pauses.
