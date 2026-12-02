You've been writing Python for years. A colleague asks you to build a small Go service that imports customer records. Before writing the import itself, you start designing a repository abstraction, a base importer, a hierarchy of custom errors, and a framework to connect everything. You've solved similar problems before. Surely this is what experienced engineering looks like.

But what if the most valuable thing you can bring to Go is the ability to recognize which of those decisions you don't need to make yet? Your experience is not the problem. The problem is carrying a solution across languages without checking whether the problem it solved came along too.

Today, we'll follow that little import service through four design decisions. We'll reconsider abstraction, inheritance, failure handling, and frameworks. By the end, you'll have a practical way to review your own Go code for habits that have outlived their usefulness.

In Python, there are good reasons to reach for these tools. A base class can supply a workflow while subclasses customize individual steps. A decorator can apply a common policy to a group of functions. Exceptions allow deeply nested operations to report failure without every intermediate function explicitly returning an error. A framework can establish conventions across a large team and handle complicated details that are unrelated to the application's domain.

None of that is inherently bad. And plenty of Python programs already use small functions, composition, and straightforward dependencies. Python's protocols even allow static type checkers to recognize compatible behavior without requiring explicit inheritance.

The shift in Go is about what you reach for first. The language gives you concrete types, packages, functions, and implicitly satisfied interfaces. Error values make ordinary failures part of function contracts. The standard library provides enough independent building blocks to assemble many small applications. Together, these features change the cost of postponing an architectural decision.

Start with abstraction. Our importer receives a stream of customer records. It parses them, validates them, and stores them. Your first instinct might be to define a universal importer interface. Every importer will have methods for initialization, loading, parsing, validation, execution, and cleanup. Maybe someday you'll import orders, invoices, and products too.

The difficulty is that you don't know yet whether those future importers share the same workflow. Perhaps orders must be imported transactionally, while customer records can be processed individually. Perhaps product imports require an external service. A universal interface forces these unknown requirements into a design you have already committed to.

In Go, you can start with a concrete function that imports customers. Give it an input that implements the standard Reader interface. A reader is anything capable of supplying bytes through the required Read method. The importer doesn't need to know whether those bytes come from a file, an HTTP request, or an in-memory string.

Notice where we've introduced abstraction. Not around the entire business operation, but around a capability we understand today. There is real variation in the source of bytes, and the importer doesn't care about that variation. The standard library already has a suitable contract.

For storing records, perhaps the importer needs just one operation: saving a customer. If you have a useful reason to substitute a database with a fake during testing, the importer can depend on a small interface describing that operation. The database type doesn't have to announce that it implements the interface. Its method simply needs to match.

There is a subtle advantage here. You can define that interface close to the code that consumes it. Another consumer may need to find customers rather than save them. It can define a different contract. The database implementation can satisfy both without knowing about either declaration.

This is not a rule that every interface must have one method, or that interfaces must wait until two production implementations exist. A stable boundary can justify an interface even when only one implementation exists today. The point is to describe a real requirement rather than to predict an entire family of possible objects.

The same reasoning applies to generics. A generic function is useful when the same algorithm genuinely works across multiple types. Making the whole customer importer generic because you might someday process a different entity is another decision that needs evidence. Generics solve a particular kind of reuse problem. They don't tell you which business processes belong together.

Now consider inheritance. Suppose your Python base importer has a method called Run. Run loads records and calls another method called Validate. A customer-specific subclass overrides Validate. When the inherited Run method calls Validate on the instance, Python can dispatch to the subclass's implementation. That's a familiar template method pattern.

Go has embedding, which can make methods of an embedded type available through an outer struct. It is tempting to interpret this as inheritance with different spelling. But embedding does not provide that same overriding behavior inside the embedded type's methods.

Here is our first optional mental exercise. A Go type called BaseImporter has a Run method that calls its own Validate method. A CustomerImporter embeds BaseImporter and declares its own Validate method. You call Run on the customer importer. Which validation happens? You don't need to remember any syntax; just consider which object owns the running method.

The answer is the base validation. The promoted Run method still has the embedded BaseImporter as its receiver. Its call to Validate uses that receiver. Calling Validate directly on the outer CustomerImporter would select the outer method, but that doesn't rewrite calls inside BaseImporter.

This is a particularly dangerous translation error because the code can compile and appear to work. A customer record might quietly bypass customer-specific validation. The problem isn't that Go lacks reusable behavior. The problem is assuming that embedding creates a virtual inheritance relationship.

