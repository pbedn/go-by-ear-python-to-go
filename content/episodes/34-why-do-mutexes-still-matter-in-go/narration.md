Your Go web service has one ticket left to sell. Two requests arrive almost simultaneously. Both handlers check the inventory. Both discover that a ticket is available. Both reserve it. Your service has just sold the same ticket twice.

You know Go has goroutines and channels. And you've probably heard the advice that Go programmers should communicate to share memory, rather than share memory to communicate. So perhaps the correct solution is to create a channel, start another goroutine, and route every reservation through it.

That would be a perfectly reasonable design. But there is another solution, considerably smaller in this particular situation. Use a mutex.

Today we're going to understand why a language built around communicating goroutines still has traditional locks, and how to recognize which concurrency problem you're actually solving.

Let's begin with Python. If you've written a multithreaded service, you've probably encountered a threading lock. You acquire it before touching shared state, perform your operation, and release it afterwards. Python's context manager syntax makes the release convenient, including when an exception occurs.

You may also have used a queue to send tasks to worker threads. These are two different tools. One controls access to something that already exists. The other communicates work between independent activities.

In some Python programs, you might have gotten away without thinking much about locks. Traditional CPython uses a global interpreter lock, often called the GIL, which restricts simultaneous execution of Python bytecode by threads. But that doesn't make an entire business operation atomic. Checking inventory and reserving a ticket are still two logically separate actions. And CPython also offers free-threaded builds, which can run without the GIL.

Go has no equivalent global interpreter lock that you should rely on for protecting your application state. Goroutines may execute in parallel, and even without parallel execution, their activities can be interleaved. The ticket problem exists whether two workers run on different processor cores or simply take turns on one.

The first important idea is that a mutex protects a relationship between operations, not just a variable.

Mutex is short for mutual exclusion. It means that only one participant at a time can hold a particular lock. A goroutine acquires the lock before entering a protected region of code, known as a critical section. If another goroutine tries to acquire that same lock while it is held, it must wait for an opportunity to acquire it.

Consider the ticket inventory again. We have a Go struct containing the remaining ticket count and a mutex. The mutex comes from the standard library's sync package. Conveniently, its zero value is already an unlocked mutex. We don't need a constructor just to initialize the lock.

Now we give the inventory a reservation method. First, the method locks the mutex. Then it checks whether any tickets remain. If the count is zero, it returns a failure. Otherwise, it subtracts one and returns success. In either case, it releases the lock before returning to its caller.

The important detail is that the lock remains held throughout the check and the update. No competing reservation following the same locking protocol can enter between those two operations.

Go programmers commonly arrange the release using defer. Immediately after acquiring a mutex, they defer its unlock operation. This schedules the release for when the surrounding function exits. It is familiar in spirit to using a context manager in Python, although the scope differs. A Python with block can finish before its function returns. A Go defer belongs to the function, not merely the block where it appears.

That distinction matters in a long function or a loop. If you acquire a lock on every iteration and defer its release until the whole function returns, you may end up trying to acquire a lock you already hold. A short helper method is often a cleaner way to give the critical section its own lifetime.

There is another reason to use the mutex beyond keeping two goroutines apart. It establishes an ordering between their memory operations. When one reservation releases the lock and another subsequently acquires it, Go's synchronization rules ensure the earlier protected changes are visible to the later operation. You aren't relying on a delay, a processor behaving conveniently, or the scheduler happening to run things in the right order.

Of course, that only works if everyone follows the protocol. A status handler that reads the ticket count without acquiring the mutex can undermine the safety of the design. The mutex doesn't attach itself to the count and automatically intercept reads and writes. It is an independent synchronization object. Your code establishes the relationship between the lock and the state.

Here's a short prediction exercise. Feel free to think about it silently, or just keep listening.

Suppose we modify the reservation method. It locks the inventory, checks whether a ticket is available, and immediately unlocks. A moment later, it locks again, subtracts one, and unlocks. Every access to the count is protected. Is it now impossible to sell the final ticket twice?

Think about what could happen between the two acquisitions.

The answer is no. Both goroutines could complete their first protected operation and discover one remaining ticket. Then both could complete their second protected operation and subtract one. We might finish with a count of minus one.

The individual memory accesses were coordinated. The business decision was not. This is a particularly useful distinction because a program can contain a concurrency bug even when it has no data race. A tool designed to detect unsynchronized memory access isn't necessarily going to discover a broken reservation rule.

What we're protecting is an invariant. An invariant is a condition that our data structure must preserve. In this example, the number of tickets must never become negative, and a successful reservation must correspond to an actual available ticket. The critical section should cover everything required to preserve that condition.

