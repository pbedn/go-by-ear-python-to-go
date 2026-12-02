You have just written a small file validator in Go. It checks a configuration file and returns an error if something is wrong. You run it against a perfectly valid file. Your debugger tells you that the error pointer is nil. Yet the caller insists that an error occurred. How can both observations be correct?

This is not a race condition, and it is not a broken comparison operator. It is a consequence of how Go represents interface values. Once you understand that representation, you can explain this strange bug, understand what happens when you call an interface method, and decide when it makes sense to inspect the type of a value at run time.

Let's begin with the Python intuition. Suppose a Python function returns either an exception object or None. Returning exceptions as ordinary values is perfectly possible in Python, even though raising them is more conventional. The caller could test whether the result is None. A type annotation describing an optional exception does not introduce another layer of run-time state around that result. If the function returns None, the caller receives None.

Go gives you a different combination of these ideas. It has static type checking, but it can also retain information about a concrete type at run time. Interfaces are where these two worlds meet.

Recall the interface lesson. A Go interface describes a contract. A reader, for example, promises that a Read method is available with a particular signature. A file can satisfy that contract. So can an in-memory buffer. Neither implementation needs to declare that it belongs to a family of readers.

Now consider a variable whose declared type is a reader interface. We call that its static type. The compiler knows that the variable provides the Read method. It does not generally know which particular implementation will be stored there when the program runs. You can assign a file to it, then replace the file with a buffer. The variable's static type has not changed.

What changes is its dynamic type. At one moment it might be a pointer to a file. At another moment it might be a pointer to a buffer. Alongside that dynamic type is a dynamic value, which in our example is the actual pointer to the chosen object.

Think of an interface value as a pair: a concrete type and a value of that type. Keep that pair in mind throughout the episode. It is a conceptual model, not a promise about the exact layout of memory or the number of machine instructions involved.

The pair matters when you call Read. At compile time, Go checks whether Read belongs to the interface's contract. At run time, the call behaves according to the concrete implementation stored in the interface. A file reads from a file, and a buffer reads from memory. The caller can remain unaware of those details.

There is a useful restriction here. Even if the concrete file has a method for closing it, a variable declared only as a reader does not expose that method directly. The compiler checks the static contract, not every possible capability of the object that might arrive later. In Python, you could simply attempt to call close. In Go, you need a contract that includes closing, or an explicit check for that additional capability.

As with ordinary assignments, storing a struct copies its value, while storing a pointer copies the pointer and can preserve shared access. Even assigning one interface value to another compatible interface does not create an endless series of nested wrappers. The underlying concrete type and value are preserved. You may change the static contract through which the value is available, but you have not replaced the concrete implementation with an interface as its dynamic type.

Now we can return to our mysterious validator. An interface variable that has never been assigned a concrete value is nil. In our pair model, there is no dynamic type and no dynamic value. But a pointer variable can be nil in a completely different sense. Its type is already known. It simply does not point to an object.

Suppose we declare a custom validation error type. It contains information about the field that failed validation, and a pointer to that type provides the Error method required by Go's built-in error interface.

Inside the validator, we create a pointer to a validation error. Initially it is nil. If validation fails, we assign an actual error object to the pointer. Finally, we return the pointer from the function, whose declared return type is error.

Here is our first mental exercise. You can think about it silently, or simply keep listening. The configuration is valid, so the pointer remains nil. When the caller compares the returned error interface with nil, will that comparison report equality?

The important moment is the return from the function. Go is assigning a concrete pointer to an interface result. That assignment preserves the pointer's type, even though its value is nil.

So the answer is no. The returned interface is not nil. Its dynamic type is a pointer to a validation error. Its dynamic value is a nil pointer of that type. One part of the pair is present. The interface is therefore distinct from an interface that has no concrete type at all.

This is the typed nil trap. The surprising part is that the caller is doing exactly what idiomatic Go asks it to do. It checks whether an error is different from nil. The defect is in the producer, which accidentally returned a non-nil interface on its success path.

The solution is pleasantly simple. On success, return nil directly as the error result. On failure, return the actual validation error. That way, the interface communicates absence of an error in the conventional way. You do not need reflection or a special universal nil-checking helper in every caller.

