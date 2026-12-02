Suppose you're building a program that reads a collection of files and sends each file to a worker for processing. The workers are fast, the reader is fast, and the program works perfectly in your first test. Then you add a second file, and suddenly the whole thing stops. No exception, no useful result, just a program waiting for something that will never happen.

If you've spent years writing Python, you might suspect a lock, or perhaps a missing await. In Go, the problem might be a single channel operation. And the interesting part is that the channel is behaving exactly as designed.

Today we're going to understand what channels promise, and just as importantly, what they leave to us. By the end, you should be able to reason about a channel without guessing how quickly a goroutine will run.

In Python, a natural way to connect a producer and a consumer running in different threads is a synchronized queue. One thread puts work into the queue. Another takes it out. You can give the queue a maximum size, and when it fills up, the producer waits. That's a useful way to prevent a fast producer from overwhelming a slower consumer.

Python also provides ways to track whether work has actually finished. A worker can report that it has completed a task, and another thread can wait for the outstanding tasks. Modern Python even provides a queue shutdown operation. So the idea of coordinating concurrent work through a queue is certainly not unique to Go.

What changes in Go is that communication is built into the language itself. Channels have a type, dedicated operations for sending and receiving, and rules about synchronization. And the default channel behaves differently from the Python queue you might have in mind. In Python's standard threaded queue, a maximum size of zero means there is no configured size limit. In Go, a channel with capacity zero has no storage for waiting messages at all.

That distinction is the heart of today's episode.

Consider a reader and a worker. The reader discovers a filename and sends it through an unbuffered channel. The worker receives a filename from the other end. If the reader arrives first, it waits. If the worker arrives first, it waits instead. Communication takes place when both sides are ready to participate.

This is often called a rendezvous. Think of it as a handoff, rather than dropping a package into a mailbox. Neither participant needs to know when the other was scheduled. They simply meet at the communication operation.

Notice something important here. When the send finishes, the reader knows that the filename has been handed over. It does not know that the worker has opened the file, parsed it, or saved the result. Receiving a job is not the same event as completing a job. If the reader needs confirmation of completion, that requires another part of the protocol, perhaps a result channel.

This is one reason channels are useful. They let us express a dependency between concurrent activities without writing our own waiting mechanism. The reader doesn't have to repeatedly check whether the worker is ready. A blocked channel operation normally allows the Go runtime to schedule other runnable goroutines. The goroutine is waiting, not deliberately burning CPU in a polling loop.

Now change the channel to have a capacity of two. The reader can send two filenames even if the worker has not started receiving. Those filenames can wait inside the channel. If the reader tries to send a third while both slots are occupied, it has to wait until there is room.

The worker experiences the other side of the same rule. It can receive when a value is available, but if the channel is open and empty, it waits for another value.

The buffer lets the two activities get slightly out of step. A brief burst of work doesn't immediately stop the producer. But the buffer is finite, so a sustained difference in speed eventually forces the producer to slow down. That's backpressure: the downstream consumer indirectly limits how quickly upstream work can be submitted.

Backpressure is valuable, but be careful about what you're limiting. A capacity of two means two queued values, not necessarily two jobs in the entire system. A worker might already be processing another job. Several producers might be waiting with additional values. And a single value could refer to a very large amount of memory. A channel capacity is not a complete resource budget.

Channels preserve the order of values in the channel. If one producer sends three filenames in sequence and one consumer receives them, the consumer gets them in that sequence. Add another producer and you cannot infer the combined order merely from the order in which you started the goroutines. Add several workers and their completion order can differ from their receive order. The channel doesn't make concurrent computation deterministic.

Here's a short prediction you can consider silently, if convenient. A function creates an unbuffered channel, sends the number seven, and then receives from that very same channel. There are no other goroutines involved. Does the function get seven back?

It doesn't. The function gets stuck at the send. It cannot reach the receive, because the send needs a receiver before it can finish. Now give the channel a capacity of one, and the same sequence works. The value waits in the buffer until the function receives it.

That may seem like a convenient fix. But suppose your design requires the send to confirm that another goroutine has actually accepted the work. Adding a buffer has changed the meaning of that confirmation. You've not merely optimized the program. You've altered its synchronization protocol.

There's another dimension to this protocol: visibility of memory. Suppose a worker prepares a result in memory and then sends a notification. A goroutine receiving that notification can rely on the writes that happened before the send, provided the program doesn't introduce conflicting unsynchronized access elsewhere. This is a real guarantee of the Go memory model, not just something that usually happens because the worker ran first.

