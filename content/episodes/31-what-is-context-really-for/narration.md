A customer opens a dashboard in their browser. Your server starts fetching account information, querying a database, and asking another service for recent transactions. Half a second later, the customer closes the tab. What happens to all that work?

If nothing explicitly tells your server to stop, it may continue doing work that nobody needs. A database connection remains occupied. Another service receives a request. Perhaps your server even retries a failed operation, despite having nobody left to deliver the answer to.

This is the problem behind one of the most common types in the Go standard library: context. You will encounter it in database libraries, HTTP clients, and countless application interfaces. It looks like an extra parameter at first. But understanding why it is there changes how you design services.

As a Python developer, you probably already know several ways to solve parts of this problem. A network client can have a timeout. An asynchronous task can be cancelled. A threading event can tell a worker to stop. A framework can provide request-local information, such as a correlation identifier used for logging.

Modern Python also has useful abstractions for coordinating asynchronous tasks. You can use a task group to manage related work, and an asynchronous timeout to limit how long an operation is allowed to run. Cancellation in asyncio normally works by delivering a cancellation exception to a task, giving it a chance to unwind and clean up.

Go brings several related concerns together through an ordinary interface in its standard library. The interface is called Context, and it is usually represented by a parameter named C T X.

The important distinction is that a context is associated with an operation, not necessarily with a particular goroutine. The same context can be passed to ordinary synchronous functions and shared by multiple goroutines. You do not need to be writing concurrent code yourself to benefit from it. A database driver or network library may do the waiting on your behalf.

Think of the context as a description of the circumstances under which some work should continue. Is the work still wanted? Is there a deadline? Is there a small piece of information associated with this request that several layers need to know?

Notice what is missing from this description. A context does not contain the actual algorithm. It does not own every resource used by the operation. And it does not automatically make a function interruptible. It communicates information that cooperating functions can use.

Let's follow the dashboard request. In a Go HTTP handler, the incoming request provides a context. The handler passes that context to the service responsible for loading the dashboard. The service passes it to the database layer and to an outgoing HTTP request. Each layer might have a different job, but all of them are working for the same incoming request.

If the HTTP server detects that the client connection has closed, or receives an applicable HTTP cancellation signal, it cancels the request context. The context is also cancelled when the handler returns. Libraries that observe the context can respond to this signal instead of continuing indefinitely.

How does a function observe cancellation? The Context interface provides a method named Done. It returns a channel. For now, you only need one property of channels: closing a channel can notify multiple receivers. Closing this particular channel announces that the operation should stop. Every interested observer can notice the same notification, including observers that begin listening after the cancellation happened.

Another method, called Err, explains whether the context was cancelled or its deadline expired. Before cancellation it returns nil. After cancellation it reports one of two standard errors, depending on why cancellation occurred.

There is no exception suddenly appearing in the middle of your Go function. The function can wait for the notification, check the error periodically, or pass the context to a library that understands it. A function doing a long computation without checking anything will simply continue computing.

This cooperation is deliberate. Stopping arbitrary code at an arbitrary instruction could leave shared data halfway through an update or resources in an inconsistent state. A cancellation signal allows the code responsible for the work to decide where it can stop safely. The price is that programmers and library authors must actually honor the signal.

Now consider deadlines. Suppose your dashboard has a total response budget of two seconds. You could give each database query and outgoing request its own two-second timeout. But if you make three calls sequentially, those separate budgets could allow much more than two seconds of waiting overall.

Instead, create a context with a two-second timeout at the beginning of the dashboard operation. A timeout describes a duration from now. The derived context records a deadline, which is a point in time. Downstream operations share that deadline. If the first operation consumes most of the budget, the second operation inherits whatever time remains.

You can also impose tighter local limits. Perhaps recommendations are optional, and you only want to spend a quarter of a second retrieving them. Derive a new context from the dashboard context with that shorter timeout. The recommendation request now has its own limit while still responding to cancellation of the dashboard as a whole.

The standard library functions With Cancel, With Deadline, and With Timeout all return a new context and a cancellation function. That second result matters. The code creating the derived context should arrange to call its cancellation function when it is finished with it. Often, the simplest approach is a deferred call immediately after creation. This releases associated resources without waiting for a timer to expire or an ancestor to be cancelled.

A deadline is a limit communicated to cooperative work, not a promise that every function will return by that exact moment. Cleanup can take time. Scheduling can introduce delays. Some external operations cannot be interrupted immediately. Treat the deadline as a budget and cancellation signal, not a hard real-time guarantee.

