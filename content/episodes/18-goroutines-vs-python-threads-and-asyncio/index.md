{
  "title": "What Makes Goroutines Different from Python Threads and Asyncio?",
  "weight": 18,
  "module": 5,
  "slug": "18-goroutines-vs-python-threads-and-asyncio",
  "duration": "13:48",
  "duration_label": "13 minutes, 48 seconds"
}

Go by Ear · Track A · Module 5 — First Steps into Concurrency and Real Programs

**Learning promise:** Reason about independent execution, scheduling, and goroutine ownership without confusing concurrency with parallelism.

**Prerequisites:** Episode 13 (functions), 15 (errors), 16 (defer), 17 (toolchain). Next: 19 (channels); deeper treatment in 31–36.

## Objectives

- Distinguish concurrency from parallelism, including on one execution slot.
- Explain how goroutines differ from OS threads and asyncio tasks.
- Predict what happens at launch, return, and process exit.
- Recognize completion, result delivery, cancellation, and resource limits as separate concerns.

## Technical model and guarantees

### Language guarantees

A `go f(x)` statement evaluates the function value and arguments in the calling goroutine, then starts the invocation independently. It does not await completion or produce a join handle; return values are discarded. The invoked function's termination ends that goroutine. The order in which independently launched functions execute is not specified. Returning from `main` terminates the program without joining other goroutines. Goroutines share the process address space; arguments follow ordinary Go value semantics, not deep-copy semantics. Shared mutable state needs appropriate synchronization.

### Runtime implementation

The standard Go runtime multiplexes goroutines over OS threads. Goroutines have growable stacks; exact sizes, scheduling costs, and implementation structures are not language promises. Runtime-managed network polling can park a waiting goroutine without requiring a dedicated blocked OS thread for it. Other operations may block OS threads, and the runtime can schedule work on other threads. Preemption allows execution to be interrupted without explicit `await`; it is not a guarantee of fairness or bounded latency.

`GOMAXPROCS` limits simultaneous execution of Go code, not the total number of goroutines or OS threads. At one, independent goroutines can still overlap their waiting periods. This setting says nothing about parallel activity in remote services or native code. Avoid inferring throughput or CPU utilization from the number of goroutines.

### Python comparison

| Aspect | Python threading | Python asyncio | Go goroutines |
|---|---|---|---|
| Scheduling | OS threads | Cooperative tasks in an event loop | Runtime schedules execution across threads |
| Function model | Ordinary calls | Coroutine functions and awaitable operations | Ordinary calls; explicit `go` launch |
| Completion | `join()` | Await tasks / task groups | Explicit coordination, e.g. wait group |
| CPU parallelism | Depends on interpreter/build and code | One task executes at a time per ordinary loop | Possible across available processors |

Conventional GIL-enabled CPython serializes Python bytecode execution within an interpreter; native extensions may release the GIL. Free-threaded builds (introduced in 3.13) and multiprocessing change the picture. A coroutine call creates a coroutine object; it does not by itself schedule execution. Awaiting a ready operation need not suspend. A blocking call in the event-loop thread can obstruct other tasks; `asyncio.to_thread` is one remedy. Python non-daemon threads normally keep the interpreter alive, whereas `main` returning ends a Go program. `TaskGroup` provides structured task lifetime and failure handling that a raw Go launch does not.

## Runnable companion example

The file `examples.go` contains two modes. All simulated requests use a short sleep, not actual network traffic; no performance benchmark is claimed.

```go
var wg sync.WaitGroup
for _, name := range []string{"catalog", "inventory"} {
    wg.Add(1)
    go func(name string) {
        defer wg.Done()
        work(name)
    }(name)
}
wg.Wait()
fmt.Println("all finished")
```

Register each task before launch so that completion accounting is correct. Explicit arguments make the captured value clear regardless of loop-variable version semantics. `Wait` blocks until the counter reaches zero. It does not aggregate errors, cancel workers, or protect concurrently mutated state. `WaitGroup` must not be copied after first use. Modern Go also offers `WaitGroup.Go` (introduced in 1.25); this example uses the established Add/Done pattern to run on the locally available toolchain.

