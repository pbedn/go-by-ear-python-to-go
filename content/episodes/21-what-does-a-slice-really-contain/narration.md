Suppose you're processing a file in Go. You've read a line of numbers, and you pass the first two numbers to a helper function. The helper adds a number to the end of its little sequence. When it returns, you discover that the third number in your original sequence has changed. You never gave the helper that third number. Or at least, you thought you didn't.

If you've spent years writing Python, this is a particularly interesting kind of bug. Nothing has gone outside allocated memory. Nothing has bypassed the type system. The program has followed the rules exactly. The trouble is that your idea of what the helper received wasn't quite right.

Today we're going to revisit slices, but at a deeper level than our first lesson on them. By the end, you should be able to reason about what a slice contains, what it shares, and when its connection to other slices changes. These are useful skills when you're designing a library, processing a large file, or debugging a program that seems to modify data from a surprising distance.

Start with a familiar Python list. You have four numbers in a list. You assign that list to another variable, and now both variables refer to the same list object. If you append through either variable, both can observe the extra element. The list object has changed.

But take a slice of that Python list, containing only the first two numbers, and you get another list. Replacing an element in the second list doesn't replace the corresponding element in the original. The copy is shallow, of course. If those elements were mutable objects, you could still have shared objects inside the two lists. Nevertheless, the lists themselves have separate element slots.

Go makes a different choice. It separates the description of a sequence from the storage that holds its elements. You may already have encountered a similar idea in Python through memory views, or through views of numerical arrays. That's a more useful starting intuition than the ordinary Python list, although Go slices have their own rules for growth.

Underneath a Go slice is an array. An array has a fixed number of elements of one type. A slice describes some consecutive portion of such an array. Think of the description as containing three pieces of information. Where does my portion start? How many elements are currently in it? And how far am I allowed to extend it without needing different storage?

We call those three things the data reference, the length, and the capacity. Together they form what is often called a slice descriptor, or slice header. This is a conceptual model, not an invitation to manipulate the actual memory representation. You can reason about slices without knowing how many bytes the header occupies.

Take an array containing ten, twenty, thirty, and forty. Make a slice that starts at twenty and includes thirty. Its length is two. Its capacity is three, because there are three available positions starting from twenty, including the position currently occupied by forty.

Capacity does not mean that those three positions are all accessible through ordinary indexing. With length two, only the first two positions are valid indices. But you can explicitly reslice to include the third position. You don't need to allocate storage or copy any numbers to do that. You're just changing the description of which part of the array you want to use.

And notice something important about capacity. It is measured from the beginning of the slice, not from the beginning of the original array. Our slice starts at twenty, so ten is outside the portion that it can reach by normal reslicing. There is no operation that simply extends that slice backwards to recover ten.

Now make another variable and assign the slice to it. This copies the description. Both variables refer to the same underlying array, but each has its own length and capacity information. If one variable is resliced to a shorter length, the other variable keeps its original length. If one variable is used to replace twenty with twenty-one, the other can observe the new value. The descriptions are independent. The elements aren't.

This explains why passing a slice into a function is interesting. Go passes the slice value by value, just as it passes other values. The function gets its own descriptor. It can change elements in the shared array, but changing its local descriptor doesn't change the caller's descriptor. You do not need a pointer to a slice simply to modify its elements. If you want to communicate a new length to the caller, a common approach is to return the resulting slice.

The same distinction is at the heart of append. Append receives a slice, adds elements at the end of its current length, and returns a slice describing the result. There are two cases, and the capacity tells you which one applies.

If the existing capacity is sufficient, append uses the existing underlying array. If the capacity is insufficient, append obtains a new array large enough for the result, carrying over the original elements. The returned descriptor then refers to the new storage. Other descriptors do not follow it automatically.

Go does not promise a particular growth factor for that new array. You might observe a doubling of capacity in a small experiment, but it isn't a rule you should build your algorithm around. The important thing is whether the capacity was sufficient before the operation.

Here's a short prediction you can make silently, if you're in a situation where it's comfortable to do so. Return to the four numbers: ten, twenty, thirty, forty. Take the slice containing twenty and thirty. Append ninety-nine to that slice and keep the result. What happens to the original four numbers?

Think about where the new number would go.

The original fourth number becomes ninety-nine. The slice had length two and capacity three. There was room for the append, but that room wasn't necessarily unused by other slices. In this example, it was occupied by forty. Append writes into that location. The original slice of four numbers still has length four; it simply contains a different last number.