Here is a short prediction question. Thinking about it silently is entirely optional.

The dashboard context has one second left. You derive a child context and give it a ten-second timeout. Can that child continue working for ten seconds? And if you manually cancel the child, does the entire dashboard get cancelled too?

The key is the direction in which cancellation travels.

The child cannot extend its parent's lifetime. Its effective deadline is no later than the parent's deadline. But manually cancelling the child does not cancel the parent or other children of that parent. The recommendation service can give up without forcing the database operation to give up as well. Cancellation flows down through derived contexts, not back up.

This makes context derivation a convenient way to express a hierarchy of work. Broad limits are established near the boundary of the application. More specific limits can be introduced deeper inside it. Each owner can cancel the work for which it is responsible.

There is a surprisingly common way to break this entire arrangement. A function receives the request context, but when calling the database it creates a fresh context using Background. The programmer may have done this merely because a database method required a context and Background was easy to remember.

Background is a valid starting context. It has no deadline, no cancellation signal, and no associated values. It is useful when you are genuinely starting a new operation at a program boundary. But it is not a replacement for an existing request context. Using it in the middle of the dashboard call chain disconnects that part of the work from the original deadline and cancellation signal.

There is also a function called TODO. It provides another empty context and is intended for situations where the appropriate context has not yet been established. It does not give the work a timeout or magically discover the surrounding request.

The usual convention is to accept the context as the first parameter of a function that needs it, and pass it onward explicitly. That can feel repetitive compared with a Python framework that makes request-local state available implicitly. The advantage is that the caller can see the lifetime dependency and substitute a context in tests. The disadvantage is extra plumbing through layers that otherwise have little interest in cancellation.

The third job of a context is carrying request-scoped values. Suppose a middleware component assigns a correlation identifier to the dashboard request. The database and service layers need that identifier only when producing diagnostic logs. Passing it through every unrelated business method may make the application harder to read.

Go provides With Value to derive a context containing an additional key and value. Downstream code can retrieve that value. Deriving another context leaves the original context unchanged. Libraries normally define their own key types to avoid collisions between unrelated packages.

Python has a somewhat similar facility in its context variables module, which integrates with asynchronous tasks. Go's approach is explicit: the receiving function looks up a value in the context it was given. It is not automatically associated with the currently running goroutine.

This feature is useful, but it is easy to abuse. Suppose you are writing a function that searches products. It needs a search phrase, a maximum number of results, and perhaps a sorting preference. You could put all three into the context and make the function take only one parameter. But now the function signature no longer tells callers what information they must provide. Missing values and incorrect types may only be discovered at runtime.

Use ordinary typed parameters or an options structure for those inputs. Reserve context values for information associated with the request that needs to cross API boundaries, rather than arguments needed to define what a particular function does. And remember that safe concurrent access to the context itself does not make arbitrary mutable objects stored inside it safe to share.

Let's finish with a practical design question. A customer submits an order. Your handler must record the order and arrange for a confirmation email to be sent. Should the email worker use the incoming HTTP request's context?

Consider what happens when the response has already been sent successfully.

The answer depends on ownership. If sending the email is part of producing the response, using the request context may be appropriate. But if the email must still be delivered after the handler returns, it belongs to a different operation. The request context will be cancelled when the handler finishes, even if the request was successful.

A robust design might persist a job as part of recording the order, then let a separate worker process it under its own application-controlled context and timeout. Persisting the job also addresses a different problem that context cannot solve: the application might crash before sending the email. Simply starting a goroutine and giving it Background is not a reliable delivery strategy.

Similarly, cancellation of a request does not undo a database update or guarantee that a remote server did not receive an instruction. Cancellation and transaction rollback are different mechanisms. Your application still needs appropriate transaction boundaries and, where necessary, a way to handle repeated requests safely.

In practice, start at the incoming request or application boundary, preserve the context through calls that belong to that operation, and derive shorter budgets only where useful. Call the cancellation functions you acquire. Keep business inputs explicit. And do not add a context parameter to every tiny mathematical function just because you can.

Three ideas are worth remembering. First, context communicates the lifetime of an operation; it does not forcibly terminate code. Second, derived contexts inherit limits and cancellation from their parents, and can impose tighter limits of their own. Third, context values are for request-scoped information, not a substitute for a well-designed function signature.

In the next episode, we will examine what actually happens when a goroutine starts. That will help us understand why signalling that work should stop and knowing that work has actually finished are two very different things.
