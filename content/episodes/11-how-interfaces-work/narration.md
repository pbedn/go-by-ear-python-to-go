Suppose you've written a Python program that generates a daily report. Originally, it sends the report by email. Later, someone asks you to send it through a messaging service instead. And when you test the program, you don't want to send anything at all. You just want to check what would have been sent.

In Python, you might pass in three different objects, each with a send method. None of those objects necessarily needs to inherit from the same class. The report generator just needs to know how to send a message.

Now you're writing that program in Go. You've learned that Go checks types before running your program. So perhaps you expect to declare an interface somewhere, and then explicitly announce that each implementation belongs to it.

But Go doesn't require that announcement. And once you understand why, you'll begin to see a rather different way of designing software. Instead of organizing everything around what an object is, you can organize the boundaries of your program around what a piece of code actually needs.

Let's begin with the Python intuition, because much of it transfers surprisingly well.

When a Python function receives an object and calls its send method, what matters at that moment is whether the object supports the operation. It might be an email client, a messaging client, or a tiny object you wrote five minutes ago for a test. You don't necessarily need a common parent class. That's the familiar idea of duck typing.

Python also lets you make this contract more explicit. With a typing protocol, you can describe the required method and its expected types. A static type checker can then recognize compatible objects without requiring them to inherit from the protocol. If you've used protocols in Python, you already have a useful starting point for understanding Go interfaces.

The difference is that in Go, this kind of compatibility is part of the language's ordinary compile-time type checking. It isn't an optional checking layer on top of dynamic method access. And the interface is also a type of value that your running program can work with.

Those two aspects are related, but separating them will make the whole subject easier. First, we'll ask which types satisfy an interface. Then we'll ask what happens when you actually store a value in one.

Return to the report generator. It needs one operation. Send a message, represented as a string, and return an error if something goes wrong.

You can describe that operation in Go with an interface named Sender. The interface contains a single method declaration. It specifies the method's name, the type of its argument, and its result type. It contains no implementation of the sending operation.

Now consider an email client. It has a method with exactly that name and signature. It satisfies Sender. A messaging client with a matching method satisfies Sender too. Neither client needs a declaration saying that it implements Sender. Neither even needs to know that the Sender interface exists.

This is called structural interface satisfaction. For the ordinary interfaces we're discussing today, compatibility depends on the methods provided by a type, not on membership in a declared class hierarchy.

Notice that the email client could have twenty additional methods. Perhaps it can configure authentication, manage templates, and check its connection. None of those extra capabilities prevents it from satisfying Sender. The interface describes a requirement, not a complete inventory of everything a client can do.

Go does insist that the method signature matches. Merely having a method called Send isn't enough. If the interface requires an error result but your method returns nothing, that type doesn't satisfy it. The compiler can detect the mismatch when you try to use it through the interface.

Of course, the compiler cannot prove that the method actually sends a message. A method that silently throws every message away could still satisfy the interface. The type system verifies the shape of the contract. Documentation, implementation, and tests are still responsible for its meaning.

This distinction matters in real libraries. Two methods can have compatible signatures yet disagree about whether a successful return means a message has been delivered, or merely queued for later delivery. If that difference matters to the caller, it belongs in the contract you document.

Now think about the relationship between the provider and the consumer. The email client provides a capability. The report generator consumes it. Because interface satisfaction is implicit, the report generator can describe the capability it needs without making the email client depend on the report generator's package.

You could install an email library today, write a suitable interface tomorrow, and discover that the library already satisfies it. There is no need to change the library's source code just to establish that relationship. If its signature doesn't fit, you might write a small adapter instead.

This is one reason small interfaces are so useful in Go. They allow independently developed pieces of software to cooperate without agreeing in advance on every abstraction.

But what exactly happens when the report generator receives a Sender?

Think of the interface value as carrying two pieces of information. The actual concrete type of the thing it contains, and the corresponding value of that type. This is a conceptual model, not a description of a particular arrangement of bytes in memory.

The report generator's parameter has the static type Sender. That is the contract known while compiling the function. At runtime, the actual value could contain a pointer to an email client. Or it could contain a pointer to a recording object used for testing. That actual type is called the dynamic type.

When the function calls Send through the interface, Go invokes the appropriate method for that dynamic type. The report generator doesn't need to choose between email and messaging itself. It doesn't need a chain of conditions checking which kind of client was supplied.

However, it cannot directly call a method that isn't part of Sender. Even if the particular email client has a method for resetting its connection, that operation isn't available through a variable whose type is Sender. The compiler checks the call against the declared interface.

That's a useful difference from ordinary Python duck typing. An interface is not permission to perform arbitrary operations and hope the object supports them. It is a deliberately restricted view of a value.