A different design is to have the importer explicitly receive a validation function. When Run needs validation, it calls that function. Or, if validation needs several related operations, Run can accept an interface. Now the variation is an actual dependency rather than an implicit consequence of a type hierarchy.

This makes customization visible. You can follow the path from the importer to the function it was given. The cost is that you may write some forwarding code or pass dependencies explicitly. Python inheritance can be elegant when a stable hierarchy really exists. Go asks you to express those relationships differently, and sometimes that exposes the fact that the hierarchy was never essential.

The third habit concerns exceptions. In Python, you might catch an import failure at the boundary of the command or request. The parser raises an exception, the database might raise a different one, and intermediate functions need not contain explicit failure branches. You can use exception chaining to preserve the original cause, and context managers to release resources correctly.

In Go, a typical parser returns a result and an error. The caller checks the error before continuing. That check is an opportunity to decide whether to recover, add useful context, or return the failure unchanged. For example, an invalid customer record might be reported with its record number, while a database failure might stop the entire import.

A Python-shaped response to this is to build a helper that panics whenever an error is returned, then recover from the panic at the top. It can make the intermediate code look pleasantly short. But it changes an ordinary, documented failure path into nonlocal control flow. Panic stops normal execution in that goroutine and runs deferred calls while unwinding. Recovery has specific restrictions; it is not a general mechanism for catching failures from other goroutines, nor does it resume execution at the original call.

Go does have panic and recover. They have legitimate uses, including some internal implementations and boundaries that isolate unexpected failures. But routinely turning file errors or rejected input into panics makes ordinary failures harder to reason about. Prefer returning errors for those cases. Use defer for cleanup that should happen when a function exits, including during panic unwinding.

There is also no requirement to create a custom error type for every possible failure. If a caller needs to distinguish an error category, you can expose an appropriate sentinel error, which is a shared error value, or a specific error type. Go's errors package lets callers inspect wrapped errors. If the caller only needs a useful explanation, a contextual error message may suffice. The decision should follow what the caller can actually do with the failure, not the desire to mirror an exception hierarchy.

And avoid the opposite mistake: swallowing errors simply because they are values. Go lets you discard returned values in various ways. Explicit error handling gives you visibility, not automatic correctness. Nor does every layer need to log the same failure. Return it with meaningful context and decide where to report it.

Our fourth habit is framework-first development. Suppose the importer needs one HTTP endpoint. In Python, picking a web framework is often a sensible early decision. It supplies routing and request handling and may provide validation, dependency injection, documentation, and much more.

In Go, the standard HTTP package is a reasonable starting point for a modest service. You can connect a handler to a router, parse a request, call the import function, and translate its result into an HTTP response. Dependencies can be passed explicitly or captured by a function. Middleware, which is behavior wrapped around a handler, can often be expressed as ordinary functions too.

That doesn't make the standard library a complete application framework. You still need to decide how to authenticate users, limit request sizes, set timeouts, validate records, and manage database transactions. A well-chosen framework or library may provide significant value. A framework that gives your team consistent authentication or validation is solving a real problem. A framework chosen merely because every Python web project used one is solving a habit.

Here's our second optional exercise. Your customer importer now needs a command-line entry point as well as an HTTP endpoint. Both must import records using the same validation rules. Would you make the command line construct an artificial HTTP request, introduce a universal application framework, or extract an import operation that both entry points can call?

The third option is a strong starting point. Keep the import logic independent of HTTP and command-line concerns. Let each entry point translate its own input, cancellation, and errors at the boundary. Share the domain behavior, not the transport. If later requirements justify a framework, you can still adopt one without making your business logic depend on its request objects.

When reviewing your next Go program, ask what each layer buys you. Does an interface describe a capability a consumer needs? Does an embedded type really share useful implementation, or are you expecting subclass dispatch? Does an error have a clear route back to the caller? Is a dependency saving more work than the complexity it introduces?

Sometimes the answer justifies a sophisticated design. That's fine. Small programs can grow, and serious systems need real architecture. Simplicity is not refusing to create abstractions; it is making abstractions earn their place. There is a cost to waiting too long, just as there is a cost to guessing too early. If a boundary already matters for testing, security, or ownership, design it deliberately.

Keep three things from today. First, abstract around demonstrated capabilities rather than speculative families of objects. Second, express variation and failure through explicit contracts instead of translating inheritance and exceptions mechanically. Third, choose frameworks and layers for concrete problems rather than familiarity.

In the next episode, we'll explore the Go standard library's source. Reading how its APIs are built and tested will give you a better sense of where experienced Go developers draw these boundaries, and which details you should not rely on.
