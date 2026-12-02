You publish a small Python library on Friday. On Monday, someone uses it in a way you never anticipated. They pass their own file-like object into a function. They catch a particular exception to decide whether to retry. They depend on the order in which you return results. None of these things seemed especially important when you wrote the library. But now they matter, because someone else's program depends on your decisions.

The interesting challenge in Go is not simply to make a library easy to write. It is to make a library easy to depend on, and easy to maintain without constantly breaking other people's programs. Today, we'll design one from scratch and consider which decisions we should make now, and which ones we should deliberately leave until later.

Suppose we want a small library for loading application settings. A command-line program needs settings from a local file. A web service might receive settings from a remote service. Tests need to supply a few lines of text without touching the filesystem. Our library has one job: interpret a simple configuration format consisting of names and values, separated by an equals sign.

In Python, you might expose a function that accepts a file-like object. Or you might create a class that holds configuration, with a class method for loading it. You could offer optional keyword arguments for validation and raise a custom exception when the input is malformed. These are all reasonable designs. Python also has conventions for distinguishing public and private names, and protocols for describing structural types to static type checkers. A well-designed Python library can be extremely stable.

Go brings a different collection of tools to the same problem. Exported names are controlled by the language. Function signatures are statically checked. Interfaces are satisfied implicitly. Errors are ordinary return values. These features help define a boundary between your library and its callers, but they do not choose that boundary for you.

Start with the call site. What does the simplest user actually need to do? They need to supply some text, receive settings, and know whether parsing succeeded. We could expose a function called Parse in a package called config. The caller reads that naturally as config dot Parse. We do not need to call it ParseConfig, because the package name already provides that context.

What should Parse accept? A filename seems convenient, but that couples interpretation to a particular way of obtaining the input. Instead, accept an I O Reader. That is the standard Go interface for reading bytes. An open file can satisfy it. So can a reader over a string in memory, or the body of an HTTP response. The parser does not need to know where the bytes originated.

This is an important distinction. We are not inventing an abstraction for every component of the library. We are identifying a real boundary where different inputs already exist, and using a standard abstraction to express it. Python developers will recognize the idea from file-like objects. Go makes the required method signature explicit and checks it when you pass an argument.

What should Parse return? Let's choose a concrete Config type, along with an error. Config provides a method called Get, which returns a value and a boolean indicating whether that setting exists. Internally, Config contains a map from names to values. We keep the map unexported, and we do not provide a method that returns that map directly.

Why hide something so simple? Because we might later store additional information about each setting, or organize the data differently. More importantly, if callers could mutate the map directly, they could bypass any rules we wanted to enforce. An unexported field gives us control over that part of the representation. It does not magically make every object immutable, but we can design this particular type so that its public methods never mutate the stored settings.

We can also make the zero value useful. A Config value that has never been initialized can behave like an empty collection of settings. Looking up a key simply reports that the key is absent. In Go, reading from a nil map is permitted. Writing into one is not. Our read-only design makes a useful zero value almost effortless. For another type, where initialization requires network connections or validation, a constructor might be necessary. Useful zero values are a design preference, not a universal obligation.

Now consider ownership. The caller opened the file. The parser reads from it, but should it close the file afterward? Our answer is no. Reading and owning a resource are different responsibilities. A function accepting an I O Reader has not necessarily been given something that can even be closed. We document that the parser consumes input and leaves resource cleanup to the caller. A separate convenience function that opens a file could close that file itself.

This kind of behavioral promise is as important as the type signature. Does the function consume all the input on success? What happens on failure? Can callers retain its output? Can they use it concurrently? A signature cannot answer all these questions. Good documentation explains the decisions that callers actually need to rely on.

Here's an optional prediction to consider as you listen. Suppose we return an interface instead of our concrete Config type. The interface contains just one method, Get. A user writes a fake configuration implementation for their own tests. Next year, we add a second method to our interface, called Keys, because we want callers to enumerate the available settings. Would that be a harmless addition?

Think about what the compiler knows about the user's fake configuration.

The answer is no, not necessarily. Their existing type no longer satisfies the expanded interface. Any place where it must satisfy that interface can now fail to compile. We have changed the requirements for every implementation, including implementations that we do not control.

This is a surprising contrast with adding a method to a concrete type. That is generally a more compatible extension, although even there, embedding and method-name conflicts can create exceptions. Returning a concrete type gives us room to offer new capabilities without automatically demanding more methods from every external implementation.

And the caller who wants a fake configuration for testing does not lose that ability. Their application can define its own small interface containing Get. The real Config satisfies it implicitly. Their fake satisfies it too. We do not need to anticipate every consumer's abstraction in the library itself. This is one reason Go developers often define interfaces near the code that consumes them, rather than designing a large family of interfaces around every implementation.

