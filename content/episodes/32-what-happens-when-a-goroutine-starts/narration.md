You have a command line program that checks the health of several web services. In Python, you might reach for a thread pool or asyncio. In Go, you put the word go before a function call, and suddenly that function can execute concurrently with the rest of your program.

But what actually happened? Did you create an operating system thread? Did the function start immediately? And if it gets stuck waiting for a server, what happens to everything else?

These questions matter because starting concurrent work and managing concurrent work are very different things. Go makes the first remarkably easy. Today we'll explore what the runtime does for you, and what remains your responsibility.

Recall how an ordinary Python asyncio program works. You have an event loop that runs tasks. A task can suspend while waiting for a network response, allowing the event loop to run another task. When the response becomes available, the original task can resume. The waiting task doesn't need a dedicated operating system thread just to wait for those bytes.

That's a good model for handling many independent network operations. But it relies on cooperation. A coroutine that spends a long time doing calculations without suspending can prevent other tasks on that event loop from making progress. And an await expression doesn't necessarily suspend execution if the awaited operation is already complete.

Python threads give you another option. The operating system can schedule threads independently. You can use ordinary blocking function calls, and other threads can still make progress. In conventional CPython builds with the global interpreter lock enabled, executing Python code in multiple threads has additional limitations on parallel execution. Free-threaded builds change that picture. Python also offers processes and executors. The important distinction today isn't which language has concurrency. Both do. It's where the scheduling responsibility lives and how that affects the code you write.

Go combines ordinary, synchronous-looking function calls with runtime-managed units of concurrent execution. Those units are goroutines. You don't need to turn your entire call chain into asynchronous functions to wait for a network response without monopolizing an operating system thread.

When you put go before a function call, the function and its arguments are evaluated by the goroutine making the call. The actual invocation happens in a new goroutine. The caller does not wait for that invocation to finish. There is no task object returned to the caller, no automatic result delivery, and no automatic parent-child relationship that controls the lifetime of the new goroutine.

The runtime arranges for the new goroutine to have its own execution stack and the information needed to continue execution later. The stack is where function calls keep much of their temporary execution state. In the standard Go implementation, goroutine stacks generally start small and can grow as needed. This is one reason goroutines are practical in much larger numbers than you might be comfortable creating as dedicated operating system threads. But they are not free. They consume memory, scheduling effort, and whatever other resources their work requires.

Now consider the scheduler. Its job is to find work that can run and arrange for that work to execute on operating system threads. You can think about three resources, called G, M, and P in the standard Go runtime.

G represents a goroutine: a unit of work with its own execution state. M represents an operating system thread: something that the operating system can actually schedule on a CPU. And P represents the runtime resources and permission that a thread needs to execute ordinary Go code. Think of P as an execution slot, not a physical processor.

A thread with an execution slot can run a goroutine. When that goroutine stops running, the same thread and slot may be used for another. A goroutine might later resume on a different thread. In ordinary Go application code, you generally don't have to know which thread is running your function.

The number of these execution slots is controlled by a runtime setting called GOMAXPROCS. It limits how many threads can execute user-level Go code simultaneously. It does not limit the number of goroutines, and it does not cap the total number of operating system threads. A program with one execution slot can still manage many concurrent operations. It just can't execute ordinary Go code in several of those goroutines simultaneously.

The operating system still has a scheduler of its own. It decides when threads actually get CPU time. So Go's runtime manages goroutines over threads, while the operating system manages threads over the available processors. These are two different levels of scheduling.

What happens when a goroutine can't continue? Consider a worker waiting to receive a message from another goroutine. If no message is ready, the receiving goroutine can be parked. Parking means the runtime records that the goroutine is waiting for something, rather than eligible to execute right now. Another goroutine can use the execution resources it was occupying.

Later, a message arrives. The waiting goroutine becomes eligible to run again. That doesn't mean it resumes instantly. It may have to wait for the scheduler to choose it. This distinction between being ready and actually running is fundamental to understanding concurrent programs.

Network operations often behave similarly. Go's networking implementation can use operating system facilities to monitor network readiness. A goroutine waiting for a socket can be parked while another goroutine runs. When the socket is ready, the runtime can arrange to resume the waiting goroutine.

Not all blocking operations work this way. Some operating system calls, including certain file operations, really do block the operating system thread. The runtime can arrange for other threads to execute Go work in the meantime, making the execution slot available for reuse. The details vary by operation and platform. The important point is that blocking a goroutine doesn't necessarily block a thread, and blocking a thread doesn't necessarily stop the whole Go program.

Here's an optional prediction. Suppose a Go program has only one execution slot. One goroutine sleeps for a second using the standard time package. Another is ready to calculate a checksum. Can the checksum calculation happen before the sleeping goroutine wakes up?

