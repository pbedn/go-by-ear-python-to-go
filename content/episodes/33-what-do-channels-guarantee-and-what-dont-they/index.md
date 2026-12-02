{
  "title": "What Do Channels Guarantee—and What Don't They?",
  "weight": 33,
  "module": 8,
  "slug": "33-what-do-channels-guarantee-and-what-dont-they",
  "duration": "11:12",
  "duration_label": "11 minutes, 12 seconds"
}

**Go by Ear · Module 8: Concurrency in Depth**  
**Curriculum outcome:** Explain unbuffered versus buffered channels, closing, receiving, and common deadlocks.  
**Suggested prerequisites:** Episode 32 (goroutine scheduling), Episode 31 (context and cancellation).  
**Learning promise:** Reason about communication and termination without relying on scheduling luck.

## Objectives

- Predict when a send or receive can complete for unbuffered, buffered, closed and nil channels.
- Explain backpressure, FIFO ordering and the difference between acceptance and completion.
- Assign responsibility for closing channels and consume finite streams correctly.
- Diagnose circular waits and distinguish communication safety from shared-data safety.
- Design a finite pipeline with a clear cancellation strategy.

## Python intuition and Go model

Python's `queue.Queue` is a synchronized threaded work queue, not merely a list. A positive `maxsize` bounds queued items; zero is unbounded. It also offers task accounting (`task_done`, `join`) and, since Python 3.13, `shutdown`. Go's `make(chan T)` instead creates a zero-capacity rendezvous, and `make(chan T, n)` creates capacity for `n` queued values. Go channels do not supply automatic task accounting. Python's explicit queues remain useful; Go integrates typed communication and selection directly into the language.

## Operation reference

The following describes ordinary channel operations, not a `select` with a default or other ready case.

| State | Send | Receive |
|---|---|---|
| Open, unbuffered | Wait for receiver | Wait for sender |
| Open, buffered | Wait if full | Wait if empty |
| Closed, values remaining | Panic | Next queued value, `ok == true` |
| Closed, drained | Panic | Zero value, `ok == false`, immediately |
| Nil | Blocks indefinitely | Blocks indefinitely |

**Language guarantees:** Closing nil or already closed channels panics. Closing does not discard queued values. Range receives until closure and draining. A nil channel never becomes ready in a select; a closed, drained receive case is always ready. The language permits concurrent use of a channel without an additional lock around channel operations, but not unsynchronized mutation of its payload's shared storage.

**Common patterns:** One sender or coordinator closes the channel once it knows all sending is finished. Directional types (`chan<- T`, `<-chan T`) restrict operations at compile time. They do not prove exclusive ownership or safe closure timing. A channel need not be closed merely to reclaim its storage; closure communicates a protocol event. Do not use `len(ch)` to decide whether a subsequent operation is guaranteed not to block: other goroutines may change the state.

**Ordering:** FIFO refers to the order in which values are sent through the channel, not goroutine creation order, worker completion order, or a guaranteed fairness policy. For multiple concurrent senders, do not infer a total application-level order from scheduling. A buffer bounds pending channel elements, not the number of active workers or total retained memory.

## Synchronization and its limits

The memory model specifies these synchronization edges:

- A send is synchronized before completion of its matching receive.
- Closing a channel is synchronized before a receive that returns a zero value because of closure.
- On an unbuffered channel, the receive is synchronized before completion of the corresponding send.
- More generally, for capacity C, receive k precedes completion of send k+C in the synchronization order.

Combine these edges with program order to reason about happens-before relationships. A notification after writing data can publish those writes safely if no other conflicting access is unsynchronized. Adding buffering can remove the immediate reverse handshake. Receiving a slice copies its descriptor, not the underlying array; subsequent concurrent mutation still needs coordination.

**Implementation behavior:** The runtime ordinarily parks a goroutine blocked on channel communication and schedules other runnable work. This is not a fairness or latency guarantee. A runtime deadlock diagnostic for a globally stuck program is not proof that all partial deadlocks or leaks are detected.

**Design judgment:** Prefer deliberate buffering rather than increasing capacity until a test passes. Use channels for communication; use locks where shared-state protection is simpler. Measure throughput and latency before making performance claims.

## Runnable companion

The following standalone program demonstrates drain-after-close (including a legitimate zero), concurrent submission and collection, and coordinated output closure. The optional `deadlock` argument intentionally blocks a lone goroutine on an unbuffered send. No external dependencies.