There are legitimate reasons to return interfaces, of course. A library may deliberately expose several interchangeable implementations behind one contract. But if our parser always produces the same kind of configuration object, a concrete return type is a good starting point.

Next, error behavior. A missing setting and a malformed configuration file are different situations. Missing settings can be a normal outcome of looking something up. A boolean communicates that directly. Invalid input is a failure of parsing, so Parse returns an error. We decide that failure produces no usable partial configuration. The parser also has a documented line-size limit, so an unusually long line can fail even if its syntax is valid. That is a deliberate contract, not something Go enforces for every function returning a value and an error. Another parser might legitimately return partial results, provided it explains how to use them.

Suppose a line has no equals sign. We want an error message that identifies the line. But perhaps a caller also wants to distinguish malformed input from a temporary failure while reading the source. We can expose a named error value for invalid input and wrap it with additional context, such as a line number. Callers can use the standard errors package, specifically its Is function, to recognize that category without comparing human-readable messages.

Python has a similar separation when you catch a custom exception class rather than compare its message. Python also supports exception chaining. Go's equivalent design question is which error relationships we want to make programmatically visible. If we wrap an underlying file or network error, callers may be able to inspect that cause. They might then build retry logic around it. If we later change our underlying implementation, that behavior may become hard to preserve.

So we should not expose every internal error relationship automatically. Sometimes preserving a cause is exactly what users need. Sometimes a stable library-level category is a better boundary. In our example, preserving reading errors is useful because the caller supplied the reader in the first place. But we should make that decision explicitly. Error text is primarily for humans unless we specifically promise otherwise.

Now imagine the library grows. Users want to allow duplicate keys or choose a different separator. Go has no Python-style default parameter values or keyword arguments at the call site. Changing Parse to require an additional argument would break existing calls. Even replacing the signature with a variadic option parameter, which permits the old direct calls, could break callers that store Parse in a variable of its original function type.

A straightforward alternative is to leave Parse alone and introduce ParseWithOptions, accepting a small options struct. The original function delegates to the new implementation using the established defaults. Named fields in a struct literal make the new call reasonably readable. We still need to define what zero values mean and avoid silently changing the existing defaults. An options struct is not automatically future-proof, especially if callers use positional struct literals or depend on the type being comparable.

There are more sophisticated options patterns, and they can be useful for libraries with many independent settings. But they also create more concepts for the user to learn. Before adding one, ask whether a single function and a small configuration type are still enough. Simplicity is not refusing to support useful features. It is avoiding commitments until we understand what those features require.

Package boundaries follow the same principle. Keep parsing and the configuration value together while they form one coherent concept. Do not create separate packages named models, interfaces, helpers, and parsers just because those categories sound familiar from a larger application. Every package introduces another boundary and another dependency decision. Go does not permit import cycles. Splitting tightly coupled concepts prematurely can make the design harder to change.

If implementation code grows into a distinct subsystem that should not be imported by outside users, an internal package is available. The Go toolchain restricts who may import it. But a private function in the original package is often sufficient. A package should earn its existence by expressing a useful responsibility, not merely by containing a certain number of files.

Consider one final optional exercise. We release version one. The parser treats duplicate settings as invalid. A user requests that the last value win instead. We could change the existing parser without altering its signature. Is that a compatible update? And how might we support both users?

The compiler cannot tell us whether this change is safe.

A program might rely on rejecting duplicate settings because duplicates indicate a deployment mistake. Silently accepting them changes the meaning of its input. We could preserve the original behavior and offer the alternative through an explicit new option. That makes the new capability available without surprising existing callers. If we deliberately choose an incompatible redesign, Go modules normally use a new major version in the module path starting with version two. That makes the transition explicit rather than pretending that nothing changed.

In practice, write tests that act like real users of your library. Import its public package from a separate test package. Feed a string reader into the parser. Test empty input, an empty value, a missing key, a duplicate key, and a reader that fails. Assert the error categories you promise, not every character of a diagnostic message. These tests protect behavior, not just implementation. They also reveal whether the public API is pleasant to use.

The goal is not to freeze every decision forever. A stable library leaves room for better algorithms, improved diagnostics, and new capabilities. What it avoids is forcing its users to follow every internal refactoring. That distinction is what makes a small library capable of surviving a long time.

Remember three things. First, design around actual caller needs, using concrete types and narrow interfaces where they fit. Second, treat error behavior, ownership, and defaults as part of your public contract. Third, keep package boundaries and compatibility commitments deliberate, and test them from a caller's perspective.

In our final episode, we'll bring those ideas together by reasoning through a complete Go program before writing it. A clear mental design is not a substitute for testing, but it tells us what the tests should prove.