Think about what the sleeping goroutine actually needs during that second.

The answer is yes. The sleep doesn't require continuous CPU execution. The runtime can park the sleeping goroutine and schedule the checksum calculation. The checksum may finish while the first goroutine is still asleep. That is concurrency without simultaneous execution of their Go code. It isn't a guarantee about which operation will finish first, but the single slot is not an obstacle to making progress on both.

Now replace the sleep with a lengthy calculation. This is where Go differs from a typical single asyncio event loop. There may be no channel receive, network wait, or explicit request to yield. Can another goroutine still get a turn?

The standard Go runtime supports preemption. Preemption is the ability to suspend executing work without requiring that work to deliberately hand over control at that moment. Historically, Go relied more heavily on cooperative opportunities, including checks associated with function calls. Modern Go runtimes also support asynchronous preemption on supported platforms, introduced in Go one point fourteen. This allows many long-running computations, even loops with no function calls, to be interrupted at suitable execution points.

It doesn't mean a goroutine can be interrupted at absolutely any machine instruction. The runtime must preserve a valid execution state, and some regions cannot safely be interrupted in that way. Nor does preemption guarantee equal CPU time, a fixed time slice, or a deadline for when a particular goroutine will execute.

So a CPU-intensive loop does not ordinarily need you to insert artificial sleeps to let other goroutines run. But preemption is not cancellation. The scheduler may give a calculation a break and then resume it. If the calculation is no longer needed, your code still needs an appropriate way to discover that and stop.

This brings us to a trap that often surprises newcomers. Suppose your health-check command starts a goroutine that writes a report to disk. The main function prints that the work has been started, then returns. Does the runtime stay alive until the report has been written?

No. When main returns, the program exits. Other goroutines are not automatically joined. Even deferred cleanup in those other goroutines is not guaranteed to run just because the process is exiting. The report might be complete, incomplete, or never created.

Adding a short sleep in main may seem to fix the problem during testing. But that only changes the timing. A slow disk or a busy system can expose the same failure again. The correct approach is to establish a completion protocol. A wait group, for example, lets one goroutine wait for a known collection of work to finish. A channel can carry a result or signal completion. Those are explicit relationships, rather than guesses about how the scheduler behaves.

There's a useful contrast with Python's asyncio task groups. A task group has a defined scope and manages waiting for the tasks within it, including failure handling. A plain Go statement has no equivalent built-in scope. Go gives you simple primitives that can be combined into structured lifetimes, but you need to establish those lifetimes yourself or use a library that does it for you.

Consider the health checker again. Suppose it needs to check ten thousand URLs. Starting ten thousand goroutines may be quite easy. But opening ten thousand network connections at once may exhaust file descriptors, overload a remote service, or use far more memory than expected. A scheduler distributes work. It doesn't know your application's acceptable resource budget.

A practical design is to have a limited number of workers taking jobs from a queue. The limit can reflect the resources you actually want to protect. Network-bound work may benefit from considerably more workers than there are CPU execution slots. CPU-bound work may benefit from a smaller limit. Neither number is universal; measure throughput, latency, and resource usage under realistic conditions.

Here's our second optional exercise. Your health checker has a deadline. One worker is still waiting for a network response when the deadline expires. You cancel the context that you passed to the worker. Is that enough to guarantee the worker has stopped before your program writes the final report?

Consider the difference between requesting that work stop and knowing that it has stopped.

The answer is no. Cancellation communicates that work is no longer wanted. A context-aware network operation may return promptly, and the worker can then clean up and return. But arbitrary code that ignores cancellation won't be stopped by the context itself. Even a well-behaved worker may need time to finish cleanup. If the report requires all workers to have finished, you need to wait for completion as well. Cancellation and joining solve separate problems.

When you introduce a goroutine in a real program, ask who owns it, what makes it finish, and how the owner learns that it has finished. Sometimes its intended lifetime is the entire life of the application. Sometimes it's tied to one request. Sometimes it's one small operation within a larger function. Making that distinction explicit prevents concurrency from becoming invisible background work that accumulates over time.

Let's finish with three ideas. First, goroutines are scheduled by the Go runtime over operating system threads, and waiting work can often release execution resources. Second, modern Go scheduling combines cooperative opportunities and preemption, but gives you no general guarantee about execution order or timing. Third, starting work is not the same as owning its lifetime. Completion, cancellation, and resource limits are application responsibilities.

In the next episode, we'll examine channels more closely. They are one of the ways goroutines establish relationships with each other, and understanding exactly when they block will help turn today's scheduler model into reliable concurrent programs.
