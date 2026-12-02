{
  "title": "What Is a Data Race and How Do You Detect It?",
  "weight": 36,
  "module": 8,
  "slug": "36-data-race-detection",
  "duration": "11:20",
  "duration_label": "11 minutes, 20 seconds"
}

Module 8: Concurrency in Depth. Prerequisites: episodes 32–35 (goroutines, channels, mutexes, lifecycle). Forward connection: episode 37, testing.

**Curriculum outcome:** Explain race conditions, synchronization, the race detector, and basic memory-order intuition.

## Learning objectives

- Identify conflicting accesses to shared storage and distinguish data races from broader race conditions.
- Explain happens-before and why completion, mutual exclusion and publication serve different purposes.
- Choose locks, atomic operations or single-owner state according to the invariant.
- Run and interpret the race detector without treating a clean report as proof of correctness.

## Technical model

**Language guarantee:** The Go memory model defines conflicting accesses as a read/write or write/write pair on the same location that is unordered by happens-before, with at least one non-synchronizing access. Happens-before is the transitive closure of sequenced-before and synchronized-before. Two reads alone do not conflict. Race-free executions have sequentially consistent memory behavior; this is not determinism. A plain increment is not guaranteed atomic. Racy Go programs are erroneous, although Go imposes some constraints on implementations rather than granting unrestricted undefined behavior. Multiword data can suffer inconsistent reads.

**Synchronization contracts:** A send is synchronized before completion of its matching receive; a close is synchronized before a receive that returns zero because the channel is closed. For a mutex, an earlier unlock is synchronized before a later successful lock. A wait group's Done synchronizes before the return of a Wait it unblocks. None of these guarantees makes unrelated accesses automatically safe. Publishing a pointer does not protect subsequent mutation of the pointee. All concurrent accesses to an atomic counter should use the atomic API; Go atomic operations are sequentially consistent.

**Python comparison:** Conventional CPython's GIL does not guarantee atomicity of arbitrary multi-step transactions. Free-threaded builds exist from Python 3.13 onward. Async tasks may also have logical races across suspension points. Python locks and queues remain appropriate tools; avoid claiming all Python increments necessarily race or that the GIL is a Python language guarantee.

**Design judgment:** Start with the simplest ownership model that protects the invariant. Use a mutex for related state; consider atomics for independent counters or immutable snapshot publication. Single-owner aggregation can simplify sharing but introduces communication and lifecycle costs. Measure before optimizing contention.

## Runnable example

Save as `examples.go`. The argument selects the mutex-protected branch; without it the program intentionally races. The final read is after both workers finish, but that does not order the workers' increments with respect to each other.

```go
package main

import (
	"fmt"
	"os"
	"sync"
)

func main() {
	var n int
	var mu sync.Mutex
	var wg sync.WaitGroup
	safe := len(os.Args) > 1
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				if safe {
					mu.Lock()
				}
				n++
				if safe {
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println(n)
}
```

```sh
go run -race examples.go       # intentionally unsafe
go run -race examples.go safe  # protected
```

Actual verification, Go 1.23.2 linux/amd64, using `/tmp/race36.go` (same program before gofmt):

- `go run -race /tmp/race36.go`: printed `2000`, reported two data races, underlying program exit status 66; go command returned 1.
- `go run -race /tmp/race36.go safe`: printed `2000`, no race report, exit status 0.

The unsafe result is especially instructive: correct arithmetic output did not imply correct synchronization. Exact race counts and output can differ on later runs.

## Optional practice (5–10 minutes)

Replace the counter with `atomic.Int64` from `sync/atomic`; remove the mutex and the safe flag. Use `n.Add(1)` in each worker and `n.Load()` in the final print. Keep the wait group. Expected result: 2000, no race report on this path. Then consider a configuration with two fields: separate atomic updates cannot guarantee a coherent snapshot. Protect both fields with one mutex or publish a complete immutable snapshot atomically. The atomic variant is a suggested exercise, not an executed test.

## Race detector workflow

`go test -race ./...` from a module root; `go build -race` for representative integration workloads. Reports identify conflicting accesses and goroutine creation stacks. The detector is dynamic: only executed paths can reveal races. It adds time and memory overhead and has platform/toolchain requirements (consult the official documentation). It does not prove business invariants, absence of deadlocks, or leak freedom. Avoid adding sleeps to mask missing synchronization.

## Official sources

- [Go memory model](https://go.dev/ref/mem) — formal definition, DRF-SC, synchronization and publication.
- [Go data race detector](https://go.dev/doc/articles/race_detector) — command flags, reports, coverage and overhead.
- [sync package](https://pkg.go.dev/sync) — mutex and wait group contracts.
- [sync/atomic package](https://pkg.go.dev/sync/atomic) — atomic operations and ordering.
- [Python threading documentation](https://docs.python.org/3/library/threading.html) — GIL and free-threaded builds.

## Review and production notes

- Technical: official memory model, race detector and Python threading docs consulted; counter example executed on the installed Go version, not claimed to be the latest release. No benchmark or comprehensive correctness proof attempted.
- Audio: plain spoken paragraphs, two optional answered exercises, three closing takeaways, next-episode connection. 2,006 words; approximately 13–15 minutes at 140–155 words/minute, depending on pauses.
- Pronunciation: goroutine (go-roo-teen), GIL (gill), mutex (myoo-teks), atomic (uh-tom-ik), happens-before (ordinary words).
- Editorial: lesson and review combined here to honor the requested two-file format; example embedded rather than delivered separately.
- Status: technically reviewed, text reviewed; audio not rendered or listening-tested. Pilot feedback was not available in this task.
