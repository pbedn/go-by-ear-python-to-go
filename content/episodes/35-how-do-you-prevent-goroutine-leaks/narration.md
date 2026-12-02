Your web service is getting slower. It has been running for three days, and the number of active requests is perfectly normal. The database is healthy. There are no obvious errors in the logs. But memory consumption keeps climbing, and restarting the service fixes the problem for a while.

Eventually, you discover that every time a client abandons a search, one small piece of your Go program stays behind. It isn't doing useful work. It is waiting to deliver a result to someone who has already gone away.

The strange thing is that the search handler itself returned successfully. From the outside, the request was finished. Inside the process, part of it was still alive.

This is a goroutine leak. And preventing one requires a slightly different way of thinking about the lifetime of a function and the lifetime of the work it starts.

If you have used Python's asyncio library, you may already recognize the problem. You can create a task, keep a reference to it, cancel it, and await its completion. You can also use a task group, which gives a collection of tasks a shared lifetime. When you leave the group, it has accounted for the tasks it started. If one fails in the usual way, the group arranges cancellation of the others and waits for them.

That is a useful model because the lifetime of concurrent work becomes part of the structure of the program. But Python doesn't automatically give every task this structure. If you create independent tasks without managing their lifetime, you can have unfinished work, too. And cancellation of an asyncio task is itself cooperative: a task can delay or suppress the cancellation exception.

Go makes starting concurrent work remarkably easy. Put the word go before a function call, and the function can execute independently as a goroutine. You don't receive a task object from that statement. There is no implicit join when the surrounding function returns. The new goroutine might finish before its creator, or it might continue long after its creator has disappeared.

That independence is useful. A server may need a background worker that survives individual requests. A library may want to manage a connection shared by many callers. Go provides the same basic mechanism for short-lived and long-lived work. The price is that you have to establish the lifetime yourself.

Consider a search service that sends a question to two independent data sources. Either source can provide an acceptable answer. You start two goroutines, one for each source. They both deliver their answers through a shared, unbuffered channel. Your handler receives the first answer and returns it to the client.

So far, this sounds like a reasonable optimization. But think about the other worker. Even if its search completes perfectly, it still needs somebody to receive its answer. An unbuffered channel requires a sender and receiver to meet. The handler is gone, so the second worker may wait forever.

A blocked goroutine normally doesn't need to consume a CPU core while it waits. That's one reason Go can support large numbers of concurrent operations. But the goroutine still occupies resources, and data reachable through it may remain in memory. Depending on the code, it might also be holding a file, a connection, or another resource that won't be released until its function returns.

You can't rely on garbage collection to clean up an abandoned goroutine. Dropping your reference to a channel is not a request for the goroutine using it to terminate. A goroutine that has no possible way to complete is not useful simply because the runtime can keep it parked cheaply.

The first tool for preventing this is not a package or a language feature. It is ownership. Before starting a goroutine, decide who is responsible for its lifetime. In our search example, the request owns the workers. Their work is valuable only while the request needs their results. If the handler stops needing answers, it should arrange for them to stop.

Now recall the context package from our earlier lesson. A context carries a cancellation signal and may carry a deadline. The handler can derive a cancellable context from its incoming request context and give that new context to both workers. It can then call the associated cancellation function when it has enough information, or when something goes wrong.

The important detail is what cancellation actually means. It is a signal, not a command that forcibly terminates another goroutine. The worker must be written to respond to it. When a worker is about to deliver its answer, it can use a select statement. One alternative sends the answer. The other waits for the context's cancellation channel to be closed. If nobody wants the answer anymore and cancellation arrives, the worker can abandon the send and return.

The same idea applies earlier in the worker's life. If the worker waits for a new job, it needs a way to stop waiting. If it calls a remote service, it should use an operation that accepts the context and responds to its cancellation. If it performs a lengthy computation, it can check cancellation at sensible points between units of work.

This means that adding a context parameter to a function is not enough. You need to follow the actual path of execution and ask what the function could be waiting for. A cancellation check at the top of a loop is helpful, but it does not help a worker that is already stuck in an unconditional channel send inside that loop. The check must be able to interrupt the relevant wait, or the wait must have some other reliable way to end.

Here's a prediction you can consider silently, if you like. Suppose our two search workers use an ordinary, unconditional send. The handler derives a context with a timeout of one second. One answer arrives quickly, and the handler returns. A second later, the context's deadline expires. Does the remaining worker automatically disappear?

