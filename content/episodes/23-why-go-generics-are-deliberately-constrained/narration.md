You've written a small Python function that returns the first element of a sequence. Today you use it with a list of strings. Tomorrow you use it with a list of integers. Nothing about the algorithm needs to change. But when you move to Go, you discover that a slice of strings and a slice of integers are different types. How do you write the function once without giving up the information about what comes out of it?

That's the problem generics address. And understanding when not to use them is just as important as learning how they work.

Let's start with your Python intuition. Python lets you write the function with no type annotations at all. The function attempts to retrieve an element, and whether that works depends on the object it receives. You can also use modern Python type hints to describe a relationship between the input and output. A type variable lets a static checker understand that a function receiving a sequence of strings should return a string, and that the same function receiving a sequence of integers should return an integer.

That's a useful abstraction. Python doesn't need those annotations to execute the function. Its ordinary runtime doesn't enforce them simply because you wrote them. You can choose how much static checking is appropriate for your project.

Go makes a different choice. The compiler checks the types of arguments and the operations inside a function as part of compiling the program. Before Go introduced generics in version one point eighteen, there were already ways to write reusable code. Interfaces, in particular, were available from the beginning. But interfaces alone couldn't conveniently express every relationship between types.

Consider that function returning the first element. You could write one version for strings, another for integers, and another for your own record type. That's easy to understand. It also means repeating the same logic. Alternatively, you might return an empty interface, known in modern Go as any. But now the caller has a value whose static type is any, rather than the specific type it originally wanted. And a slice of strings cannot simply be passed where a slice of any is expected. Those are different slice types.

Generics give us another option. We can describe a function with a type parameter, which is a placeholder for a type that will be supplied when the function is used. Let's call it T. The function receives a slice of T and returns a T, along with a Boolean telling us whether the slice contained an element. When we call it with strings, T becomes string. When we call it with integers, T becomes int. We don't need to tell the compiler the type explicitly in these examples, because it can infer it from the argument.

Notice what we've gained. The algorithm is shared, but the result has a specific static type. A caller that passes a slice of customer records gets a customer record, not a value that needs a type assertion before it can be used as one.

There is a second part to the declaration, though. Every type parameter has a constraint. A constraint tells Go which types are permitted, and therefore which operations we can perform on values of that type. For our first-element function, the constraint is any. That makes sense. Retrieving the first element of a slice doesn't depend on what the elements themselves can do.

We can check the length of the slice. We can index into it. We can return an element. But the fact that its element type is any doesn't allow us to perform arbitrary operations on the elements. We cannot add two values of T together, because some possible types don't support addition. The compiler doesn't need to wait until somebody calls the function with a problematic type to discover this error.

Think about a different function. You have a collection of measurements and you want to calculate their sum. You'd like the same function to handle integers and sixty-four-bit floating-point numbers. This time, any is too broad. We need to describe a smaller collection of permitted types. Go lets us express such a constraint using an interface containing a union of type terms. A union here simply means that the type can belong to either of the alternatives.

Suppose we allow types whose underlying type is int or float sixty-four. Both support addition. Inside our function, we declare a total of type T. It starts at the zero value for that type. Then we walk through the slice and add each element to the total. The compiler knows that addition works for the types we admitted. And the result is still of type T.

The phrase underlying type matters. In Go, you can define a new type called Score, based on int. Score has its own identity, even though its underlying type is int. A constraint that names only the exact type int does not automatically admit Score. A constraint that explicitly allows types with underlying type int does admit it. In written Go, the tilde symbol expresses this second option.

That distinction lets an algorithm work with meaningful domain types without stripping away their identity. You could sum a slice of scores and get a Score back. However, that doesn't mean scores and every other integer-based quantity are interchangeable. The constraint tells us about permitted operations, not the business meaning of those operations.

Here's an optional prediction to consider as you listen. Suppose we have that sum function accepting integer-based or floating-point-based types. We call it with a slice of Score values. What type does the function return? And if we pass a slice of strings, will it accept that too, since strings in Go support addition for concatenation?

The result of summing scores is another Score. The type parameter was inferred from the slice elements, and the result preserves that type. But the string slice is rejected. Strings can be concatenated with addition, yet they weren't included in our constraint. Supporting one operation is not enough to satisfy a constraint that explicitly admits a different collection of types.

