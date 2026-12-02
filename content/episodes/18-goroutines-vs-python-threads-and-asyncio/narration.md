Suppose you're building a command-line tool that checks whether products are available in an online shop. For each product, you need to ask two different services: one for the price, and another for the available stock. Neither answer depends on the other. Yet if you make the requests sequentially, you spend time waiting for the first service before you even contact the second.

As a Python developer, you probably already know several ways around this. You could use threads. You could use asyncio. But when you move to Go, you'll encounter a surprisingly small instruction: take an ordinary function call, put the word go in front of it, and let the function execute independently.

What exactly have you created? A thread? A coroutine? Something in between? And who is responsible for making sure that work actually finishes?

Those questions matter much more than the syntax.

Let's begin with Python. Suppose we use the threading module. We can put each network request in its own thread. Each thread has its own execution state, but both operate within the same process and can access shared objects. When one waits for the network, the other may make progress. This works well with many existing synchronous libraries. You don't necessarily have to redesign the functions that perform the requests.

There is an important qualification concerning computation. In a conventional CPython build with the global interpreter lock enabled, multiple threads cannot simultaneously execute Python bytecode within the same interpreter. That doesn't mean threads are useless, and it doesn't mean Python cannot use multiple cores. Native libraries can release the lock, separate processes can run in parallel, and free-threaded CPython builds can execute Python code in parallel without that lock.

Asyncio offers another useful approach. You organize work into coroutines and schedule them as tasks. Within an ordinary event loop, tasks take turns. When a task reaches an operation that needs to suspend, the loop can run other tasks until the awaited operation becomes ready.

This works particularly well when your program manages many connections using asynchronous libraries. You also get useful tools for managing the lifetime of those tasks, including task groups. But the distinction between ordinary functions and asynchronous functions becomes part of the design of your program. A synchronous network call made directly inside a coroutine may block the event loop. You need to use a suitable asynchronous operation or arrange for the blocking work to happen elsewhere.

Go makes a different choice about where much of this complexity lives. Instead of asking you to express suspension throughout your application, Go provides independent flows of execution managed by its runtime.

We call one of these flows a goroutine. Think of it as an ongoing function invocation, with its own call stack and execution state. That stack lets it call another function, which calls another function, and eventually return through the same chain of calls.

An ordinary call to your function waits until that invocation returns. A go statement starts a separate invocation, and the caller can continue without waiting for it to finish. You don't need a special asynchronous declaration for the function being launched. The same function can be used synchronously in one part of your program and concurrently in another.

That doesn't make every operation magically asynchronous. If you call a function normally inside a goroutine, that goroutine still waits for the function to return. The difference is that other goroutines may continue while it waits.

This brings us to the scheduler. Your operating system already schedules threads onto processors. Go adds another layer. Its runtime arranges for many goroutines to execute using a collection of operating system threads. A goroutine isn't generally tied to one particular thread throughout its lifetime.

When a goroutine is able to run, the runtime can arrange for a thread to execute it. When it needs to wait, the runtime can often suspend that goroutine and use the thread to run something else. For example, when a network connection managed by Go's networking facilities isn't ready, the runtime can wait for notification of readiness rather than dedicating a blocked thread to every waiting connection.

Not all operations work that way. Some operating system calls really do block a thread. The Go runtime can arrange for other threads to continue executing goroutines in such situations. This is one reason the distinction between a goroutine and a thread is more substantial than a difference in memory consumption.

The runtime can also interrupt running Go code to give other work an opportunity to execute. This is called preemption. Unlike an asyncio task, a goroutine doesn't have to reach an explicit await expression before the scheduler can switch to other work. That is not a promise of perfect fairness, or a deadline by which a particular goroutine must receive processor time. It is a useful property of the standard Go runtime, not a scheduling guarantee you should build your program around.

Goroutines are designed to be relatively inexpensive. Their stacks start small and can grow as needed. This makes it practical to organize applications around many independent activities without necessarily creating an operating system thread for each activity. But each activity still needs memory, and scheduling still costs something. A goroutine holding a huge buffer or an open connection is not cheap merely because its initial stack was small.

Now consider two words that are often used interchangeably: concurrency and parallelism. They describe different things.

Return to our price and stock requests. We can send both requests before receiving either response. Our program now has two activities in progress. That is concurrency. It is a property of how the work is organized.

Parallelism is about actual simultaneous execution. If two processor cores are calculating independent checksums at the same instant, that is parallel computation.

You can have concurrency without parallel execution of your Go code. A single execution slot can alternate between two activities, allowing each to make progress whenever the other is waiting. The network services themselves may also be doing work independently of your program. You don't need a separate processor core for every outstanding request.

