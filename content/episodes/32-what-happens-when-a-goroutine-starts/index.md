{
  "title": "What Happens When a Goroutine Starts?",
  "weight": 32,
  "module": 8,
  "slug": "32-what-happens-when-a-goroutine-starts",
  "duration": "11:21",
  "duration_label": "11 minutes, 21 seconds"
}

Go by Ear · Module 8: Concurrency in Depth · 10–15 minutes

**Curriculum outcome:** Understand cooperative and preemptive scheduling at a high level, blocking, and practical lifecycle issues.

**Prerequisites:** Episode 18 (goroutines versus Python threads and asyncio), Episode 19 (concurrency coordination), Episode 31 (context). No scheduler internals assumed.

## Lesson objectives

- Distinguish a goroutine, an OS thread, and a runtime execution slot.
- Explain creation, runnable/running/waiting states, and common blocking mechanisms.
- Contrast cooperative scheduling opportunities with asynchronous preemption.
- Separate scheduling, cancellation, and explicit completion; choose bounded concurrency when appropriate.

## Technical teaching notes

| Classification | Explanation |
|---|---|
| Language guarantee | `go f(x)` evaluates the function value and arguments in the caller, then invokes the function concurrently. Return values are discarded; the statement provides no task handle. The caller does not wait for completion. [1] |
| Language guarantee | Returning from `main` terminates the program without waiting for other goroutines. Their deferred cleanup is not assured. [1] |
| Memory-model guarantee | The launch is synchronized before the new goroutine begins; goroutine termination alone does not establish synchronization with another goroutine. Use explicit synchronization for results. [2] |
| Runtime implementation | G is goroutine state, M is an OS thread, P is the runtime execution resource needed for ordinary Go code. A P is not a physical core. Goroutines may migrate across threads; thread affinity is a specialized exception (`runtime.LockOSThread`). [3, 4] |
| Runtime API | `GOMAXPROCS` limits threads simultaneously executing user-level Go code, not total threads or goroutines. Defaults may depend on Go version and available CPU resources. [4] |
| Runtime implementation | Goroutine stacks start small and grow; no fixed stack-size promise is made. Runnable work is scheduled using queues and work redistribution. [3, 5] |
| Runtime implementation | Waiting on a channel or timer can park a goroutine. Network polling can park a goroutine while waiting for socket readiness. A blocking system call may instead occupy an OS thread while its execution resources become available to another thread. Exact behavior depends on the operation/platform. [3, 6] |
| Runtime implementation | Cooperative checks and asynchronous preemption coexist. Go 1.14 introduced asynchronous goroutine preemption; interruptions require safe execution points and have platform limitations. No general strict fairness or latency guarantee follows. [7, 8] |
| Library contract | A `WaitGroup` waits for registered work; cancellation via `context` is a signal, not a join or a forced kill. [9, 10] |
| Design judgment | Bound concurrent work based on actual resource constraints; prefer explicit lifetimes and synchronization to timing assumptions. Measure before optimizing scheduling. |

### Python comparison

An asyncio event loop schedules one task at a time; tasks can cooperate by suspending on incomplete awaitables. An await expression need not suspend. CPU-heavy work on the loop thread can delay other tasks. Python also supports OS threads and process pools. Conventional GIL-enabled CPython limits parallel Python execution, whereas free-threaded builds can execute Python code in parallel. Asyncio TaskGroup gives a structured scope for task completion and error handling; a bare Go launch does not. This comparison concerns ordinary asyncio behavior, not all Python concurrency implementations. [11, 12]

### Misconceptions and trade-offs

- A newly launched goroutine is not guaranteed to run before the next statement in its caller.
- A runnable goroutine is eligible for CPU time, not necessarily running.
- Sleeping or waiting for I/O is not equivalent to spending CPU time in a busy loop.
- A preempted goroutine is still alive. Scheduler fairness, application cancellation and memory synchronization are separate concerns.
- A goroutine per request can simplify code, but memory, file descriptors, external service limits and cleanup remain real costs. An explicit task scope in Python can make ownership easier to see.
- `time.Sleep` is useful for actual delays, not for proving another goroutine has finished.

## Runnable companion example

Save as `examples.go`. The example sets a single execution slot and makes completion ordering explicit. It does not rely on any timing threshold or prove a particular scheduling algorithm.

