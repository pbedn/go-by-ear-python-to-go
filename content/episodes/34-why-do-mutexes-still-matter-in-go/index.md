{
  "title": "Why Do Mutexes Still Matter in Go?",
  "weight": 34,
  "module": 8,
  "slug": "34-why-do-mutexes-still-matter-in-go",
  "duration": "11:13",
  "duration_label": "11 minutes, 13 seconds"
}

**Track:** Concurrency (episodes 32–36). **Prerequisites:** 32 (goroutines and scheduling), 33 (channels); 31 (context) is useful. **Target:** 10–15 minutes.

## Learning promise and objectives

Curriculum outcome: distinguish channel communication from protecting shared mutable state with locks.

- Explain mutual exclusion, critical sections and invariants.
- Choose between a mutex-protected object and a channel-driven state owner.
- Protect a complete check-and-update operation, including concurrent readers.
- Recognize copied locks, recursive acquisition, excessive lock scope and escaped mutable aliases.

## Technical model

Python developers already have `threading.Lock`, `queue.Queue`, and async coordination. The CPython GIL, when enabled, is not a guarantee of application-level transaction atomicity. Free-threaded CPython also exists. Python's `with lock:` expresses scoped release; Go commonly uses `Lock` immediately followed by `defer Unlock` in short functions.

**Library guarantees:** `sync.Mutex` has an unlocked zero value; competing `Lock` calls wait until acquisition is possible. It must not be copied after first use. A mutex is not associated with a particular goroutine, although keeping acquisition and release together is usually clearer. It is not reentrant. `Unlock` on an unlocked mutex is a run-time error. Ordinary `Lock` has no context parameter. Do not assume fairness or a fixed acquisition order. [1]

**Memory model guarantee:** an earlier unlock of a particular mutex synchronizes before a later successful lock of that same mutex. A channel send synchronizes before completion of its corresponding receive. These relationships can establish happens-before ordering for other memory accesses. Neither mechanism automatically protects arbitrary aliases. [2]

**Language guarantee:** a deferred call executes when its surrounding function returns (including normal panic unwinding). A defer inside a loop is not automatically executed at the end of each iteration. [3]

**Common pattern:** place a private mutex beside private state, use pointer receivers, protect all conflicting accesses with the same mutex, and keep the lock across the entire invariant-preserving operation. Ordinary maps permit concurrent read-only access when no mutation occurs; concurrent mutation requires coordination. A shallow copy of a map, slice or pointer may still expose shared mutable storage. [1, 4]

**Design judgment:** start with a plain mutex for short synchronous state operations, and channels for work dispatch, results, signals, or explicit state ownership. A dedicated owner goroutine can serialize richer state transitions, but needs request/reply, cancellation and shutdown protocols. A channel can also implement mutual exclusion, but often adds unnecessary protocol complexity. Neither mechanism is universally faster. [5, 6]

`sync.RWMutex` permits multiple readers or one writer. It cannot be upgraded or downgraded directly; recursive read locking is unsafe because a waiting writer can block additional readers. Start with `Mutex` unless measurement and workload justify the extra complexity. Atomics can suit independent counters but do not automatically protect multi-field invariants. [1, 7]

## Runnable companion example

Two goroutines compete for one unit of inventory. The mutex protects the check and decrement as one operation; the channel transports results. The wait group accounts for workers before the channel is closed. The buffer holds both possible results, so waiting before draining cannot block these two sends. In a larger or unbounded workflow, consume concurrently or design capacity carefully.

```go
package main

import (
	"fmt"
	"sync"
)

type Inventory struct {
	mu    sync.Mutex
	stock int
}

func (i *Inventory) Reserve() bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.stock == 0 {
		return false
	}
	i.stock--
	return true
}
func (i *Inventory) Remaining() int { i.mu.Lock(); defer i.mu.Unlock(); return i.stock }
func main() {
	i := Inventory{stock: 1}
	results := make(chan bool, 2)
	var wg sync.WaitGroup
	for n := 0; n < 2; n++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- i.Reserve() }()
	}
	wg.Wait()
	close(results)
	count := 0
	for ok := range results {
		if ok {
			count++
		}
	}
	fmt.Printf("successful reservations: %d; remaining: %d\n", count, i.Remaining())
	if count != 1 || i.Remaining() != 0 {
		panic("invariant violated")
	}
}
```

Save as `main.go`, then run `go run -race main.go`.

### Counterexample (intentionally wrong; do not adopt)

```go
func (i *Inventory) BadReserve() bool {
    i.mu.Lock()
    available := i.stock > 0
    i.mu.Unlock()
    if !available { return false }
    i.mu.Lock()
    defer i.mu.Unlock()
    i.stock--
    return true
}
```

Every stock access here is locked, but both callers can observe availability before either decrements. Both can succeed and stock can become negative. This is a logical race, not necessarily a data race. The race detector is not a general invariant checker.

## Optional practice (5–10 minutes)

Add a `Restock(n int) bool` method accepting only positive quantities; for this exercise assume totals cannot overflow `int`. Start two reservation goroutines after adding one unit to an empty inventory. Assert exactly one success and zero remaining. Then extend the program to 100 workers and 20 units; change the channel capacity to 100 and expect 20 successes and zero remaining.

Suggested implementation:

```go
func (i *Inventory) Restock(n int) bool {
    if n <= 0 { return false }
    i.mu.Lock()
    defer i.mu.Unlock()
    i.stock += n
    return true
}
```

The extension is provided as practice, not claimed executed.

## Sources and verification

Official references consulted:

1. Go `sync` package: https://pkg.go.dev/sync
2. Go memory model: https://go.dev/ref/mem
3. Go specification, defer: https://go.dev/ref/spec#Defer_statements
4. Go FAQ, maps and concurrency: https://go.dev/doc/faq
5. Go Wiki, mutex or channel: https://go.dev/wiki/MutexOrChannel
6. Effective Go, concurrency: https://go.dev/doc/effective_go#concurrency
7. Go concurrency review guidance: https://go.dev/wiki/CodeReviewConcurrency
8. Python threading: https://docs.python.org/3/library/threading.html
9. Python free threading: https://docs.python.org/3/howto/free-threading-python.html
10. Go race detector: https://go.dev/doc/articles/race_detector

## Review / QA

- Go toolchain: `go1.23.2 linux/amd64` (installed locally; not claimed latest).
- Executed `go run -race /tmp/ep34.go` on the exact companion program above. Exit 0; output: `successful reservations: 1; remaining: 0`. No race report in this run; not proof of all schedules.
- Counterexample and practice extension reviewed by reasoning, not executed.
- Audio script: two optional answered mental exercises; no code, URLs, or visual dependencies. Pronunciation: mutex = MYOO-teks; goroutine = go-roo-TEEN; GIL = gil (or spell G-I-L); invariant = in-VAIR-ee-unt.
- Status: technically reviewed; written audio QA only. No TTS rendering or listening test performed. No benchmark or performance ranking claimed.
- Editorial decision: combine lesson and review into this technical-notes file to meet the requested two-file format; executable example embedded rather than delivered separately.