Conversely, if two goroutines perform substantial calculations on different available processors, they may run in parallel. There is no equivalent of CPython's traditional global interpreter lock preventing ordinary Go code from executing simultaneously in different goroutines. Whether you actually gain speed depends on the work, the available resources, and the cost of coordinating it.

Here's an optional prediction to try in your head. Suppose our product-checking program has been configured to execute Go code on only one processor at a time. We start two goroutines to make independent network requests. While the price request is waiting for its response, can the stock request make progress?

The important detail is what the first goroutine is doing during the wait. It isn't necessarily using the processor. So yes, the stock request can make progress. Limiting parallel execution doesn't force independent activities to complete one after another. This is why concurrency can improve the responsiveness of an input-output-heavy program even without adding processor cores.

The next surprise is about completion. Suppose your main function launches those two requests as goroutines and immediately returns. You've successfully requested that the work be started. But will the program wait for both answers before exiting?

No. When the main function returns, the Go program ends. Other goroutines don't automatically keep it alive. In fact, a newly launched goroutine might not even have begun executing its function body by the time the process exits.

If you've used Python's ordinary non-daemon threads, you might expect different behavior. Python normally remains alive while such threads are running. And if you're used to asyncio task groups, you might expect a surrounding scope to manage completion for you. A bare go statement provides neither of those arrangements.

Nor does it give you a task object that you can await. If the function returns a price and an error, launching it with a go statement does not hand those return values to the caller. You need to design a way to deliver them. Otherwise, those returned values are discarded.

One simple way to manage completion is a wait group. A wait group keeps track of outstanding work. Before starting each operation, register it. Inside the goroutine, arrange for the operation to report that it is done, commonly using defer. Then the main goroutine waits until the registered work is complete.

Notice the distinction. The wait group handles completion, but not the meaning of the result. It doesn't automatically gather prices, report errors, or cancel the remaining work when a request fails. Those are separate responsibilities. You might use channels to send results, or store results in appropriately synchronized memory. We'll explore those choices in the next episode.

You also can't reliably replace coordination with a sleep. Waiting for an arbitrary second might seem to solve a problem during development. But a busy machine or slow network can easily make that assumption false. A real completion signal tells you that the condition you care about has happened, rather than guessing how long it takes.

There is another lifetime issue, and it can happen even while the application continues running. A goroutine can outlive the function that launched it. If that goroutine is waiting for a message that nobody will ever send, or working on a request that nobody needs anymore, it may remain alive unnecessarily. This is often called a goroutine leak.

Remember our earlier discussion of defer. Deferred cleanup belongs to a function invocation. If that invocation never finishes, you cannot expect its deferred cleanup to run. And abruptly ending the entire program is not a substitute for orderly cleanup.

Go provides cancellation mechanisms, particularly through a standard library abstraction called context. Cancellation is a request to stop, not an instruction to forcibly destroy a goroutine. The work itself must respond to that request, or use operations that respond on its behalf. For now, the important habit is to think about the end of a goroutine's life before starting it.

How does this change the way you design real applications? Start with a simple function that performs one useful operation. Give it clear inputs, return values, and error behavior. Test that operation without introducing concurrency. Then decide whether performing several invocations concurrently solves a real problem.

Our two independent network requests are a good candidate. But suppose your tool now needs to check ten thousand products. Would launching every request immediately be a sensible extension of the same approach?

If you want, consider that as our second mental exercise. The goroutines are inexpensive, but the requests go to a service with limited capacity. What would you change in the design?

A sensible answer is to limit the number of outstanding requests. You might create a fixed collection of workers that process products, or impose a limit on how many requests may run at once. The appropriate limit depends on the remote service, your machine, and the latency you are trying to achieve. Also decide how results are collected, what happens when an operation fails, and when outstanding requests should be cancelled.

The bottleneck might not be the scheduler. It could be the server's request limit, your connection pool, or the memory needed to store responses. Launching additional goroutines might make throughput worse. The ability to create concurrency easily is useful precisely because you can apply it selectively, not because every function should run concurrently.

And for a tiny computation that needs just a few instructions, splitting it into goroutines may cost more than doing the calculation directly. Sequential code has a valuable property: its order and lifetime are usually obvious. Preserve that simplicity when concurrency offers no clear benefit.

So what should you remember from this episode? First, concurrency is the organization of independent activities, while parallelism is their simultaneous execution. Second, a goroutine is a runtime-managed execution flow that can use ordinary Go functions, rather than an operating system thread or an asyncio task in disguise. Third, launching work doesn't establish its lifetime, deliver its result, or guarantee its completion. Those are decisions your program must make.

In the next episode, we'll look at channels, and why communicating between goroutines is sometimes the clearest way to coordinate them. We'll also discover why ordinary locks remain useful. Because the difficult part of concurrent programming is rarely starting the work. It's making the independent pieces behave like one correct program.
