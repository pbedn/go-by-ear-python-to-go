You are writing a function that receives a collection of numbers. Its job is to add one more number. In Python, you might call the list's append method and carry on. In Go, you call append, but you need to pay attention to the value it returns.

Here's where things get interesting. Your Go function can add a number without changing the length of the caller's slice. Yet it may still write into memory that belongs to the caller's collection. In another situation, the same operation can give your function entirely separate storage.

That sounds like three different rules. But they're really consequences of one design. Today we're going to build a mental model that explains all three, and that will help you reason about everything from reading files to building your own Go libraries.

Start with the familiar Python list. Suppose you have a list containing ten and twenty. You assign that list to another variable. You now have two names referring to the same list object. If you append thirty through either name, both names give you access to a list containing three elements. There is one list, and its length has changed.

But if you take a normal slice of a built-in Python list, you create a new list. It contains references to the selected objects from the original list. Replacing an item in the new list doesn't replace the corresponding item in the old one. If the items themselves are mutable objects, however, both lists can still refer to those same objects. That's the distinction between a shallow copy and a deep copy.

Python gives us a convenient abstraction. A list has an identity, and it manages its own growing storage. You normally don't need to think about its capacity. It's a good design for a general-purpose dynamic language.

Go makes a different distinction. It separates the storage containing the elements from the value that describes which part of that storage you're using. That describing value is called a slice.

Let's start with the storage. In Go, an array is a fixed-length sequence of elements of one type. Its length is part of its type. An array of four integers and an array of eight integers are different types. As we learned when discussing assignment, assigning an array to another variable copies the array value, including its elements.

A slice, on the other hand, describes a segment of an underlying array. You can think of it as a window into that array, with three pieces of information. Where does the window start? How many elements are visible? And how far could the window extend toward the end of its available storage?

The number of visible elements is called the length. The maximum length available to that particular slice before it needs more storage is called the capacity.

Suppose we create a slice with length two and capacity four. Its first two elements contain ten and twenty. There is room for four integers in total, but only two belong to the slice's current visible sequence. Asking for its length gives you two. Asking for its capacity gives you four.

You cannot directly access the third element using ordinary indexing. Indexing is checked against the length, not the capacity. You can, however, deliberately extend the slice to a length of three or four by reslicing it. That creates another slice value describing a larger portion of the same array.

Why expose these two different numbers? Because sometimes a programmer knows something useful about the work ahead. Suppose you're collecting records from a file, and you expect roughly a thousand records. You can start with an empty slice but reserve space for a thousand. The length starts at zero because you haven't collected anything. The capacity gives you space to add records without replacing the underlying array every time.

There's a useful distinction here. Starting with a length of a thousand means you already have a thousand elements, initially set to their zero values. Starting with zero length and a thousand capacity means you have no elements yet. If your plan is to append records as you discover them, the second choice usually matches your intention better.

Now consider assignment. We have our slice containing ten and twenty, with room for four integers. We assign it to another variable. Unlike an array assignment, this does not copy all the integers. It copies the slice's describing information. We now have two separate slice values that refer to the same underlying array.

If I change the first element through the second slice, the first slice sees the change too. Both windows include the same location in the array.

This is similar to sharing a Python list, up to a point. The important difference is that the two Go slices have independent descriptions. Their lengths can change independently, even while their elements share storage.

That brings us to append. Go's append is a built-in function that returns a slice describing the resulting sequence. If the original capacity is sufficient, it puts the additional elements into the existing underlying array. The resulting slice has a greater length. But the slice value you supplied to append doesn't acquire that greater length automatically.

If there isn't sufficient capacity, append obtains a new underlying array, copies the existing elements into it, and adds the new elements there. The result describes that new array. The original slice still refers to its old array.

In either situation, the normal way to grow a slice is to assign the result of append back to the variable you're using. You don't need to decide in advance which storage strategy append will use. You use the result.

Here's our first little prediction. You can think about it silently, or simply listen to the answer.

Take a slice containing ten and twenty, with capacity four. Make a second slice by assigning the first one to another variable. Now append thirty to the second slice, and keep the result in that second variable. What is the length of the first slice? And could the first slice be extended to reveal the number thirty?

