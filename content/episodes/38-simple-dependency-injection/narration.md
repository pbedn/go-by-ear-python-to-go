You have a service that sends a welcome message whenever someone registers. The code works beautifully in production. Then you write a test and discover that calling your registration function can send a real email. Suddenly, a perfectly ordinary piece of business logic is difficult to exercise without the outside world.

As a Python developer, you probably already know several ways out of this problem. But what would you do in Go? Would you install a dependency injection framework? Would you create an interface for every service? Would you build a registry of objects that your application can look up whenever it needs something?

You can do some of those things in Go. But there is a much smaller starting point. Give a function or a struct the things it needs, instead of making it responsible for finding or constructing those things itself. Today we'll explore why that simple idea becomes particularly useful in Go.

Consider the Python version of our welcome message service. Perhaps it imports an email client and calls that client directly. In a test, you can use the standard library's mock package to temporarily replace the name that your service looks up. This is a legitimate technique, particularly when working with existing code that wasn't designed for substitution. But the test needs to know where the dependency is looked up, which may change when the implementation is reorganized.

Alternatively, your Python service could accept a mail sender as an argument to its initializer. Production passes a real sender. A test passes an object that records messages in memory. Python's duck typing makes this easy. Type hints and protocols can make the expected behavior more explicit, too.

That second approach is already dependency injection. It doesn't require a framework in Python, and it doesn't require one in Go. The interesting difference is how naturally it fits together with Go's ordinary functions, concrete types, and implicitly satisfied interfaces.

Let's begin without an interface at all. Suppose your Go application has a component that prepares welcome messages. It needs a template formatter. The formatter is a concrete type, meaning that you know exactly which type you're working with. It has some configuration and a method that produces a message. There's no network connection, and it is fast and deterministic.

You could give your service a formatter as a field. Then write an ordinary function called New Service that accepts the formatter and returns an initialized service. That function is what Go programmers often call a constructor. But the language doesn't give it special constructor syntax. It's just a function. It can return a value, a pointer, or even an error along with the result, if initialization can fail.

Why bother passing the formatter? Perhaps several parts of your application use the same configured formatter. Perhaps the caller is responsible for selecting the language of the messages. Passing it in separates the decision about configuration from the work of preparing a message.

Notice something important here. We have injected a dependency, and we haven't created an interface. Dependency injection describes how the component obtains what it needs. It doesn't prescribe the type of that dependency.

In fact, if your formatter is easy to use in tests, a concrete dependency may be exactly what you want. You can instantiate the real formatter and check the actual message. Inventing a fake formatter just to avoid using a perfectly good real implementation can make a test less useful.

Now consider the email sender. That's different. It might open a network connection, require credentials, fail because of a remote service, or deliver a message that we cannot take back. Here we have a good reason to separate the behavior we need from the particular implementation providing it.

Imagine that our welcome service needs just one operation from its sender. Send a message to an address, and report an error if sending fails. It doesn't need to know how to authenticate, reconnect, or retrieve statistics. Those details belong to the sender.

In Go, the welcome service's package can declare a small interface called Sender, containing just that operation. A production mail client with a matching method satisfies the interface automatically. There is no need to change the mail client's declaration to announce that it implements the welcome service's interface.

This is an important architectural property. The mail client doesn't need to import the welcome package to learn about its requirements. The consumer, the welcome service, describes the behavior it needs. The producer, the mail client, provides that behavior. Somewhere else in the application, the two are brought together.

Often that somewhere is the main package, or a startup function called from it. This is sometimes called the composition root. It's the place where you assemble the pieces of the application. You load configuration, construct the mail client, construct the welcome service using that client, and then hand the service to your HTTP handler or command-line command.

You can follow the chain of ordinary function calls to see how everything is connected. If a constructor returns an error, you can handle it during startup, rather than discovering a configuration problem halfway through a request. Not every constructor can verify that a remote system will remain available, of course. Operations still need to handle failures at runtime.

Here's a short prediction exercise. Thinking about it is optional. Suppose the welcome service accepts its small Sender interface. We have a concrete mail client with a matching Send method, and that client has five additional methods. Does the client need to implement some adapter, or remove its extra methods, before we can pass it to the service?

The answer is no. Assuming the method signature matches and we pass a value whose method set contains that method, the client already satisfies the interface. Extra methods are irrelevant to that requirement. The welcome service can call Send through its interface, but it doesn't gain access to all the other methods through that interface. This is a useful kind of restriction: the service expresses exactly what it depends on.

Now imagine the test. Instead of constructing the real mail client, we construct a tiny type that has a Send method. It records the recipient and the message in memory, and returns no error. We pass it to the very same service constructor that production uses. Then we call the welcome operation and check what the recorder received.

