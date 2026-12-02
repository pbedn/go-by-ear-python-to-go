Your command-line application refuses to start. It prints one line: no such file or directory. Which file? Was it the configuration file, a certificate, or the database? And should the program stop, or could it safely continue with defaults?

As a Python developer, you probably know this kind of debugging session. The interesting thing is that the program already had most of the information needed to answer those questions. Somewhere along the way, it failed to preserve it, or failed to communicate it.

Today we are going to look at Go errors not simply as a way to announce failure, but as a way for different parts of a program to cooperate when something goes wrong.

In Python, you might write a function that opens a configuration file, parses it, and returns a settings object. If opening the file fails, Python raises an exception. You might catch File Not Found Error around the operation and use a default configuration. Other exceptions, such as Permission Error, might be allowed to propagate.

Python keeps the successful path direct. Exceptions can carry structured attributes, tracebacks explain the execution path, and exception chaining preserves the original cause when raising a new exception.

Go makes a different choice about the ordinary control flow. Remember our earlier lesson on returning errors? A function commonly returns a result and an error. When the error is not nil, the caller decides what to do. The function doesn't automatically jump to an exception handler somewhere farther up the stack.

But that doesn't mean every caller needs a recovery strategy. In fact, most callers are not in a position to recover. And this brings us to the first distinction of the episode: handling an error is different from propagating it.

Suppose we are building a tool that reads a configuration file at startup. There is a function that reads bytes from disk, another that loads configuration, and a top-level function that starts the application.

The disk-reading function knows that an operating system operation failed. It doesn't necessarily know whether the file is optional. The configuration loader knows which file it was trying to load, and what those bytes were intended for. The startup function knows whether the user explicitly requested that file or whether it was just the default location.

The lowest layer is closest to the cause; the highest is often closest to the policy decision.

If the configuration loader cannot do anything useful after a failed read, it should return the error. That is propagation. If the startup function decides that a missing default configuration is acceptable, and deliberately substitutes valid defaults, that is handling. It has made a decision that allows the application to continue correctly.

Printing an error message is not, by itself, recovery. Neither is discarding the error and hoping the result is usable. Sometimes the correct decision is to stop the operation, return a failure to the user, and leave the rest of the system in a consistent state. Not every failure deserves a retry.

An operating system error may already identify the path and failed operation. But why did the application need that file? We could add that we were loading startup configuration.

The important word here is add. We don't necessarily want to replace the original information. We want to preserve the cause while supplying context that the current function actually knows.

Go's standard formatting package has a function called Error F, short for formatted error. It lets us build a new error with a message. One particular formatting option, pronounced percent double-u, wraps another error. The new error contains the original error in a form that Go's error inspection functions can discover.

Think of the result as a series of explanations, each supplied by a different layer. Starting the application failed because loading configuration failed, because opening a particular file failed, because the file did not exist.

That is not a stack trace. Ordinary Go errors do not automatically record the execution stack. Instead, wrapping can preserve an explanation of what operations failed. Those operations are meaningful to the application, not merely a list of function calls. If you need a stack trace as well, you have to arrange for that separately.

Return an error unchanged when you have nothing useful to add. Wrap where the extra context changes someone’s understanding.

So far we have mostly talked about information for humans. But the caller is a program, and the program needs information it can act on reliably.

How does startup recognize a missing file? Searching the error message for particular words is tempting. But messages can vary across platforms and versions. A string is an explanation, not necessarily a stable classification contract.

Go has a different mechanism. The file system package provides a predefined error value representing a missing file or directory. You may encounter these predefined values under the name sentinel errors.

A sentinel error is an agreed-upon value with a known meaning. Your program might define one to represent a missing configuration entry or an exhausted quota. A package can publish a sentinel and document the circumstances under which callers should expect it.

For a plain, unwrapped sentinel, direct equality may work. But consider our configuration loader, which has wrapped the original error to add context. The new outer error is not the same value as the original sentinel.

That is why Go provides a function in the errors package called Is. It asks whether an error matches a particular target, including errors inside wrappers. It can also respect matching behavior defined by an error type. For ordinary use, think of it as asking whether this failure belongs to a particular documented category.

Here's a short prediction you can consider silently, if convenient. Our configuration loader reads a file that doesn't exist. It receives the file system error, wraps it with a message explaining that it was loading configuration, and returns it. The startup function uses errors Is to check for the standard missing-file error. Will the added message prevent the match?

