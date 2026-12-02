{
  "title": "When Should You Communicate Through Channels?",
  "weight": 19,
  "module": 5,
  "slug": "19-when-should-you-communicate-through-channels",
  "duration": "13:06",
  "duration_label": "13 minutes, 6 seconds"
}

Track A · Module 5 · Core · Estimated narration: 14–15 minutes at 145–155 words/minute, including brief reflective beats. Prerequisites: 18 (goroutines), 05–07 (values and slices), 16 (defer).

## Lesson and outcomes

Curriculum question: When are channels useful, and when is shared-state synchronization simpler?

Required outcome: Explain communication and synchronization via channels, and recognize that mutexes are often appropriate.

After listening, learners should be able to:
- Predict blocking for unbuffered and bounded buffered channels.
- Distinguish handoff, processing completion, and synchronization.
- Explain why sending a slice does not guarantee exclusive ownership.
- Choose channels for work flow and mutexes for ordinary shared-state invariants.
- Describe who closes a channel and why cancellation matters.

## Technical teaching notes

**Language guarantees** ([Go specification](https://go.dev/ref/spec#Channel_types), [send](https://go.dev/ref/spec#Send_statements), [receive](https://go.dev/ref/spec#Receive_operator), [close](https://go.dev/ref/spec#Close), [range](https://go.dev/ref/spec#For_range)):

- `make(chan T)` creates an unbuffered channel; `make(chan T, n)` creates capacity `n`. An unbuffered send requires a receiver; buffered sends may proceed while there is space. Open empty channels block receives; full buffers block sends. Concurrent sends and receives need no additional lock for the channel itself.
- `chan<- T` and `<-chan T` restrict direction at compile time. Channels are FIFO queues, but competing senders' ordering and workers' processing completion order are not guaranteed.
- Closing marks the end of sends; queued values remain available. Once drained, receiving returns the zero value and `ok == false`. Range terminates after close and drain. Sending on or closing an already closed channel panics; a nil channel blocks ordinary sends and receives indefinitely. Closing nil panics.
- Channels carry values, not automatic deep copies. Slice descriptors may share backing arrays; maps and pointers can also refer to shared mutable data.

**Memory model guarantees** ([Go memory model](https://go.dev/ref/mem#chan), [locks](https://go.dev/ref/mem#locks)):

- A send synchronizes before completion of its corresponding receive. Closing synchronizes before a receive that returns a zero value because of closure. For unbuffered channels, the corresponding receive also synchronizes before completion of the send. This does not imply completion of subsequent processing.
- For a channel with capacity C, the kth receive synchronizes before completion of the (k+C)th send. This supports bounded-resource patterns, but is not a fairness promise.
- A mutex unlock synchronizes before a subsequent successful lock as specified by the memory model. Protect all conflicting accesses, including reads. Keep multi-field invariants within one critical section.

**Library contracts and common patterns** ([sync](https://pkg.go.dev/sync), [Go wiki: Mutex or channel](https://go.dev/wiki/MutexOrChannel)):

- The zero-value mutex is unlocked. Do not copy a mutex after first use; use pointer receivers for a struct containing one. `defer mu.Unlock()` after locking is convenient when the function scope matches the intended critical section.
- A wait group can account for worker completion. Add before launching workers, defer Done in workers, and arrange closure only after all sends have finished. The example uses Add/Done for compatibility with the installed compiler.
- A single owner goroutine can serialize access via messages, but a mutex often provides a smaller API and simpler lifecycle. This is design guidance, not a language requirement or performance ranking.
- A channel buffer limits queued values, not all memory, goroutines, or work in progress. Backpressure works only if upstream code respects blocking rather than spawning unlimited goroutines.
- The runtime's deadlock diagnostic is implementation behavior, not a guarantee of detecting every deadlock. Partial deadlocks can persist while unrelated goroutines continue.
- Closing a work channel is not universal cancellation. A receiver leaving early may strand a sender. Later episodes cover select, context, leaks and races in depth.

## Python comparison

Python's [queue.Queue](https://docs.python.org/3/library/queue.html) supports synchronized thread communication. [asyncio.Queue](https://docs.python.org/3/library/asyncio-queue.html) serves async tasks and is not thread-safe. Both use a nonpositive maximum size to indicate no specified capacity bound, unlike Go's zero-capacity rendezvous. Python queues also have task-completion accounting; a Go channel send alone does not provide equivalent processing acknowledgement. Python locks remain appropriate for shared state too. Neither language automatically deep-copies mutable data merely because it passes through a communication primitive.

## Runnable companion example

Save as `example.go`, then run `go run -race example.go`. The three demonstrations show a bounded channel and close/drain, a protected counter with worker completion, and publication through channel closure.

```go
package main

import (
	"fmt"
	"sync"
)

func produce(out chan<- int) {
	defer close(out)
	for _, n := range []int{2, 3, 5} {
		out <- n
	}
}

type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Add()       { c.mu.Lock(); defer c.mu.Unlock(); c.n++ }
func (c *Counter) Value() int { c.mu.Lock(); defer c.mu.Unlock(); return c.n }
func main() {
	jobs := make(chan int, 1)
	go produce(jobs)
	sum := 0
	for n := range jobs {
		sum += n
	}
	fmt.Println("sum", sum)
	var c Counter
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.Add()
			}
		}()
	}
	wg.Wait()
	fmt.Println("count", c.Value())
	var message string
	ready := make(chan struct{})
	go func() { message = "ready"; close(ready) }()
	<-ready
	fmt.Println(message)
}
```

Observed output:

```text
sum 10
count 2000
ready
```

## Optional practice (5–10 minutes)

Change the jobs buffer from one to zero, then to three. Predict whether the sum changes. Next, add another consumer and arrange for each consumer to send its local subtotal to a results channel. Collect two subtotals and add them; expect 10 regardless of distribution. Do not close the jobs channel from the consumers. Ensure the collector receives while consumers are able to send.

Suggested solution (alternative main body; reuse produce from the example):

```go
jobs := make(chan int)
results := make(chan int)
go produce(jobs)
for i := 0; i < 2; i++ {
    go func() {
        total := 0
        for n := range jobs { total += n }
        results <- total
    }()
}
fmt.Println(<-results + <-results) // 10
```

A fixed number of receives is sufficient here because exactly two results are promised. For a variable number of producers, use a completion coordinator and close results after all senders finish. This optional variation is included for practice and has not been separately executed.

## Review and verification

- Official Go specification, memory model, sync documentation, Go wiki and Python queue documentation consulted on 1 December 2026. Current Go specification retrieved was labeled Go 1.27; examples use long-established features.
- Actual execution: `go run -race /mnt/data/episode-19/example.go` with `go version go1.23.2 linux/amd64`; exit 0, output above, no race diagnostic observed. Installed compiler is older than the current documentation; no claim of testing on Go 1.27 or exhaustive race freedom.
- Narration: approximately 2,100 words, slightly above the usual editorial range; at 150 words/minute approximately 14 minutes before pauses. No code, headings, URLs, visual dependencies or device interaction. Two optional, answered exercises; practical trade-offs and three closing takeaways.
- Pronunciation: goroutine = go-roo-teen; mutex = myoo-teks; nil rhymes with fill; asyncio = async I/O; backpressure = back pressure.
- Scope decision: leave select semantics, detailed deadlocks, cancellation and formal race detection for later episodes 31–36. Combined lesson and review in this companion Markdown to honor the requested two-file format; runnable example embedded.
- Status: technically reviewed, example executed, editorial text review complete. No audio rendered or listening test performed; final audio approval pending.