This brings us to the philosophy of Go generics. Instead of expressing an algorithm against an unspecified object and discovering what works during execution, we state the relevant requirements up front. That makes the function's contract inspectable. It also imposes a cost: we have to think about the permitted types before the algorithm is complete. In Python, exploring a new algorithm with duck typing can be wonderfully quick. In Go, a little extra work on the contract can make subsequent use more predictable.

There is another surprise waiting for Python programmers. Go uses interfaces both for ordinary polymorphism and for generic constraints. Those two uses are related, but they solve different problems.

Return to the idea of reading data from a file, an in-memory buffer, or a network connection. Go's standard library has an interface called I O Reader. It specifies a Read method. A function accepting that interface doesn't need to know which particular object supplies the bytes. It simply calls Read. This is the ordinary interface approach, which we encountered in the previous episode.

Could we rewrite that function using a type parameter constrained by I O Reader? Often, yes. But if all we're doing is calling Read and returning text or an error, what would that achieve? The caller doesn't need to recover the original reader's concrete type from the result. The ordinary interface already describes everything the function needs. Adding a type parameter would usually create more notation without improving the contract.

Contrast that with a function that searches a slice and returns one of its elements. Here the exact element type matters to the caller. A type parameter maintains that connection. This is a useful distinction: interfaces are often the right tool when you need interchangeable behavior; generics are often the right tool when an algorithm or data structure needs to preserve a relationship between types. These aren't mutually exclusive techniques. A constraint can itself require methods, and generic types can implement ordinary interfaces.

Consider one more trap. Suppose you're building a generic container and decide that any is the most flexible constraint. Later you implement a method that checks whether the container contains a particular value. In Python you might write an equality comparison and let each object decide how to respond. Go won't allow equality between arbitrary values of a type parameter constrained by any. Slices, for instance, cannot be compared directly to other slices with the equality operator.

Go has a built-in constraint called comparable for types that support equality. For many ordinary uses, such as comparing strings or integer identifiers, this is precisely what you need. There is a subtle exception involving interface type arguments: an equality comparison can still panic if the interface contains a value that cannot be compared. The technical companion explains that corner case. The broader lesson is that constraints are not an unlimited guarantee of meaningful or successful operations.

Sometimes you want to compare values according to your own rules anyway. Two customer records might count as equal when their customer identifiers match, even though their addresses differ. You could accept a comparison function supplied by the caller. Now you don't need to impose the same equality operation on every possible element type. You've separated the reusable search algorithm from the particular policy for deciding what matches.

In fact, the standard library already offers many reusable slice operations. Before writing your own generic search or sorting utility, check whether the slices package provides what you need. The point of understanding generics is not to reimplement the standard library. It's to recognize the shape of the abstraction when you encounter it and make sensible decisions in your own programs.

Let's apply this to a small command-line program. It reads a configuration file, parses a collection of jobs, and processes each job. You're thinking about introducing a generic processing framework before writing the second kind of job. What should you do?

If you like, think about which of the three tools we've discussed would be most appropriate. Concrete types, interfaces, or generics. There isn't a single answer independent of the requirements, so consider what actually varies.

If you currently have one job type and one processing algorithm, start with a concrete function. It names the job directly and exposes exactly what it needs. If several job implementations need to be executed through a shared Run method, an ordinary interface may be the simplest way to express that behavior. If you discover a collection algorithm that works identically on slices of jobs, results, or messages, while keeping their respective element types, that's a stronger candidate for generics.

The important step is to identify the repetition. Don't start with the most general abstraction imaginable and try to force your application into it. On the other hand, if you are designing a reusable library and the type relationship is already clear, there is nothing wrong with designing a generic API from the start.

There is also a performance question. You may wonder whether a generic function is automatically faster than a function accepting an interface. Don't assume that. Go's language rules specify how generic code behaves, not a universal machine-code strategy or performance ranking. The compiler can use different implementation techniques, and the result depends on the code and the compiler. If speed or memory matters, measure representative workloads rather than choosing an abstraction based on a slogan.

So remember three things. First, a type parameter preserves a relationship between types, allowing you to reuse logic without throwing away static type information. Second, a constraint limits which types and operations the generic code can rely on. Third, choose the simplest abstraction that matches the actual variation: concrete types for specific problems, interfaces for interchangeable behavior, and generics for reusable type-aware algorithms and structures.

In the next episode, we'll move from types to memory and ask when Go puts values on the heap. As with generics, we'll distinguish what the language promises from the decisions the compiler makes on our behalf.
