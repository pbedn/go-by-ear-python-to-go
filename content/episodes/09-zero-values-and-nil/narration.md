Suppose you're writing a little command-line application that processes log files. You need somewhere to collect the names of files that failed, somewhere to count occurrences of each error, and a buffer in which to assemble a report. In Python, you would probably create a list, a dictionary, and perhaps a string buffer. You know what each object can do because you've explicitly created it.

Now try the same thing in Go. Declare a slice of strings, without giving it a value. You can immediately append a file name to it. Declare a map from strings to integers in exactly the same fashion. Try to record your first error count, and your program panics. Declare a buffer from the standard library, and you can write to it straight away.

Why do these three apparently similar declarations behave differently? The answer is one of the most useful ideas for designing Go APIs: every type has a zero value, but not every zero value is equally useful.

In Python, a local name that has not been assigned a value cannot be read. An attempt to use it can produce an exception. When designing a class, you normally establish its initial state during construction, often in the initializer method. You might explicitly set a counter to zero, create an empty dictionary for each instance, and set an optional connection to None.

Python gives you considerable freedom over that initial state. You can validate inputs, choose sensible defaults, and construct several cooperating objects at once. Python's None is also an actual object, a singleton used for many kinds of absence. An empty list, on the other hand, is an existing object that happens to contain nothing. Both behave as false in a Boolean context, but they are not the same thing.

Go makes a different choice about initialization. When you declare a variable without supplying an initial value, the language gives it a predictable value based on its type. Integers begin at zero. Booleans begin as false. Strings begin empty. A struct, which is Go's way of grouping named fields into a value, begins with each of its fields at its own zero value. This applies recursively, even when one struct contains another.

Think back to our episode about assignment. In Go, a variable has a type, and that type determines the kind of value the variable contains. Declaring an integer doesn't create a slot that might contain nothing until you eventually assign a number. It already contains the number zero. You can increment it immediately.

This means that the compiler can let you read a declared variable without requiring a separate assignment first. It doesn't mean the value is necessarily meaningful for your application. A zero balance might be meaningful for a bank account. A zero customer identifier might not identify any customer at all. The language guarantees the starting value, not that the starting value satisfies every business rule.

Several Go types have a special zero value called nil. Nil is available for pointers, slices, maps, interfaces, functions, and channels. Unlike Python's None, it is not one universal object that can be stored in every variable. You cannot assign nil to an ordinary integer or string. Nor can you use an integer or a collection directly as a condition, the way you might in Python. You need a Boolean expression that says what you're testing.

Nil describes different kinds of absence depending on the type. And understanding those differences is more valuable than trying to memorize a list of rules.

Start with the slice. Remember that a slice describes a region of an underlying array. A nil slice has zero length and zero capacity, and it has no underlying array. There is nothing to index, but there is also nothing preventing you from starting a collection with it.

Go's append operation takes a slice and returns a slice. If the existing storage is insufficient, append obtains new backing storage. A nil slice has no capacity, so appending an element requires storage for that element. The returned slice is now usable as a collection with one item. You retain that returned value, rather than expecting the original slice variable to change by itself.

You can also ask for the length of a nil slice or iterate over it. The length is zero, and the loop does no work. This gives us a convenient pattern: declare a slice of file names, append names whenever a failure occurs, and return the slice when you're finished. You don't need a separate initialization step just to handle the possibility of finding no failures.

There is a subtle distinction here. You can also create a non-nil slice that has zero elements. For many ordinary collection operations, those two slices behave identically. But they are distinguishable by a nil comparison. When your API simply cares whether it has any elements to process, testing the length is usually a better expression of your intent than testing for nil. If your API deliberately distinguishes an absent collection from a present but empty collection, the distinction matters.

Now consider the map. A nil map also has length zero. Iteration does nothing. Looking up a key returns the zero value of the map's element type, and the optional second lookup result tells you that the key is absent. Deleting a key from a nil map is harmless.

But inserting an entry into a nil map causes a panic. You must initialize the map first, for example with the built-in make function. Unlike append, a map assignment doesn't return a new collection that you then store. The operation expects an initialized map in which it can place the entry. That's the API contract Go chose for maps. It is not a universal technical law about how dictionaries must work.

Here's a short prediction exercise. Thinking about the answer is optional. Suppose our log processor has two fields. One is a slice of failed file names. The other is a map of error counts. Neither field has been explicitly initialized. We append a name to the slice and keep the returned slice. Then we read the count for a particular error from the map. Finally, we attempt to increment that count in the map. Which step fails?

The append succeeds. The map lookup succeeds too, returning zero because the key is absent. The increment is where things go wrong. Incrementing a map entry requires writing the new count back into the map. Since the map is nil, that write panics. This is worth remembering because counting with a map is otherwise beautifully convenient in Go. Once the map exists, the missing key already reads as zero, so you can increment it without first checking whether the key exists.