```go
package main

import (
	"fmt"
	"os"
	"sync"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "deadlock" {
		c := make(chan int)
		c <- 7
		fmt.Println(<-c)
		return
	}
	c := make(chan int, 2)
	c <- 0
	c <- 7
	close(c)
	for i := 0; i < 3; i++ {
		v, ok := <-c
		fmt.Println(v, ok)
	}
	jobs := make(chan int)
	results := make(chan int)
	var wg sync.WaitGroup
	go func() {
		defer close(jobs)
		for _, n := range []int{1, 2, 3} {
			jobs <- n
		}
	}()
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range jobs {
				results <- n * n
			}
		}()
	}
	go func() { wg.Wait(); close(results) }()
	sum := 0
	for n := range results {
		sum += n
	}
	fmt.Println("sum", sum)
}
```

Run after saving the code as `examples.go`, or download the supplied companion:

```sh
go run -race examples.go
go run examples.go deadlock
```

Observed normal output:

```text
0 true
7 true
0 false
sum 14
```

The deliberately failing command reported `fatal error: all goroutines are asleep - deadlock!`, with the main goroutine blocked on channel send. `go run` reported the underlying program's exit status 2. These are observations from Go 1.23.2 on linux/amd64, not a promise about diagnostic wording in every runtime. The successful race-enabled run reported no races; one execution cannot establish general race freedom.

## Pipeline failure analysis

If main submits all jobs synchronously before receiving any results, an unbuffered worker can block on output after its first job while main blocks on its next input. Move submission into a separate goroutine and drain results concurrently. The companion implements this solution. Register workers with the wait group before waiting; only the coordinator closes results after all worker sends have finished.

Early exit is a different problem. If the collector returns early, workers may become stuck on output. An illustrative cancellation-aware send is:

```go
select {
case results <- result:
case <-ctx.Done():
    return
}
```

This fragment assumes a surrounding function, a context and a result channel. It was not independently executed. The producer's send and worker's receive may likewise need cancellation-aware selection. Cancellation is cooperative: it doesn't interrupt arbitrary blocking code or guarantee that a ready cancellation case wins over another ready case. The finite pipeline example deliberately consumes every result and does not implement early cancellation; production use with early return needs additional lifecycle handling.

## Optional practice (5–10 minutes, after listening)

Change the job channel to capacity one and then capacity three. Predict the sum and whether output order is guaranteed. Run with the race detector. The sum should remain 14, because each job is processed once; result ordering need not match input ordering. Then experiment with a standalone buffered channel: send zero, close it and receive twice using the two-result form. Expect `0 true`, then `0 false`. Explain why checking the integer alone is insufficient. The companion already provides the equivalent tested solution with one extra queued integer.

## Sources and verification

Official references consulted 2026-12-01:

- [Go specification, channel types](https://go.dev/ref/spec#Channel_types), [receive operator](https://go.dev/ref/spec#Receive_operator), [send statements](https://go.dev/ref/spec#Send_statements), [close](https://go.dev/ref/spec#Close), [range](https://go.dev/ref/spec#For_range), and [select](https://go.dev/ref/spec#Select_statements). Current specification surfaced as language version Go 1.27; the lesson uses longstanding features supported by the local older toolchain.
- [Go memory model, channel communication](https://go.dev/ref/mem#chan), for synchronization edges and the distinction between buffered and unbuffered exchange.
- [Go blog: Pipelines and cancellation](https://go.dev/blog/pipelines), for coordinated closure, draining and early termination.
- [Python standard library: queue](https://docs.python.org/3/library/queue.html), for capacity semantics, task tracking and shutdown behavior.

## Editorial and listening review

- Curriculum coverage: all four required topics covered; memory visibility and cancellation are supporting material, not replacements for the stated outcome.
- Narration: approximately 2,080 spoken words, around 13–15 minutes at 145–160 words per minute with modest reflection beats. This is slightly above the guideline's usual word-count range; retained to cover closing ownership and pipeline failure without compressing the explanation. Actual duration depends on narrator and pauses.
- Two optional, fully answered mental exercises: single-goroutine rendezvous prediction and early consumer exit.
- No code, URLs, citations, visual instructions or production annotations in the narration.
- Pronunciation: `nil` rhymes with fill; `goroutine` as “go routine”; FIFO as “first in, first out”; rendezvous as “RON-day-voo” (English pronunciation). Read `ctx.Done` as “context done” if used in future spoken material.
- Three closing takeaways and bridge to Episode 34 (mutexes).
- **Status:** technically reviewed and sample program executed. Written audio-readiness review complete; no TTS sample, rendered audio, or actual listening evaluation performed. Not yet audio-approved. The requested two Markdown files consolidate lesson and review into technical notes; the Go file is optional companion material.