In the `early` mode, a worker attempts to receive from a channel that is never sent to or closed. The main function returns instead of waiting. The worker's final print cannot occur, and the process exits. This deliberately demonstrates lifetime behavior rather than recommended production code. A channel here serves only as a synchronization demonstration; detailed channel semantics belong to Episode 19.

## Practical patterns and trade-offs

- Start with a tested synchronous function. Introduce concurrency only when there is useful independent work or overlapping waits.
- Give spawned work an owner and a termination condition. Use a wait group for completion, appropriate synchronization for data, and context-aware operations for cancellation. Cancellation is cooperative and is not a join.
- Bound concurrency to protect downstream services, memory, descriptors, and connection pools. A worker pool or semaphore is often suitable, but neither is automatically required.
- Avoid sleeps as synchronization. Sleep in this example is only simulated latency.
- Returning from main does not unwind all worker stacks or run their pending deferred cleanup. A blocked goroutine is not automatically removed merely because its creator returns.

These are engineering recommendations rather than language requirements. CPU-heavy operations may benefit from parallelism, but overhead, contention and workload shape determine actual performance. Measure before optimizing.

## Optional after-listening practice (5–10 minutes)

Run the companion program normally, then with one Go execution slot (`GOMAXPROCS=1` on a POSIX shell; `$env:GOMAXPROCS = '1'` in PowerShell, followed by `go run examples.go`). Run the `early` mode too. Predict which output ordering is guaranteed. Then add a third worker named `shipping` using the existing loop.

**Solution:** Extend the string slice with `"shipping"`. Each registered worker reports completion before the final message. Worker order is unconstrained, and the final line is always `all finished`. Early mode prints only `main returns`. Neither an observed worker order nor a particular measured duration is guaranteed. Restore the environment variable after the exercise (`Remove-Item Env:GOMAXPROCS` in PowerShell, or `unset GOMAXPROCS` in a shell if previously exported).

## Verification and official sources

Checked 2026-12-01:

- [Go specification — Go statements](https://go.dev/ref/spec#Go_statements): argument evaluation, launch, return values, termination.
- [Go specification — Program execution](https://go.dev/ref/spec#Program_execution): main return and process exit.
- [Go FAQ — Why goroutines instead of threads?](https://go.dev/doc/faq#goroutines): scheduling, stack growth and thread distinction.
- [Go FAQ — CPUs and scheduling](https://go.dev/doc/faq#How_many_CPUs): parallel execution limits and preemption. No claims about current default CPU selection are made here.
- [Go blog — Concurrency is not parallelism](https://go.dev/blog/waza-talk): conceptual distinction.
- [Go standard library WaitGroup source and documentation comments](https://go.dev/src/sync/waitgroup.go): completion API. The package documentation endpoint could not be fetched, so official source was used instead.
- [Python threading documentation](https://docs.python.org/3/library/threading.html): threading, joins, GIL, free-threaded builds, daemon behavior.
- [Python asyncio coroutines and tasks](https://docs.python.org/3/library/asyncio-task.html): task scheduling, cancellation, task groups and blocking work offload.

**Local verification:** Go 1.23.2 linux/amd64. Current Go specification retrieved was language version 1.27; the example deliberately uses established features, not newer APIs. Commands completed successfully:

```text
$ go run examples.go
finished inventory
finished catalog
all finished
$ GOMAXPROCS=1 go run examples.go
finished catalog
finished inventory
all finished
$ go run examples.go early
main returns
$ go run -race examples.go
finished catalog
finished inventory
all finished
$ go vet examples.go
[no diagnostics]
```

The race detector reported no race in this execution; this is not a proof of absence of all races. Python comparisons were documentation-checked, not executed. No performance measurements or audio rendering were performed.

## Pronunciation and review

- goroutine: GO-roo-teen; asyncio: async I-O; CPython: C Python; GIL: say the letters; defer: dee-FUR; preemption: pre-EMP-shun.
- Narration uses two self-contained, answered exercises and no code blocks, citations, or device interaction.
- Three closing takeaways match the curriculum outcome. Channel internals and scheduler machinery are deferred to later episodes.
- Editorial decision: product price/stock requests provide one recurring example; technical lesson and QA are combined in this file, as the user requested separate narration and technical notes. A standalone review is also provided for the project layout.
- Status: technically reviewed, text-only audio review. Actual listening and pacing validation pending.