Pointers introduce another kind of absence. A nil pointer does not point to a variable. Compare that with a pointer to an integer whose value happens to be zero. In the first case, there is no integer being pointed to. In the second, there is an integer, and its value is zero. Dereferencing the nil pointer panics. Dereferencing the pointer to zero gives you a perfectly ordinary number.

That distinction can be useful when designing configuration. Suppose a service accepts a retry limit. An explicitly supplied zero means never retry. An omitted limit means use the service's default of three retries. If you represent the limit as an ordinary integer, its zero value can't tell you which of those meanings the caller intended.

A pointer to an integer can represent the difference. Nil means the setting was omitted. A non-nil pointer means the caller supplied a number, which may itself be zero. Another option is to store a number alongside a Boolean that records whether it was supplied. Both approaches have costs. Pointers add indirection and require careful nil checks. A separate presence flag adds another field that must stay consistent with the number. If you don't actually need to distinguish omission from zero, the simplest integer field is often the best choice.

Python developers are accustomed to using None or a dedicated sentinel for precisely this sort of problem. The underlying design problem is the same. Go just makes the choice visible in the types you use.

There is one more kind of nil that deserves special attention, because even experienced Go programmers can encounter it by accident. A nil interface is not necessarily the same thing as an interface containing a nil pointer.

We'll study interfaces properly in a later episode. For now, you only need one mental model. An interface value can carry a concrete type and a concrete value of that type. For example, Go's error type is an interface. Different concrete types can represent different kinds of errors.

Suppose we write a function that validates a configuration file. We have defined our own error type, and we use a pointer to that type to represent a particular validation failure. When validation succeeds, that pointer remains nil. At the end of the function, we return the pointer as an error interface.

What the caller receives is an interface with a concrete type, namely a pointer to our validation error type. Its concrete value is nil. But the interface itself is not nil, because it still carries that type information. The caller checks whether the error is unequal to nil, and concludes that validation failed. We accidentally signaled a failure on the success path.

The fix belongs in the function that returns the error. On success, return nil directly as the error interface. On failure, return the actual error. A truly nil interface has no dynamic type and no dynamic value. You don't need to inspect machine-level memory layouts to understand this rule. Just keep the distinction between an empty interface value and an interface carrying a typed nil in mind.

Now return to that report buffer from the beginning. Go's standard library has a byte buffer type whose zero value is an empty buffer ready for writing. You can declare one and use it immediately. Another example is a mutex, a lock used to coordinate access to shared state. Its zero value is unlocked. No separate initialization call is required, although normal rules about locking and not copying a used mutex still apply.

These choices are deliberate API design. They let a larger type contain useful components without forcing its caller to initialize each component separately. A simple declaration can be enough to get a useful object. That reduces setup code and eliminates certain mistakes, such as forgetting to call an initialization function before using a buffer.

It also has limits. Consider an object representing an open connection to a database. Zero values cannot establish a network connection or supply credentials. A constructor, meaning an ordinary function that creates or configures a value, can validate arguments and return an error if setup fails. Making the zero value pretend to represent a working connection would be misleading. A good zero-value design does not mean avoiding constructors at all costs.

Here's our second mental exercise. You're designing a small word counter that contains a map from words to counts. You want someone to declare a counter and immediately call its method for recording a word. But you also want to avoid creating a map for counters that are never used. How would you make that work?

One solution is to initialize the map inside the recording method, only if the map is nil. Then increment the entry. A method that merely reads a count can read the nil map without creating it. The counter's zero value is useful, while the actual map is created when the first word arrives. This is called lazy initialization.

The method needs to be able to update the original counter, so in this design it uses a pointer receiver. And if several goroutines will call the method concurrently, you'll need appropriate synchronization. Lazy initialization isn't automatically safe for concurrent callers. A constructor that creates the map up front may be clearer if initialization is expensive, can fail, or involves several fields with shared invariants. It still wouldn't make concurrent map writes safe by itself.

This is the broader lesson for API design. Decide what the natural starting state of your type should mean. If an empty state is legitimate, making the zero value useful can simplify every caller. If important information is missing, use explicit construction or document what operations are valid before configuration. Don't hide absence just to avoid writing a nil check.

Keep three ideas from today. First, every Go type has a zero value, but it does not automatically represent a valid application state. Second, nil has type-specific consequences: you can append to a nil slice, read a nil map but not insert into it, and you must not dereference a nil pointer. Third, an interface containing a typed nil is not a nil interface. In particular, return a genuinely nil error when an operation succeeds.

Next we'll explore methods and structs in more depth, and see how these initialization decisions become part of the behavior of the types you design.