For another test, we configure that little sender to return an error. Now we can check whether the welcome service reports the failure correctly. We don't need to disconnect the internet or wait for a remote timeout to reproduce it. The test deliberately controls the condition that matters.

These substitute implementations are broadly called test doubles. A stub supplies predetermined results. A fake often provides a simplified working implementation, such as an in-memory store. A recording double lets you inspect interactions. The terminology varies a little between testing traditions, but the important distinction is what the substitute actually does for the test.

There is a limit to what this test proves. A recording sender can demonstrate that our service requested the right message. It cannot prove that a real mail provider accepts that message, that authentication works, or that delivery succeeds. We still need appropriate integration tests for those concerns. Dependency injection makes isolation available; it doesn't make integration irrelevant.

Here is where things can become counterintuitive. After learning how easy Go interfaces are, you may be tempted to define a giant mail client interface in the mail package itself. It might contain a dozen operations, and every consumer would use that interface instead of the concrete client. It feels as though we have made the whole system more flexible.

But consider a second consumer, a monitoring component that only retrieves delivery statistics. It doesn't need Send. Meanwhile, the welcome service doesn't need statistics. If both accept the giant interface, a small fake for either consumer has to satisfy all twelve methods, even when eleven have nothing to do with the test. If the interface later gains a thirteenth method, existing implementations may stop compiling.

A different design is to have the mail package provide a concrete client, and allow each consumer to define the small interface it actually needs. One consumer asks for sending. Another asks for statistics. The same concrete client can satisfy both. Adding an unrelated method to the concrete client ordinarily doesn't force the existing consumers to change their interfaces.

This is a common Go convention, not a law that every interface must be private or have one method. A shared, stable abstraction like the standard library's Reader interface is useful precisely because independent packages agree on it. If several operations really form one coherent contract, keeping them together can make sense. The mistake is assuming every concrete type needs a matching interface before anyone has expressed a need for abstraction.

There is another trap. An interface holding a nil pointer is not necessarily a nil interface. Recall that an interface value has a dynamic type as well as a dynamic value. If we pass a nil pointer to a mail client into a Sender interface, the dynamic type is still present. A simple check for a nil interface will not catch that case. The call might then fail or panic, depending on how the method handles its receiver. Static typing verifies that the methods match; it doesn't prove that our dependencies are properly initialized. Build valid components at startup, and handle initialization failures explicitly.

Let's apply the idea to a different example. Suppose you're building a command-line utility that exports a report to a file. You want to test the generated output without touching the filesystem. What would you inject? An enormous filesystem interface containing operations for opening, deleting, renaming, and listing files? Or something smaller?

If you want to think about it, consider what the report generator actually needs. In this case it just needs somewhere to write bytes. The standard library already has an interface for exactly that purpose, called Writer. Give the generator a Writer. Production can pass an open file, while tests can pass an in-memory buffer. The caller that opened the file can also take responsibility for closing it and checking relevant errors. The generator itself need not know which destination was chosen. Of course, if the generator really needs to rename files, a Writer alone would not meet that requirement. Choose the abstraction to match the job, not the other way around.

For a single operation, an injected function can be even simpler. A component that needs the current time can receive a function that returns the current time. Production supplies the real clock function. A test supplies a function that returns a fixed instant. There's no need to invent a whole clock interface unless the component needs a richer contract, such as timers or other time-related operations.

As an application grows, manual assembly can become repetitive. A large dependency graph may justify code generation or a dependency injection container, a tool that constructs and connects components based on registered rules. Such tools can reduce repetitive wiring, and some can detect configuration problems before execution. Others resolve dependencies at runtime. The trade-off is another mechanism to understand when tracing startup, diagnosing errors, or changing the graph. Explicit wiring isn't free either: you have to maintain it, and constructor parameters can become unwieldy. When that happens, consider whether your components have too many responsibilities before reaching for more machinery.

The practical starting point is to keep construction separate from work, choose concrete dependencies when they already meet your needs, and introduce an abstraction when a consumer has a real reason to require one. Keep ownership and cleanup clear. Sharing a dependency also does not magically make it safe for concurrent use; that remains a property of the implementation and how you use it.

Three ideas to carry forward. First, dependency injection is ordinary parameter passing applied to component construction and use. Second, Go's implicit interfaces let consumers describe the behavior they need without forcing providers into a predefined hierarchy. Third, small, deliberate substitution points make tests simpler, but they do not replace testing the real system.

In the next episode, we'll explore how formatting, vetting, and other standard Go tools support the same goal: making a codebase easier to understand, verify, and maintain without relying on everyone inventing their own workflow.