This is the counterintuitive case from our opening. Spare capacity is spare only from the perspective of a particular descriptor. It is not a claim that nobody else is using those elements.

Now consider a variation. Suppose the same two-element slice has a capacity of exactly two. Go lets you create that kind of restricted view through a special form of slicing that explicitly sets the capacity limit. If you append ninety-nine now, the result must use another backing array. Changing the first integer in that new result won't change the original array.

Before appending, though, the restricted view still shares its two elements. It is not a read-only view, and it is not a copy. Restricting capacity protects the region beyond the end of the view against a subsequent append through that descriptor. It doesn't protect the elements within the view from modification.

That distinction can be particularly useful when passing chunks of data to helpers. Perhaps the first chunk of a buffer contains a message header, while the next chunk contains the message body. If a helper is allowed to modify the header, but must not accidentally overwrite the body by appending, a capacity-limited slice is one possible tool. If the helper must not modify the original header either, you need a different arrangement.

There is another trap worth understanding. Suppose you allocate a slice with one element and room for two. A function receives it, changes the first element, and appends a second. If the function doesn't return the new slice, the caller still sees a length of one. Yet the changed first element is visible. And if the caller explicitly extends its own view to length two, it can find the appended value sitting there.

That sounds strange only if you expect the array and the description to be one object. Keep them separate in your head, and the behavior is consistent. It also explains why Go functions that extend a slice usually return a slice, and why callers should use that returned value even if they believe there is enough capacity.

So why have a design with these subtleties? Consider a parser that examines different portions of a large byte buffer. If every portion required copying the bytes, a lot of work would be spent creating temporary sequences. With slices, functions can inspect different portions of the same buffer, and they can usually do that simply by passing descriptions around. A function that needs to build a new sequence can start from an empty slice and append as it goes. If it knows approximately how many elements it expects, it can reserve capacity in advance. These are useful options, not a promise that every Go program will be faster than a Python one.

There is a cost. Shared storage creates questions about who may change it and how long it remains valid. Those questions become part of the design of your program, especially when slices cross package boundaries.

For example, suppose a file-processing utility reads data into a reusable buffer. You want to save a short identifier from each record in a collection. If you save a slice referring to the buffer and then reuse that buffer for the next record, your saved identifier might change. A second issue is memory retention. Even a tiny slice can keep a large backing allocation alive when the rest of that allocation is no longer useful to you. Merely reducing the slice's capacity doesn't solve that problem.

Here, defensive copying is often appropriate. You create independent storage and copy the relevant elements into it. Go's standard slices package has a function called Clone for this. You can also create a destination slice of the right length and use the built-in copy function. Notice that length matters for copy, not just capacity. Reserving room for ten elements while leaving the length at zero gives copy no element slots to fill.

Copying the slice elements doesn't necessarily duplicate everything those elements refer to. If your slice contains pointers to records, copying it gives you new pointer slots but still points to the same records. If it contains other slices, the inner arrays can still be shared. This is the same general shallow-copy issue that you already know from Python. To isolate nested mutable data, you need to decide which parts to copy as well.

Let's finish with a practical choice. A function receives a batch of integer readings and returns the three most recent readings as a slice. The caller will reuse the input buffer for future batches. The result is intended to be a stable snapshot that survives those future calls. Would you return a regular subslice, a capacity-limited subslice, or an independent copy? You can think about it briefly, or just follow along.

An independent copy is the appropriate default. A regular subslice shares the original storage. A capacity-limited subslice also shares it, so neither protects the snapshot when the caller overwrites the buffer. With integers, copying the three elements is sufficient. If the elements held mutable references, we would have to revisit that guarantee.

In contrast, if the function only needs to calculate an average immediately, it can borrow the input without making a copy, provided the storage isn't being modified concurrently. Making every helper copy its input would waste work. The useful principle is to distinguish temporary access from retaining data for later use. Make that distinction clear in your APIs. Slices themselves don't provide synchronization, either; sharing across goroutines needs its own coordination when there are conflicting accesses.

Three things to remember. First, a slice is a description of storage. Copying that description doesn't copy the elements. Second, append can reuse storage or move the result to a new array; capacity determines which, and you must use the returned slice to get the resulting descriptor. Third, decide deliberately when to share and when to copy. Limiting capacity controls growth, not ownership of the elements.

Later, when we discuss escape analysis and heap allocation, we'll build on this separation between a value and the storage it refers to. For now, whenever a slice surprises you, ask two questions: which array holds these elements, and which descriptor am I actually changing?