Now let's solve the same problem with channels.

Instead of allowing request handlers to access the inventory directly, we give the inventory to a dedicated goroutine. That goroutine owns the count. Whenever a handler wants to reserve a ticket, it sends a reservation request through a channel. The owner receives the request, checks its private count, updates it if possible, and sends back the result. It can then handle another request.

Notice what changed. The mutex design allows several goroutines to call methods on the same inventory, but limits when they may enter the critical section. The channel design gives one goroutine responsibility for the inventory. Other goroutines communicate their intentions rather than manipulating its state.

Both designs serialize the reservation decisions. Neither lets you perform conflicting updates simultaneously. But their architectures differ substantially.

With the owner goroutine, you need to decide how callers receive their responses. You need to decide what happens when the service shuts down or when a request is abandoned. You need to consider whether a sender may be stuck waiting for the owner, or the owner may be stuck trying to deliver a response. These questions are solvable, but they are additional questions.

With the mutex, reservation can remain a plain synchronous method call. There is no additional goroutine to start or stop. There's no separate request protocol. For a small in-memory object, that simplicity is valuable.

On the other hand, suppose the inventory manager also receives periodic updates from a supplier, processes scheduled expiry events, and coordinates a sequence of state transitions. A long-lived goroutine that owns the state and receives different kinds of events might make the whole system easier to understand. It gives you a natural place to express an event-driven workflow. The extra machinery may now earn its keep.

Channels don't automatically enforce ownership, though. If you send a pointer to a mutable inventory through a channel and continue modifying the same inventory yourself, sending that pointer hasn't made future access safe. Channel communication supplies synchronization at defined points. It does not revoke the sender's access to the object. Exclusive ownership is a design convention that your program must maintain.

Let's return to the mutex design for a moment, because it has its own traps. Go's mutex is not reentrant. If a method acquires the lock and then calls another method that tries to acquire that same lock before it has been released, the second acquisition cannot simply succeed because the same goroutine requested it. You can deadlock yourself.

Also, a mutex must not be copied after it has first been used. This is one reason mutex-protected structs normally have pointer receiver methods. If you copy such a struct, you may accidentally create separate locks that no longer coordinate access to shared data. In Go, where copying values is so ordinary, this deserves special attention.

And avoid holding a lock across slow or unpredictable work unless you have a clear reason. A network request inside a critical section can make unrelated callers wait for a remote server. Moving that request outside the lock may help, but you must still preserve the invariant. For instance, you might reserve the ticket under the lock, release it, then contact a payment provider. If payment fails, you need an explicit policy for returning the reservation to the available inventory. A local mutex cannot make an external payment and an in-memory update into one indivisible transaction.

In production Go code, you'll also meet a read-write mutex. It allows several readers to hold read locks simultaneously, while a writer requires exclusive access. That sounds like an obvious improvement for a cache with many readers. But it adds overhead and complexity. A plain mutex may perform better when operations are very short. Start with the simpler design and measure if contention actually matters.

Here's our second exercise. You're building a file indexing service. Several workers receive file paths, extract information from those files, and produce metadata. The service also exposes a shared count of successfully indexed files. Would you choose channels or mutexes?

There is no requirement to choose only one.

A channel is a natural way to distribute paths to workers. Another channel might carry completed results to a collector. For a shared statistics object containing several related counters, a mutex can protect updates and consistent snapshots. If all statistics naturally belong to the collector, keeping them private there could eliminate the need for that lock. And an independent counter may even be a candidate for an atomic operation.

The decision depends on where the state lives and how the work is organized. A real Go program can happily use channels and locks together. They are complementary tools, not competing philosophies.

When designing your own concurrent type, try to make the locking invisible to its callers. Keep the protected state private. Provide methods that represent meaningful operations, such as reserve, release, or snapshot. Use the same mutex for all accesses that could conflict. And be careful when returning slices, maps or pointers: releasing the lock before returning a reference to internal mutable storage can expose the very data you intended to protect. Sometimes returning an independent copy is the better interface.

We've arrived at three ideas worth remembering. First, channels communicate between activities, while mutexes are a direct way to coordinate access to shared state. Second, protect the whole invariant, not merely individual reads and writes. Third, choose the architecture that expresses the problem with the least unnecessary coordination, and don't assume one primitive is inherently faster or safer than another.

In the next episode, we'll explore what happens when the goroutines we've created no longer have useful work to do, but can't finish. That's the problem of goroutine leaks. And the ownership decisions we've made today will help us understand who is responsible for preventing them.