```go
package main

import (
    "fmt"
    "runtime"
    "sync"
)

func main() {
    runtime.GOMAXPROCS(1)
    gate := make(chan struct{})
    var wg sync.WaitGroup
    wg.Add(1)
    go func() {
        defer wg.Done()
        <-gate
        fmt.Println("worker completed")
    }()
    fmt.Println("main releases worker")
    close(gate)
    wg.Wait()
    fmt.Println("joined")
}
```

Expected output:

```text
main releases worker
worker completed
joined
```

The channel gates the worker; the wait group establishes completion. The scheduler may choose the worker before or after the gate closes. In this example the gate closes before `Wait`, so it demonstrates coordination rather than proving that the worker actually parked in a given execution. A single execution slot is sufficient for both goroutines to progress. Register work before launching it so a concurrent `Wait` cannot incorrectly observe a zero count.

### Optional after-listening challenge (5–10 minutes)

Replace the gate with a cancellable context. Have the worker wait on `ctx.Done()` and report completion. The main goroutine should cancel and then wait. Predict why removing `wg.Wait()` invalidates the final-message ordering.

Suggested solution (complete independent program):

```go
package main

import (
    "context"
    "fmt"
    "sync"
)

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    var wg sync.WaitGroup
    wg.Add(1)
    go func() {
        defer wg.Done()
        <-ctx.Done()
        fmt.Println("worker stopped")
    }()
    cancel()
    wg.Wait()
    fmt.Println("all work accounted for")
}
```

Expected output: `worker stopped`, then `all work accounted for`. Cancel may happen before the worker begins; receiving from the closed Done channel still succeeds. The worker must actually observe cancellation. For more complex tasks, cleanup belongs before the completion signal.

## Official sources

Accessed December 1, 2026. Runtime implementation sources describe the standard implementation, not portable language contracts.

1. [Go specification — Go statements](https://go.dev/ref/spec#Go_statements) and [program execution](https://go.dev/ref/spec#Program_execution).
2. [Go memory model — goroutine creation and destruction](https://go.dev/ref/mem).
3. [Runtime HACKING — Gs, Ms, Ps; scheduler interaction](https://go.dev/src/runtime/HACKING).
4. [runtime package — GOMAXPROCS and LockOSThread](https://pkg.go.dev/runtime).
5. [Go FAQ — goroutines and stacks](https://go.dev/doc/faq).
6. [Runtime network poller source](https://go.dev/src/runtime/netpoll.go).
7. [Go 1.14 release notes — runtime](https://go.dev/doc/go1.14#runtime).
8. [Runtime preemption source — safe points](https://go.dev/src/runtime/preempt.go).
9. [sync.WaitGroup](https://pkg.go.dev/sync#WaitGroup).
10. [context package](https://pkg.go.dev/context).
11. [Python asyncio coroutines and tasks](https://docs.python.org/3/library/asyncio-task.html).
12. [Python threading — GIL and performance considerations](https://docs.python.org/3/library/threading.html).

## Production and review

- Project curriculum and editorial guidelines consulted directly. No curriculum changes.
- Narration: 1,979 words, approximately 13–15 minutes at 135–155 words/minute, excluding unusually long pauses. Slightly above the usual 1,950-word guideline; retained to preserve the scheduling and lifecycle distinctions.
- Two optional listening exercises with immediate explanations; no screen interaction, code blocks, citations or producer notes in the script.
- Pronunciation: goroutine (GO-roo-teen), preemption (pree-EMP-shun), G/M/P (individual letters), GOMAXPROCS (go max procs), asyncio (ay-sync eye-oh), CPython (see Python).
- Verification: the first companion example was run using `go run /tmp/ep32.go` on Go 1.23.2 linux/amd64, with the expected three output lines and exit status 0. This environment has an older toolchain; no latest-release execution is claimed. No benchmark or scheduling-order proof is claimed.
- Practice solution also executed using `go run /tmp/ep32practice.go` on the same toolchain; expected two lines, exit status 0.
- Audio: editorial text review only; TTS rendering, actual listening, pronunciation validation and approval remain pending.
- Artifact decision: lesson and review are combined into this technical-notes file; runnable code is embedded rather than shipped separately, to honor the requested two-file delivery.
- Status: technically reviewed; not audio-approved.
