{
  "title": "What Is context.Context Really For?",
  "weight": 31,
  "module": 7,
  "slug": "31-what-is-context-really-for",
  "duration": "11:37",
  "duration_label": "11 minutes, 37 seconds"
}

Module 7 — Standard Library as Design Education. Suggested prerequisites: Episode 30 (HTTP), error handling, defer, interfaces, and introductory concurrency. The channel explanation requires only the notion of notification; deeper channel semantics follow in Episode 33.

## Learning promise and objectives

Explain cancellation, deadlines, request-scoped values, and why context is not a general parameter bag (curriculum outcome).

- Explain the four methods of `context.Context` and cooperative cancellation.
- Propagate a request's lifetime and derive narrower budgets.
- Recognize ownership of cancel functions and the distinction between signalling and joining.
- Choose explicit typed arguments over context values for business inputs.
- Distinguish request-bound work from independently owned background jobs.

## Technical teaching notes

### API contract (standard library, not language syntax)

| Method | Contract |
|---|---|
| `Deadline() (time.Time, bool)` | Deadline and whether one is set. |
| `Done() <-chan struct{}` | Channel closes on cancellation; may be nil if cancellation is impossible. |
| `Err() error` | Nil before Done closes; afterward `context.Canceled` or `context.DeadlineExceeded`. |
| `Value(key any) any` | Associated value, or nil if absent. |

`Background()` and `TODO()` are empty non-nil contexts. `WithCancel`, `WithDeadline`, and `WithTimeout` derive cancellable contexts. Canceling a parent propagates to its ordinary derived children; canceling a child does not cancel its ancestors or siblings. A child cannot extend an inherited deadline. A cancellation function does not wait for work to stop; calling it repeatedly is safe. Done closure can occur asynchronously. Call cancel as soon as the derived operation is finished, including on success. A deferred cancel inside a long-running loop may retain resources until the containing function returns; prefer a per-iteration helper or explicit cancellation.

`WithValue` creates a derived context with a binding. Use a private comparable key type and typed helper functions. Context methods are concurrency-safe; stored mutable values are not automatically protected. Avoid nil contexts, ordinary business inputs as values, and storing context in service structs by default. Prefer `ctx context.Context` as first argument where appropriate. These are documented API conventions rather than compiler requirements.

### HTTP boundary

```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
    defer cancel()
    req, err := http.NewRequestWithContext(ctx, http.MethodGet,
        "https://example.com", nil)
    if err != nil {
        http.Error(w, "invalid upstream request", 500)
        return
    }
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        http.Error(w, "upstream unavailable", 502)
        return
    }
    defer resp.Body.Close()
    // Real code checks status, limits/decodes the response, and handles errors.
    w.WriteHeader(http.StatusNoContent)
}
```

Illustrative fragment, not executed. Imports: context, net/http, time. The incoming request context ends on connection close, HTTP/2 request cancellation, or handler return. The outgoing request context governs connection acquisition, request transmission, and response reading. Cancellation does not itself roll back side effects or guarantee remote cancellation. Context values are not automatically serialized across network boundaries; explicitly propagate appropriate metadata. Database cancellation support depends on the driver and operation. An incoming HTTP request need not have a deadline; configure time budgets deliberately.

### Edge cases and trade-offs

- Cooperative cancellation is not preemption, rollback, or joining. CPU-heavy loops can check `ctx.Err()` at suitable intervals; blocking operations need context-aware APIs or a cancellation-aware design.
- When multiple select cases are ready, cancellation is not automatically prioritized. A completion racing cancellation may legitimately win. Do not promise exact return timing.
- `context.Cause` and cause-aware constructors provide richer diagnostics (Go 1.20/1.21); not required for this episode. `WithoutCancel` (Go 1.21) deliberately detaches cancellation and deadline while preserving value lookup; use only with explicit ownership and a new budget when appropriate.
- Python's asyncio task cancellation delivers `CancelledError` at a cancellation opportunity; it too is cooperative. `asyncio.timeout` and task groups address lifetime coordination; `contextvars` provides task-local contextual bindings. Go combines a shared operation signal and metadata in an explicitly passed interface, not a task-local variable or Python context manager. Neither approach guarantees immediate termination of arbitrary work.
- Design judgment: reliable post-response work should have an independent owner and, if delivery must survive crashes, durable scheduling. Context cannot provide durability. Explicit propagation costs boilerplate but makes lifetime dependencies visible.

