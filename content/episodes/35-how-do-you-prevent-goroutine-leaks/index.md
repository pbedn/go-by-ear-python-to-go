{
  "title": "How Do You Prevent Goroutine Leaks?",
  "weight": 35,
  "module": 8,
  "slug": "35-how-do-you-prevent-goroutine-leaks",
  "duration": "10:52",
  "duration_label": "10 minutes, 52 seconds"
}

**Module 8: Concurrency.** Prerequisites: 31 (context), 32 (goroutines), 33 (channels), 34 (mutexes). Target: 10–15 minutes.

**Learning promise:** Design concurrent work with a defined owner, a way to stop, and an observable completion point.

## Objectives

- Identify abandoned goroutines and distinguish them from intentional background workers.
- Propagate cancellation and deadlines through every potentially blocking stage.
- Distinguish cancellation from joining and use a wait group correctly.
- Decide when bounded buffering or a service-owned worker is an appropriate alternative.

## Technical model

| Classification | Explanation |
|---|---|
| Language guarantee | A `go` statement starts independent execution; it does not implicitly join at function return. Returning from `main` terminates the program without waiting for other goroutines. |
| Language guarantee | An unbuffered send requires a corresponding receive; a buffered send needs available capacity. A `select` chooses among ready communications without cancellation priority. |
| Library contract | `context.WithCancel` and `WithTimeout` provide cancellation signals. `CancelFunc` does not wait for work to finish. `ctx.Err()` reports cancellation or deadline expiry once canceled. |
| Library contract | `sync.WaitGroup.Wait` blocks until the registered counter reaches zero. Register before launching work; arrange `Done` after cleanup. Do not copy a wait group after use. |
| Runtime behavior | Blocked goroutines consume resources and may retain reachable heap data. Do not depend on garbage collection to terminate abandoned work. |
| Design recommendation | Give every goroutine a lifecycle owner and a termination/completion contract. This is not a compiler-enforced ownership system. |

Python comparison: `asyncio.create_task` returns an explicit task object; cancellation requests delivery of `CancelledError` at a suitable opportunity. It can be suppressed. `TaskGroup` (Python 3.11+) waits for its tasks and normally cancels siblings when a task raises a non-cancellation exception. Go's bare `go` statement has no equivalent implicit scope. A context and a completion mechanism provide separate pieces of this behavior. `WaitGroup` alone neither cancels work nor propagates errors.

## Running example: first available answer

The broken pattern is an unconditional `results <- v` in each of two workers when the receiver reads only one result. In an ongoing process, the other worker cannot finish unless another receiver appears. The example below fixes that particular leak by making the send cancellable and joining both workers on every return path.