And remember our earlier lessons about value semantics. Passing a struct into an interface copies the struct value according to the usual assignment rules. Passing a pointer copies the pointer, not the object it points to. The interface doesn't magically turn everything into a Python-style object reference. Nor does it guarantee an independent deep copy.

This brings us to our first mental exercise. You can simply listen to the answer if you're occupied.

You've written a recording client for tests. Every time its Send method is called, it adds the message to a list stored inside a struct. You've defined Send with a pointer receiver, because the method needs to update the recorder.

You create a recorder variable. Calling Send directly on that variable works. Now you pass the recorder itself, not a pointer to it, into the report generator, which expects a Sender. Will that work too?

Think about the difference between calling a method and satisfying an interface.

The answer is no. When you call a pointer-receiver method on an addressable variable, Go can conveniently take its address for you. But this convenience doesn't change which methods belong to the value type's method set. The recorder value does not satisfy Sender. A pointer to the recorder does.

So pass the address of the recorder to the report generator. It can then call Send, and the original recorder collects the messages. With a value-receiver method, both the value type and its pointer type would have that method in their method sets.

This is a common surprise when learning interfaces. Just because a method call works on a variable does not mean that variable's type satisfies the corresponding interface.

There's another surprise, connected to our earlier discussion of nil.

Suppose a function returns an error. You know that an error in Go is itself an interface, and that returning nil conventionally signals success.

Now suppose the function creates a pointer variable of a particular error type. Nothing goes wrong, so the pointer stays nil. At the end, the function returns that pointer as its error result.

The caller checks the returned error against nil. Surprisingly, the check says there is an error.

Recall the two pieces of information in an interface value. In this case, the dynamic type is a pointer to that particular error type. The dynamic value is a nil pointer. The interface contains type information, so the interface itself is not nil.

A genuinely nil interface has neither a dynamic type nor a dynamic value. Returning a nil pointer through an error interface is different from returning nil directly as the error result.

The practical lesson is straightforward. When an operation succeeds, return nil explicitly as the error. Don't return a typed pointer that happens to be nil and assume it will become a nil interface.

We'll return to this subject in more depth later, because understanding it also helps when you need to recover a concrete value from an interface.

For now, let's apply the design idea to something you can find throughout the Go standard library.

Suppose your report generator doesn't actually send messages. It formats a report and writes its contents somewhere. During normal execution, you want to write to a file or to the terminal. During testing, you want to collect the output in memory.

The standard library already has an interface for this. It's called I O Writer. It describes one method that accepts bytes and returns the number of bytes written, together with an error.

A file can implement this contract. So can an in-memory buffer. The function generating the report can accept a Writer without knowing the destination. It can focus on producing the right content, leaving the mechanics of writing to whoever supplies the destination.

The standard library documents what a Writer must do, including how it reports incomplete writes. So the abstraction communicates more than a shared method name. It provides a shared vocabulary for behavior. That's what makes it useful across so many unrelated parts of a program.

There is no reason to invent a new interface for report destinations if Writer already describes exactly what your function needs. Reuse an existing contract when it fits. Create a new one when you have a distinct requirement.

Here's our second mental exercise. A colleague has written a storage client with methods for loading records, saving records, deleting records, and listing every record. You're building a report generator that only loads a single record at a time. Where would you define the interface, and which methods would it contain?

You don't need to settle on any particular syntax. Just consider which part of the program owns the requirement.

A reasonable answer is to define a small interface in the report generator's package, containing only the loading operation. The storage package can continue returning its concrete client. That client satisfies the report generator's interface if its loading method matches. Your test can supply a much smaller implementation that returns a known record.

Another consumer, perhaps an administrative tool, can define a different interface that requires deletion as well. Neither consumer needs to force its requirements on the other.

This is often called defining interfaces at the consumer boundary. It's a design guideline, not an obligation imposed by the language. There are also widely shared contracts, such as Writer, that deserve a common definition.

And there are plenty of situations where you don't need an interface at all. If you're working with a concrete data structure and there is no useful abstraction to express, adding an interface may only make it harder to discover which operations are available. An interface that mirrors an entire concrete type may create extra maintenance without providing meaningful independence.

Python's flexible objects can be especially convenient when exploring an idea or integrating a dynamic system. Go asks you to state the required behavior in advance, and that costs a little design effort. In return, the compiler can check the boundary, and other developers can understand the required capabilities without inspecting every possible implementation.

So remember three things. First, ordinary Go interfaces are satisfied implicitly by matching methods, not by joining a hierarchy. Second, an interface value has a static contract and may carry a dynamic concrete type and value. Those distinctions explain both method access and the nil trap. Third, make interfaces describe what a consumer needs, and avoid abstracting things without a reason.

In the next episode, we'll explore composition and embedding. Interfaces let different types play the same role. Composition lets us build larger behavior out of smaller parts. Together, they explain why Go can organize substantial programs without relying on classical inheritance.