## Runnable companion and practice

Save the following as `examples.go` (also supplied separately). It uses no external dependencies or network. The expired deadline is deliberately in the past, avoiding timing-sensitive sleeps in assertions.

```go
package main

import (
	"context"
	"fmt"
	"time"
)

type requestIDKey struct{}

func wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func main() {
	root := context.WithValue(context.Background(), requestIDKey{}, "r-42")
	parent, cancelParent := context.WithCancel(root)
	defer cancelParent()
	child, cancelChild := context.WithTimeout(parent, time.Hour)
	defer cancelChild()
	sibling, cancelSibling := context.WithCancel(parent)
	defer cancelSibling()
	cancelChild()
	<-child.Done()
	fmt.Println("child:", child.Err(), "parent:", parent.Err(), "sibling:", sibling.Err())
	cancelParent()
	<-sibling.Done()
	fmt.Println("sibling:", sibling.Err())
	fmt.Println("request ID:", child.Value(requestIDKey{}))
	expired, cancelExpired := context.WithDeadline(root, time.Now().Add(-time.Second))
	defer cancelExpired()
	fmt.Println("expired:", wait(expired, time.Hour))
}
```

Expected and observed output:

```text
child: context canceled parent: <nil> sibling: <nil>
sibling: context canceled
request ID: r-42
expired: context deadline exceeded
```

Optional 5–10 minute challenge: create a parent whose deadline is already in the past, derive a child with a one-hour timeout, and verify that the child cannot extend the parent deadline. Hint: compare `Deadline()` results with `time.Time.Equal`, and wait on `Done()` before examining `Err()`.

Suggested solution (insert into `main`):

```go
p, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
defer stop()
c, stopChild := context.WithTimeout(p, time.Hour)
defer stopChild()
pd, _ := p.Deadline()
cd, _ := c.Deadline()
<-c.Done()
if !pd.Equal(cd) || c.Err() != context.DeadlineExceeded {
    panic("child failed to inherit deadline")
}
```

## Sources and verification

Official references consulted:

- [Go context package](https://pkg.go.dev/context) — interface contracts, cancellation tree, constructors, values, conventions.
- [Go net/http package](https://pkg.go.dev/net/http#Request.Context) — inbound and outbound request lifetime.
- [Python asyncio coroutines and tasks](https://docs.python.org/3/library/asyncio-task.html) — cancellation, timeout, task groups.

Further reading: [Go blog: Context](https://go.dev/blog/context), [Python contextvars](https://docs.python.org/3/library/contextvars.html), [Go database cancellation](https://go.dev/doc/database/cancel-operations). These supplementary links were not independently opened during this review.

Executed on Go 1.23.2 linux/amd64: `go run examples.go` (output above), `go vet examples.go` (exit 0, no diagnostics). This is the available local toolchain, not a claim that it is the current supported release. HTTP fragment and optional exercise were not executed. No performance measurements were made.

## Review and production notes

- Technical status: reviewed against official package documentation and executed companion example; current-release toolchain execution not performed.
- Narration: approximately 2,002 words, about 13–15 minutes at 140–155 words/minute plus brief natural beats; slightly above the guideline's usual word range. Actual audio duration not measured.
- Two optional, answered mental exercises: child deadline/cancellation direction and ownership of email delivery. No device interaction, raw syntax, or visual reference needed.
- Pronunciation: `ctx` as C T X; `nil` rhymes with will; `goroutine` as go-roo-TEEN; `asyncio` as async I O; `TODO` as to-do; constructors as ordinary English phrases.
- Editorial: explicit Python comparison, practical cost of propagation, three takeaways, forward link to Episode 32. The dashboard and email examples are illustrative design choices.
- Status: technically reviewed, text-only editorial review; audio sample, full listening test, and final approval remain outstanding. Prior pilot listening feedback was not assessed in this turn.