The answer is that the first slice still has length two. The second slice now has length three. Because the original capacity was four, append reused the underlying array. So if you reslice the first slice to length three, the third element is thirty.

The descriptions are independent. The storage is shared. That's the central distinction of this episode.

Now there's a particularly nasty bug that follows from this. Suppose we return to the original two-element slice. We append thirty to it and save the result as one branch of our data. Then we append forty to that same original two-element slice and save the result as a different branch.

You might expect one branch to end with thirty and the other to end with forty. But remember that our original slice has spare capacity. Both append operations write to the same third position in the array. The second operation overwrites thirty with forty. Both branches now end with forty.

This can appear in quite ordinary programs. Perhaps you're constructing two alternative sets of options for a request. Perhaps you're taking a common sequence of records and producing two variations. The code can look perfectly reasonable until you realize that the two results share storage.

If the original slice had no spare capacity, those append operations would need new arrays instead. A test might pass with one input and fail with another simply because the input slices have different capacities. That's why relying on accidental separation after append is a poor way to design an API.

How do we get genuinely independent storage? For a slice of integers, create a destination slice of the appropriate length and use Go's built-in copy function to copy the elements. Now changing an integer in the destination doesn't change the original. The same idea works with a byte slice, where you may want an independent copy of a message or file fragment.

Notice the distinction between copying the slice and copying the elements. Assignment copies the description. Copying elements into separately allocated storage gives you a new array of elements. But even that is not necessarily a deep copy. If the elements are pointers, maps, or other slices, the copied elements may still refer to shared objects or storage. Just like Python's shallow list copy, you have to understand what the elements themselves contain.

This also explains an everyday function design in Go. Suppose a function receives a slice, changes its first integer, and then appends another integer. The caller can observe the change to the first integer, because the function received a copy of the slice description pointing to shared storage. But the caller's slice length does not automatically increase. The function should return the resulting slice if the caller needs to use the longer sequence.

You don't normally need a pointer to a slice just to modify its elements. Remember our discussion of pointers in the previous episode. A slice already contains a reference to underlying storage. A pointer to the slice variable itself can be useful when you specifically need to replace that variable's slice value through the pointer, but returning the new slice is often simpler.

Let's connect this to something practical. You're processing a large input buffer, and you've located a short message inside it. Rather than copying the message into a new allocation, you can describe that portion of the existing byte array with a slice. This is useful when the message will be processed immediately and the underlying buffer won't be changed unexpectedly.

Go lets you work with parts of a sequence without copying every element. That's a powerful property, particularly in file processing and network programs. But it brings a responsibility. If you keep that short slice around, you can keep the large underlying allocation alive too. And if another part of the program reuses the buffer for its next message, your slice may see the new data instead of the original message.

Here's our second question. A function reads a message into a reusable byte buffer. You want to save a short portion of the message in a cache, and the buffer will be overwritten the next time the function reads a message. Should you save a slice of the buffer directly, or copy the selected bytes into independent storage?

Copy the bytes. A slice of the buffer is fine for immediate processing under the right conditions, but the cached message needs to remain stable after the buffer is reused. Copying costs memory and work, yet here it buys a clear ownership boundary and predictable behavior. It can also allow the large old buffer to be reclaimed when nothing else needs it.

There is no general rule that copying is bad or that sharing is good. Copying a small sequence may be exactly the right engineering choice. Sharing a large sequence may avoid substantial unnecessary work. What matters is whether the lifetime and mutation behavior of the data matches the assumptions made by the rest of the program.

Go's approach isn't the only way to achieve this. Python also has tools for shared views, such as memoryview for suitable buffers. But Go makes this storage-and-view model part of its everyday sequence abstraction. The cost is that you need to reason about aliasing: different values accessing the same storage. In exchange, you can express operations on sections of data directly and control when to make independent copies.

Before we finish, remember three things. First, a slice describes part of an array. Its length tells you what you can access now, and its capacity tells you how far it can extend within its available storage. Second, assigning a slice copies its description, not its elements. Third, always use the result of append when growing a slice, and explicitly copy elements when you need independent storage.

In the next episode, we'll carry this distinction between a value and its underlying data into maps, strings, bytes, and runes. You'll discover why even apparently familiar containers and text operations deserve a fresh mental model in Go.
