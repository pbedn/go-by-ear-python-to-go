Suppose you're building a command line tool that processes a large collection of files. Every time a file is processed, you increment a counter. It's a tiny piece of functionality, but you want to keep the counter and its operations together. In Python, you might create a class, give it an attribute for the count, and write a method that increments it.

Now you open a Go project. You find a type containing the count, and you find an increment method. But there is no class. Stranger still, two methods on the very same type can receive the counter in fundamentally different ways. One can work on a copy, while the other can work on the original. And from the caller's perspective, both method calls might look almost identical.

Understanding that distinction is more useful than memorizing the syntax for a Go method. It changes how you design state, how you expose behavior, and how you decide whether two parts of a program are working with the same thing.

In Python, a class gives you a familiar place to organize all of this. It defines a type of object, describes behavior through methods, and often establishes initial state through an initializer. When you call an ordinary instance method, Python supplies the instance as the argument conventionally named self.

If you assign your counter to another Python name, you haven't created a second counter. Both names refer to the same object. Incrementing the counter through either name changes what the other name observes. That's a perfectly useful model, especially when your program contains objects representing ongoing work, connections, or sessions.

Of course, Python doesn't force you to build everything with mutable classes. You can use immutable objects, ordinary functions, or dataclasses, and you can explicitly copy objects. But sharing an object through assignment is a normal part of the Python mental model.

Go gives you another starting point. Rather than starting with the question of what class to create, you can start by asking what data you need to represent, and what operations make sense for that data.

A struct is one way of representing it. The word struct is short for structure. Think of it as a collection of named fields with declared types. A file processing result might contain a filename, a byte count, and a flag indicating success. A counter might need only one integer field.

A struct doesn't have to be a passive record forever. You can define a named type based on that struct and associate methods with the type. The declaration of a method is separate from the declaration of the fields. They can live in the same source file, or in different files belonging to the same package.

This is where Go's notion of a receiver enters the picture. A receiver is a special parameter of a method. It tells Go which type the method belongs to, and it gives the method access to the particular value on which it is operating. In that sense, it plays a role similar to self in Python.

But Go makes an additional distinction. The receiver has a declared type, and that type can represent either the counter value itself or a pointer to a counter.

Remember the earlier lessons on assignment and pointers. When Go passes an argument to a function, it passes a value. Methods follow the same principle. The receiver is no magical exception to the rules we already know.

Start with a counter containing the number zero. Suppose you write a method called Next, which receives a counter value, adds one to its count, and returns the modified counter. The method is operating on its own copy of the value. The original counter still contains zero. The returned counter contains one.

That's not a failed mutation. It's a useful operation that produces another value. Consider a configuration describing how a program should run. You might deliberately produce a variation of a small configuration without changing the existing one. For a type whose data is safe to copy, this style can make the effects of an operation easy to understand.

Now consider a method called Increment. You want this operation to update the counter you already have. Give the method a pointer receiver instead. It receives a copy of the pointer, but the pointer leads to the original counter. Through that pointer, it can modify the original integer field.

This is an important distinction. Go is still passing a value. Passing a pointer does not change the argument passing model. What changes is the kind of value being passed, and therefore what the method can reach.

There is a convenient feature here that initially makes the distinction less obvious. If you have an ordinary counter variable, Go allows you to call its pointer receiver method directly. You don't need to explicitly take the address of the counter every time. The compiler can do that for you because the variable is addressable. That means there is a location in the language's model whose address can be taken.

So a method call with a dot followed by Increment can update your variable, even though the variable itself was declared as a counter rather than a pointer. The receiver declaration is what tells you how the method operates.

That convenience has limits. Suppose your counters live directly inside a map. You retrieve a counter by its key and try to invoke a pointer receiver method on that map entry. Go rejects the call. A map element isn't addressable in the required sense. You can retrieve the value into a variable, update it, and store it back. Or, if shared identity is appropriate, you can design the map to contain pointers to counters in the first place. Those are two different designs, not just two ways of spelling the same thing.

Here's a short prediction to make mentally, if you feel like it. No need to interrupt what you're doing. You have a Go counter containing zero. You assign it to a second counter variable. Then you call the pointer receiver Increment method on the second variable. What does the first counter contain?

The key is to consider the assignment before considering the method. The assignment copied the counter, including its integer field. There are now two independent counter values. The Increment method receives a pointer to the second one, so the first still contains zero. The second contains one.