The answer is no. Assuming the loader used the wrapping mechanism correctly, the inspection can find the underlying match. In a typical file-reading failure, there may even be an intermediate error holding details of the failed file operation. Errors Is can inspect through those layers too. The human gets more context without losing the machine-readable category.

There is another surprisingly easy mistake here. The same formatting function also allows us to include an error as ordinary formatted text, using a formatting option pronounced percent vee. Both choices can produce an identical message. But ordinary formatting doesn't establish a link to the original error. The text survives, while the relationship doesn't.

That distinction matters in real applications. Suppose your tool used to handle missing configuration files gracefully. Someone improves the error messages by adding context with ordinary formatting. Now the missing-file check may stop working, even though the printed message looks completely reasonable. The program's behavior has changed because its error structure changed, not because its prose changed.

Sentinels are useful when the caller mostly needs a yes-or-no answer. But what if the caller needs details that vary from one failure to another?

Imagine our configuration parser discovers that the port setting is invalid. Perhaps the value is outside the acceptable range. The caller needs to know which setting was invalid, so it can point the user toward the right place to make a correction.

We can define a dedicated error type. It might be a struct with a field for the setting name and another field describing the problem. Give the type an Error method that returns a string, and it can satisfy Go's built-in error interface. If the method has a pointer receiver, a pointer to that struct satisfies the interface.

Remember our lesson on interfaces: the function can return the ordinary error interface while its concrete error carries richer information.

To extract that information, we use another function from the errors package, called As. While Is asks whether an error matches a target category, As can find an error assignable to a requested type and give us access to it. Like Is, it can inspect wrapped errors. There are also ways for custom errors to participate in that matching process.

For example, the standard library's file operation error type, Path Error, can contain the operation, the path and an underlying error. With errors As, a caller can retrieve that structured information even when other functions have added context around it.

A Python developer might recognize the similarity to catching a specific exception type and accessing its attributes. The difference is when and how that inspection happens. Python's exception mechanism transfers control to a handler. Go gives you an error value, and you explicitly decide whether to inspect it and what to do next.

There is a design cost to exposing all these details. Imagine your configuration package originally reads local files. Later you decide to load configuration from a remote service. If your public API has encouraged callers to depend on particular operating system errors, switching implementations could break those callers even if your function signatures remain unchanged.

Wrapping an underlying error makes that error discoverable. If callers are meant to rely on it, its meaning becomes part of the API contract. Sometimes that's exactly what you want. Other times a stable application-level error is a better boundary. A configuration provider might expose its own documented missing-configuration error regardless of whether the information came from a file, a database or a remote service.

Here is our second mental exercise. The application tries to load an optional default configuration file. A missing file is harmless. But suppose the file exists and the process lacks permission to read it. Should startup silently use defaults in both cases?

Probably not, under the policy we've chosen. A missing file is an expected condition. A permission failure could indicate a broken installation or an important configuration that the application cannot access. Treating every error as absence would hide that distinction. Check specifically for the documented missing-file condition. If it doesn't match, return the failure with useful context. And if the user explicitly requested a file, even absence may be a reason to stop.

In a command-line tool, a good practical arrangement is to let lower-level functions return errors with meaningful context, and let the command boundary decide how to report the final failure and which exit status to use. In a web service, the boundary might instead choose a safe response for the client and record diagnostic information for operators. Internal paths and other sensitive details need not appear in a public response.

As a default, avoid logging the same failure at every layer and then returning it as well. That often creates several log entries for one event. Log where you own the reporting decision, unless an intermediate layer has a separate reason to record something, such as a retry attempt. Wrapping and logging serve different purposes.

Go's explicit approach does cost us some repetitive checks, and Python's exception model can be particularly elegant when failures should travel through many layers unchanged. But Go makes the decision points visible and gives us ordinary values that can be inspected, stored and returned. The challenge is to use that explicitness to communicate something meaningful, rather than mechanically adding more checks and messages.

Take three ideas with you. First, handle a failure where you know what should happen next; otherwise propagate it. Second, add useful context while deliberately choosing whether to preserve the original error for inspection. Third, use stable error categories and structured details through errors Is and errors As, instead of treating message text as an API.

Next time, we'll look at what happens to the resources we've acquired along the way. A file may already be open when some later operation fails. Go's defer mechanism helps us keep cleanup close to acquisition, even when a function has several possible return paths.