Copy this complete program into `examples.go` and run `go run examples.go`.

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func first(parent context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(parent, time.Second)
	results := make(chan int)
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	for _, value := range []int{10, 20} {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			select {
			case results <- v:
			case <-ctx.Done():
			}
		}(value)
	}
	select {
	case v := <-results:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func main() {
	for i := 0; i < 1000; i++ {
		v, err := first(context.Background())
		if err != nil || (v != 10 && v != 20) {
			panic("unexpected result")
		}
	}
	fmt.Println("1000 searches completed and joined")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// Both result and cancellation can be ready: either outcome is valid.
	v, err := first(ctx)
	if err != context.Canceled && !(err == nil && (v == 10 || v == 20)) {
		panic("unexpected cancellation result")
	}
	fmt.Println("canceled parent handled")
}
```

The integer values represent already-computed answers; this is deliberately not a network client. In real code, the computation itself must also respect cancellation. The deferred closure calls cancel before waiting. A one-shot send has a finite exit path once cancellation is observable. No channel close is necessary here: nobody ranges over `results`, and all senders are accounted for. If multiple producers feed a consumer that ranges over results, a coordinator can wait for all producers and then close the results channel. A receiver must not close a channel merely to stop active senders; sending on a closed channel panics.

A canceled parent can race with a ready result, so the example accepts either outcome. If an API needs stricter cancellation semantics, define them explicitly; checking `ctx.Err()` before accepting a result reduces some races but cannot make cancellation and arbitrary side effects atomic.

## Practical review checklist

- **Blocking input/output:** use `select` with `ctx.Done()` or another termination mechanism. When receiving from a channel that can close, check the receive's `ok` result.
- **External calls:** pass context to context-aware APIs, e.g. `http.NewRequestWithContext`. A wrapper that times out waiting for an uncancellable dependency does not stop that dependency. Avoid repeatedly spawning such wrappers without bounded ownership.
- **CPU work:** check cancellation between bounded units; neither context nor scheduler preemption kills arbitrary computation.
- **Buffers:** capacity two is sufficient for two one-shot sends into an initially empty channel. It is not a general solution for indefinite streams.
- **Cleanup:** call returned cancel functions even after success. Avoid deferring per-iteration cancellations until the end of an indefinitely running loop.
- **Service shutdown:** bound admission and concurrency; define drain versus cancel behavior, error reporting, and completion tracking. A durable queue may be necessary if work must survive process failure.
- **Diagnostics:** inspect goroutine profiles (`pprof.Lookup("goroutine").WriteTo(os.Stderr, 2)`) and trends in `runtime.NumGoroutine()`. A raw count alone does not establish a leak; inspect stacks and workload. The race detector is not a general leak detector.

## Optional hands-on practice (5–10 minutes)

Modify the example so a worker blocks waiting for a job rather than sending a result. Create a cancellable context and wait for an explicit completion notification after cancellation. Suggested solution:

```go
func worker(ctx context.Context, jobs <-chan int, done chan<- struct{}) {
    defer close(done)
    for {
        select {
        case <-ctx.Done():
            return
        case _, ok := <-jobs:
            if !ok {
                return
            }
        }
    }
}
```

Call it with an open, empty `jobs` channel and a fresh `done` channel. Cancel the context, then receive from `done`. Repeat using a closed `jobs` channel and no explicit cancellation until cleanup. Both runs should complete. Use a test timeout as a failure guard rather than treating a sleep as proof of completion. This additional exercise snippet was reviewed but not executed.

## Official sources and verification

Checked 2026-12-01:

- [Go specification: go statements, channels, select and program execution](https://go.dev/ref/spec#Go_statements) — language semantics; [select](https://go.dev/ref/spec#Select_statements) specifically establishes selection among ready cases.
- [Go blog: Pipelines and cancellation](https://go.dev/blog/pipelines) — abandoned sends, retention of resources, bounded buffering, upstream cancellation.
- [context package](https://pkg.go.dev/context) — deadlines, cancellation, `Done`, `Err`, and cancel-function contract.
- [sync package](https://pkg.go.dev/sync#WaitGroup) — wait group lifecycle and Add/Done pattern.
- [net/http Request.Context](https://pkg.go.dev/net/http#Request.Context) — request lifetime and context-aware HTTP operations.
- [runtime/pprof](https://pkg.go.dev/runtime/pprof) — goroutine stack profiling.
- [Python asyncio tasks](https://docs.python.org/3/library/asyncio-task.html) — task cancellation and task-group semantics.

## Review and production status

- **Executed:** `gofmt -w /tmp/ep35.go` and `go run /tmp/ep35.go` using installed Go 1.23.2 linux/amd64. Output:

  ```text
  1000 searches completed and joined
  canceled parent handled
  ```

  The example is embedded verbatim above. The available compiler is older than the current documentation version; no claim of execution on a current supported release. The exercise, network behavior, and diagnostic snippets were not executed. The repeat run checks the result and completion path, not every possible schedule or production failure.
- **Editorial:** covers all four curriculum outcomes; two answered mental exercises; realistic trade-offs; three closing takeaways; connection to Episode 36.
- **Audio:** plain paragraphs, no code or links, optional screen-free exercises. Approximately 2,035 words; about 14–15 minutes at 145–155 words/minute with brief reflective beats. Actual duration depends on delivery.
- **Pronunciation:** goroutine = go-roo-teen; asyncio = a-sync I-O; nil rhymes with fill. Read wait group as two words.
- **Status:** technically reviewed, script reviewed; audio not rendered or listened to. Two-file packaging combines lesson and review here, with runnable code embedded rather than supplied separately.