No. The deadline makes cancellation observable through the context. But the worker is waiting on a different operation, an ordinary channel send. Nothing about that send tells it to observe the context. The cancellation signal and the actual wait are disconnected. To fix this particular problem, the send must participate in a select with cancellation, or the design must guarantee that the send can finish without a receiver.

Notice that the same distinction applies to timeouts. A timeout describes how long we are willing to continue an operation. It is not a guarantee that every piece of work will be physically stopped at that moment. A library that does not support cancellation may continue until its call returns. Starting such a call in another goroutine and waiting for a timeout only bounds the caller's wait. It doesn't necessarily bound the lifetime of the call itself.

Sometimes a buffer really does solve our problem. If two workers each send at most one answer, a channel with space for two answers gives both workers enough room to complete their sends, even if nobody receives anything. That's a perfectly reasonable design when the bound is part of the contract. But if workers can produce an unknown number of answers, increasing the buffer merely postpones the moment when it fills. Buffer capacity and cancellation solve different problems. A buffer provides storage. Cancellation expresses that the work is no longer needed.

There is another subtlety. Suppose we fix all the blocking operations and call the cancellation function before returning from the handler. Have we now established that both workers are finished?

Not quite. We have asked them to finish. They may still be closing connections, releasing resources, or completing a small piece of work. Even a select with a cancellation alternative can choose a ready send when cancellation is also ready. Cancellation is not a priority switch that instantly disables every other alternative.

This brings us to the second half of lifetime management: joining. Joining means waiting until the work you started has reached its agreed completion point. Go's standard library provides a tool called a wait group. Think of it as a counter of outstanding work. Before you launch the workers, you register them with the group. Each worker marks itself done as it exits, usually with defer so that normal early returns are covered. The owner waits for the counter to reach zero.

A wait group doesn't request cancellation and doesn't collect errors. It answers a different question: has the registered work finished? You can combine it with a context. First signal that no more work is needed, then wait for the workers to finish. The order matters. If you wait before signaling cancellation, you may be waiting for a worker that is itself waiting for your signal.

For larger groups of related operations, there are helper packages that combine coordination with error handling and cancellation. The exact tool matters less than the contract. Someone must know when work can stop, and someone must know when it actually has stopped.

Do all goroutines need to be joined by the function that started them? No. A long-running background worker is a good counterexample. A service might own a queue of jobs that remain valuable after the original request has returned. In that case, the service rather than the request should own the workers. It can bound the queue, reject excess work, and arrange a shutdown procedure that stops accepting jobs and either drains or cancels existing ones. That is a deliberate transfer of ownership, not a leak.

Consider one more optional question. A handler receives an order and needs to send a confirmation email. The email should still be sent if the browser disconnects. Should the handler start a goroutine using the request context and then return?

The request context is probably the wrong lifetime for that job. In a Go HTTP server, the incoming request's context is canceled when the handler returns, among other circumstances. A worker that respects it might abandon the email. But simply starting an independent goroutine with a background context creates the opposite problem: nobody may be accounting for its completion or failure.

A better architecture could submit the email to a service-owned queue, with a separate bounded lifetime for processing it. If delivery must survive a process crash, an in-memory queue is not sufficient; you need an appropriate durable mechanism. The right design depends on the promise you make to the caller. The central decision is who owns the work after the request ends.

In practice, I would review every new goroutine by tracing its exit paths. What happens when its input closes? What happens when its consumer leaves? What happens if a dependency fails or never responds? And what happens during service shutdown? If you cannot explain the answers, the concurrent design is not finished yet.

You can also investigate a running service by observing goroutine counts over time and inspecting goroutine stack profiles. A growing count under repeated cancellations is a useful clue, especially if many stacks are waiting at the same operation. It isn't proof by itself: legitimate workers can also increase in number during load. A focused test that repeatedly exercises early returns and observes explicit worker completion is more informative than just sleeping and hoping the count goes down.

There is a real trade-off here. Waiting for cleanup can increase the time it takes to return a response, particularly when a dependency is slow to cooperate. You might instead hand the remaining cleanup to a longer-lived supervisor. But that supervisor needs a capacity limit and a policy for work that refuses to finish. Changing who waits does not make the underlying work disappear.

Remember three things. First, every goroutine needs a meaningful lifetime and an identifiable owner. Second, cancellation and deadlines express the intention to stop; each potentially blocking operation needs a way to honor that intention. Third, a completion signal or a join establishes what has actually finished. Don't confuse requesting cancellation with observing completion.

In the next episode, we'll look at data races. Lifetime management tells us which concurrent work should still exist. Synchronization will help us reason about what that work is allowed to observe and modify while it exists.