Had you instead copied a pointer to the first counter, both pointers would lead to the same counter. Then incrementing through either pointer would change the count observed through the other. The difference is not primarily about method syntax. It's about what you copied and what you chose to share.

There is a tempting conclusion here that we need to avoid. You might think that a value receiver means a method cannot change anything outside itself. That would be true for changes to the direct integer field of our counter. But not for every possible struct.

Think back to slices. Suppose you have a type representing a collection of measurements, stored in a slice of integers. You copy the struct and call a value receiver method that changes the first measurement. What has been copied? The struct contains a slice value, which describes a portion of an underlying array. Copying that slice does not copy the array's elements. The original struct and the method's receiver can still reach the same array.

Changing a measurement through the receiver can therefore change what the original struct observes. The receiver really is a copy. The surprise is that the copy contains access to shared storage.

So don't read a value receiver as a declaration of immutability. And don't read a pointer receiver as proof that a method will mutate something. A pointer receiver can simply inspect the object. You have to consider the type's fields and the operation's contract as well.

There is another reason to separate methods from the idea of classes. Methods in Go are not restricted to structs. The standard library defines a type called Duration, in the time package. Underneath, a duration is an integer representing a number of nanoseconds. Yet a duration has methods that can express its value in seconds or other units. You can give a locally defined numeric type meaningful behavior without wrapping it inside a struct solely to obtain methods.

The language also prevents you from arbitrarily attaching methods to a type owned by another package. You can define a new type of your own and attach methods to that instead, but the new type doesn't automatically inherit the original type's methods. This keeps the ownership of a type's declared behavior relatively clear.

These choices are useful because they separate several decisions that are often grouped under the idea of a class. You decide how to represent data. You decide what operations belong to that type. And you decide when the program needs shared identity rather than independent values. You can also organize behavior into ordinary package functions when there isn't a natural receiver.

There are trade-offs. Python's class model offers flexible runtime behavior and inheritance, and can be a very convenient way to build frameworks or extensible object models. In Go, you sometimes need to be more deliberate about assembling components and representing shared state. You also need to learn which values can safely be copied. The benefit is that you can often represent a small domain concept without bringing along a larger object hierarchy.

What would this mean in a real API? Take the file processor from the opening. A count of completed work is naturally mutable state if several sequential operations are updating the same progress tracker. A pointer receiver makes that intention clear in the method declaration. But it doesn't make the tracker safe for concurrent updates. That requires separate coordination, which we'll cover later.

For a small value type that represents a measurement or a point in a coordinate system, independent values may be the more natural choice. A method that returns a transformed point can leave the old point available for other calculations. Large values or types containing state that must not be copied call for more care. Don't assume that pointers always make a program faster. Copying, allocation and optimization are separate performance questions.

Here's one last optional mental exercise. You're designing a report builder. Callers need to add text repeatedly, and then retrieve the accumulated report. Would you make each add operation produce a new builder value, or would you generally update an existing builder through a pointer receiver?

For an ordinary mutable builder, I'd choose the pointer receiver. There is one accumulating piece of state. Each addition should update it, and callers shouldn't have to remember to save a replacement builder after every operation. In fact, the standard library's byte buffer offers a similar style. You can declare an empty buffer and start writing into it. No special construction step is required. An immutable builder could also be designed, but it would have a different contract and would need to account for shared mutable storage.

Notice that the empty buffer is also a nice example of the zero value principle from the previous episode. Go has no special constructor mechanism that automatically runs whenever a struct value comes into existence. If initialization requires validation or a dependency, you can provide an ordinary function to construct the value. When a useful zero value is possible, though, it can make the API simpler.

And encapsulation? Go supports it through package boundaries. A field that isn't exported can be accessed by code in its own package, not just by methods of the type. That allows a package to expose meaningful operations without exposing every detail of its representation. You don't need to turn every field into a getter and setter.

Keep three things from this episode. First, structs describe data, and methods associate behavior with types, including some types that aren't structs. Second, a value receiver receives a copy, while a pointer receiver receives access through a pointer. Always consider what that copy may still share. Third, choose your receiver based on the semantics of your type and the contract you want to offer, not just on the appearance of a method call.

Next time, we'll see why the difference between pointer and value receivers matters even when no method is being called directly. Go's interfaces depend on the methods belonging to a type. That gives us a way to express shared behavior without requiring classes to announce a common ancestor.