An unbuffered exchange also gives synchronization in the opposite direction: the corresponding receive is ordered before the send completes. A buffered send can finish without any receiver participating yet, so you must not assume that same immediate handshake.

None of this means that sending an object makes the object permanently safe. Go sends values, but some values contain references to shared storage. A slice, for instance, describes an underlying array. Sending a slice does not make an independent copy of all its elements. If the sender keeps modifying that array while the receiver reads it, you can have a data race. A useful convention is to hand over ownership of mutable data, or to send a genuinely independent copy. The language does not enforce that ownership convention for you.

So far, our worker knows how to receive a job. But how does it know that there won't be any more jobs?

This is where closing a channel comes in. Closing is a statement about the future of sending. It means no more values will be sent through this channel. It doesn't mean throw away the values already waiting inside it. If two filenames remain in the buffer, the worker can still receive both normally.

After the last queued value has been received, subsequent receives return immediately with the zero value of the element type. For integers, that means zero. For strings, it's an empty string. That sounds dangerous, because either of those could also be legitimate data.

Go provides a two-result form of receiving. You get the value, and a boolean that tells you whether that value came from an actual send. If someone deliberately sent the number zero, you get zero and true. If the channel is closed and drained, you get zero and false. You don't need a reserved sentinel value that might collide with real data.

For the file worker, there's an even more convenient pattern. A range loop over a channel receives values until the channel has been closed and drained. It doesn't stop merely because the channel is temporarily empty. It waits for the next filename or for the end of the stream.

Who should close it? Typically, the sending side, or a coordinator that knows all senders have finished. That's an ownership convention, not a rule that Go automatically checks. A receiver with a bidirectional channel can technically close it. But if a producer tries to send afterward, the program panics. Closing the same channel twice also panics. Closing is not an operation you can casually repeat to make sure something is finished.

When several producers share one output channel, each producer should not close it independently. Arrange for one coordinator to wait until every producer has finished sending, then close it once. A wait group, a standard library mechanism for tracking completion of concurrent tasks, is commonly used here.

There's also a difference between a closed channel and a nil channel. A nil channel is an uninitialized channel value. Sending or receiving on it directly blocks indefinitely. Closing it causes a panic. It doesn't behave like an empty but finished stream. In a select statement, however, a nil channel is useful: its communication case cannot proceed, so you can effectively disable that case while allowing other cases to operate.

Let's return to the file-processing pipeline. Suppose the main function sends filenames to a worker. The worker receives the first filename, processes it, and tries to send a result back. But main is still trying to submit the second filename and isn't receiving results yet. Both channels are unbuffered. Main is waiting for the worker to accept more input, and the worker is waiting for main to accept output. Neither can reach the operation that would release the other.

This is a deadlock, a situation in which the necessary progress cannot occur because activities are waiting on one another. The Go runtime can report certain situations where the whole program is stuck, but don't depend on that as a general deadlock detector. A server may have many other active goroutines while just one request is permanently stuck.

A larger buffer might postpone our file pipeline's failure. A better structural fix is to arrange for submission and result collection to proceed concurrently. For instance, a producer goroutine submits filenames and closes the input when finished. Workers consume those filenames and produce results. A coordinator closes the result channel once the workers finish, while the main goroutine continuously receives results. Now each stage has a clear job, and each stream has a clear ending.

One more application question, which you can consider silently if convenient. Suppose that result collector only needs the first matching file. It receives a match and stops listening. Can the producer and workers safely carry on until they naturally finish?

Not necessarily. A worker might be blocked trying to send another result, with nobody left to receive it. That worker can then prevent other stages from finishing. Closing the result channel from the collector is not the solution, because the workers may still send. Instead, use cancellation, such as a context with a cancellation signal. Workers and producers can select between communicating and noticing cancellation, then return when their work is no longer needed. Any other blocking work must also be designed to finish or respond to cancellation. The point is to plan the exit path as carefully as the normal data flow.

When you design a real program, use an unbuffered channel when a direct handoff is useful. Use a bounded buffer when you intentionally want to absorb a burst or decouple stages briefly. Neither choice guarantees better performance. Measure if throughput or latency matters. And if you only need one goroutine to call a function and return its result, consider whether concurrency is necessary at all.

Here's what to remember. First, a channel coordinates communication, and its capacity changes when operations can complete. Second, closing means no more sends; existing values can still be received, and someone must own the decision to close. Third, safe communication is not the same as a complete concurrency design. You still need to account for shared data, completion, cancellation, and every operation that might wait forever.

Next time, we'll look at mutexes and why Go still needs them. Channels are excellent for coordinating activities, but sometimes the clearest way to protect shared state is simply to lock it.