What would happen if the caller invoked the Error method on the interface containing the nil pointer? That depends on the implementation. A pointer receiver method can deliberately handle a nil receiver. But if it tries to read a field through that nil pointer, it will panic. Calling a method on a genuinely nil interface is different: there is no concrete implementation to dispatch to, and that call panics.

So far, we have used the dynamic type to explain behavior that the interface normally hides. Sometimes, however, you really do want to ask what is inside. Go provides a mechanism called a type assertion.

Imagine a function receiving a reader. For an ordinary reader, it consumes bytes sequentially. But for a reader that also supports seeking, it can reposition itself before reading. Seeking is not a capability promised by the original reader interface.

A type assertion can ask whether the concrete value also satisfies a seeker interface. The checked form returns two results: a value with the requested static type, and a Boolean indicating whether the assertion succeeded. If it succeeds, you can call the Seek method through the new interface. If it fails, you can use your ordinary sequential algorithm instead.

Notice that we asked about a capability rather than a specific implementation. A file might support seeking. An in-memory reader might support it too. We do not have to maintain a list of concrete types that know how to seek. This is close in spirit to Python's duck typing, except that Go checks for the exact method contract, rather than merely discovering an attribute with a familiar name.

You can also assert a concrete type. For example, suppose an interface contains an integer. You can ask whether its dynamic type is int. This is an exact type check, not a numeric conversion. A floating-point value containing the mathematical number seven does not satisfy an assertion to int. Nor does a separately defined integer type automatically match int merely because it has the same underlying representation.

Go also offers a single-result form of the assertion. If the assumption is incorrect, the program panics. That can be appropriate for a genuinely established internal invariant, but the checked form is usually better when values come from an external boundary or when failure is an expected possibility. A failed checked assertion gives you the zero value of the requested type and a false Boolean. Do not ignore that Boolean: zero could also be a perfectly valid result of a successful assertion.

There is one more connection to our validation bug. An assertion can succeed even if the concrete value it recovers is a nil pointer. Success tells you that the type matches. It does not establish that the object exists or is safe to dereference.

If you have several possible types to consider, Go offers a type switch. A normal switch chooses a branch using values. A type switch chooses using the dynamic type of an interface. You could have one branch for strings, one for integers, another for a particular struct, and a default branch for everything else. There is also a nil case, which matches a genuinely nil interface, not every possible typed nil value.

Within a branch that names a single ordinary type, Go lets you work with the value through that more specific static type. Interface cases are useful too: they match concrete values that satisfy those contracts. If several cases could match, the first matching case wins. Put your more specific cases before broader overlapping ones when that distinction matters.

Here is the second mental exercise. Suppose you are writing a document importer. It receives a reader, and your algorithm can operate sequentially but has an optional faster path when repositioning is possible. Would you test whether the reader is a file, whether it is a buffer, or whether it supports seeking?

Think about what the algorithm actually needs. A new implementation might arrive next year that you have never heard of. The answer is to check the seeking capability, not the concrete identity. But if repositioning is essential for correctness rather than an optional enhancement, make the required capability part of the function's parameter contract from the start. Then the compiler can reject unsuitable arguments instead of leaving you to discover the problem later.

Type switches have a legitimate place, especially at boundaries that handle heterogeneous data. Think of inspecting values decoded from a loosely structured document. But a large switch over all the implementations of an interface can also be a warning sign. If every branch is just another way to perform the same operation, perhaps that operation belongs in the interface itself. This is a design judgment, not a language rule. Sometimes the list of supported types is intentionally finite, and a switch is the clearest expression of that policy.

There is a related distinction for errors. When an error has been wrapped with additional context, its outer concrete type may no longer be the original validation error. A direct type assertion or switch only examines the current value. The standard library provides errors As to search through wrapped errors for a matching type. Use the error-specific mechanism when you need to recognize a cause through wrapping.

Three ideas to take with you. First, an interface has a static contract and can carry a concrete type and value at run time. Second, a nil pointer stored in an interface is not a nil interface. Return a genuinely nil error on success. Third, type assertions and type switches reveal dynamic information, but they are most useful when that information serves a real design need.

In the next episode, we will compare this run-time flexibility with generics. Instead of asking which concrete type arrived after the program started, we will explore how Go can express relationships between types before the program runs. That distinction helps you choose the right kind of abstraction rather than reaching for an interface by habit.
