You copy a customer record into a second variable. Then you change the customer's name in the second variable. Does the original change too?

For an experienced Python programmer, the instinctive answer is: it depends on the object. If we're dealing with a mutable dictionary, both names might lead to the same dictionary. If we're dealing with an integer, assigning a new number to one name doesn't change the other. That's a useful instinct. But Go asks you to begin from a different assumption.

In Go, assignment copies a value. That's the starting point. Not necessarily all the data that value can reach. Not necessarily a whole independent object graph. The value itself. Once that distinction clicks, structs, arrays, slices, maps, and function arguments become much easier to predict.

Let's begin with Python. Suppose you create a dictionary describing a person, with a name and a score. You assign that dictionary to another variable. Now you have two names for one dictionary. Change the score through either name, and the other name observes the change. Reassign one name to a completely different dictionary, however, and the other name continues to refer to the original. Python names are bindings to objects; assignment itself doesn't copy the objects.

Python has several ways to make copies when you want them. A shallow copy creates a new container but may share its contents. A deep copy tries to recursively copy contained objects. And immutable Python objects already make many assignments feel independent. The important point isn't that Python always shares mutable data. It's that binding a name and copying an object are different operations.

Now move to Go. Suppose a variable contains the number ten. Assign that variable to another variable, then change the second to twenty. The first stays ten. The new variable received the value ten; it didn't become a second name for the first variable's storage.

This is unsurprising for numbers. The change gets interesting with a struct. A struct is Go's straightforward way to group fields into one value. Think of a profile with a name and a score. Make a profile for Ada with a score of ten. Assign that profile to a second variable. Change the second profile's score to twenty. The first profile still has ten.

The whole struct value was copied. Changing a field in the copy doesn't change the corresponding field in the original. It doesn't matter that the struct contains several fields. It's still a value.

Why might a language choose this default? It makes local reasoning useful. You can pass a small struct to a function, knowing the function can't modify your original struct merely by assigning to fields of its own parameter. It also lets an API communicate a useful distinction between operating on a value and operating through some form of shared access.

But there's a catch hiding in the phrase “the whole struct value.” What if one of those fields is itself a slice or map? We'll get to that in a moment. First, we need to understand function calls.

When you call an ordinary Go function, its arguments are evaluated and their values are assigned to the function's parameters. In other words, the parameter gets a copy of the argument's value. Suppose a function receives a profile and increments its score. If it receives the profile by value and simply changes its local parameter, the caller's profile is unchanged.

That can surprise someone used to passing a mutable Python object into a function and changing one of its attributes. The Python function generally receives a reference to that same object. In Go, the function gets a copy of the struct, unless the caller passes a pointer or another reference-containing value. A pointer gives the function a way to reach the caller's struct; we'll explore pointers properly next episode.

Here's the first little prediction exercise. No need to answer aloud. Picture a Go profile with a score of five. You copy it into a new variable. You increase the new variable's score to six. Then you pass the original profile into a function that doubles the score of its parameter. When the function returns, what is the original score?

It's still five. The assignment created one struct copy. The function call created another. The changes happened to those copies, not to the original. The mechanism is deliberately plain: values are copied at assignment and at parameter passing.

Now let's complicate the story without abandoning that rule.

A Go array is a fixed-length sequence, with the length part of its type. Assign one array to another, and you copy its elements. Change an element in the second array, and the first is unchanged. This is one reason arrays are described as values in Go. For long or dynamically sized sequences, though, Go programs more often use slices.

A slice feels a little like a Python list because it represents an ordered sequence you can index and modify. But a slice value doesn't contain the elements in the way an array value does. Conceptually, it contains a description of a portion of an underlying array: where the elements begin, how many are in the slice, and how much space is available from that starting point.

When you assign a slice to a second variable, you copy that description. The two slice variables now have independent descriptions, but they initially refer to the same underlying elements. Change the first element through the second slice, and you can observe that change through the first slice.

Notice what did not happen. Go did not make an exception to its assignment rule. It copied the slice value exactly as promised. It's just that a slice value includes access to other storage. Copying a map works with the same broad lesson: the map value is copied, but both copies refer to the same underlying map data.

This is the central distinction of today's episode. Copying a value and copying everything reachable through that value are not the same operation.

There's an important consequence when you call functions. Suppose you give a function a slice of temperatures. That function changes the first temperature. The caller can see the change, because the function's copied slice still accesses the same elements. But suppose the function appends a new temperature to its local slice variable. Does the caller now see a longer slice? Not automatically. The function has updated its own slice value. The caller's slice length has not changed.

Appending brings another wrinkle. Sometimes there is room in the existing underlying array, so appending can reuse that array. Sometimes there isn't, so append allocates a new one. You should not assume that every append preserves sharing, or that every append breaks it. And you should not infer the caller's slice length from what happened to the function's local slice.

We'll devote a full episode to slices and append. For today, remember the split between the slice's description and the elements it describes. Copying the description does not duplicate the elements.

Maps are similar in one important way, but not identical in their design. When you assign one Go map variable to another, updates to entries are visible through both variables because they refer to the same map. If you want a separate map, you need to create one and copy the entries. A simple assignment isn't enough. And unlike a slice, a map doesn't promise a contiguous sequence you can index by position.

Now for the most easily overlooked case: a struct containing a slice.

Picture a team record with two fields. One is the team name, a string. The other is a slice holding members' names. Copy the team record to make a second team. Then change the copied team's name from Core to Support. The original team is still named Core. So far, exactly what we expected from copying a struct.

But now change the first member's name through the copied team's slice. The original team sees that new member name as well. Both team records hold their own slice values, but those slice values access the same underlying elements.

It's tempting to say the struct was only partly copied. More precisely, every field was copied. The string field was copied as a string value. The slice field was copied as a slice value. Neither operation promised a recursive duplication of data. The result can be independent fields alongside shared mutable storage.

That combination is why the simple phrase “Go is pass by value” is true, but not sufficient as practical advice. It's an accurate language rule. To predict side effects, you also need to ask what the passed value can reach.

It's worth comparing that with Python's shallow copy. A shallow copy of a Python container also creates a new outer container while retaining references to some nested objects. The exact mechanisms are different, but the question is familiar: which parts are independent, and which parts still share state? Go doesn't eliminate this question. It makes the top-level copy rule explicit, then asks you to understand the types inside the value.

And there is a trade-off. Passing small values can be simple and reassuring. Copying a very large struct or array may do more work than you need. Meanwhile, passing a pointer avoids copying the pointed-to object, but gives the receiver the ability to observe or modify shared state. That is not automatically good or bad; it depends on what the API should allow. We should not assume, without measurement, that pointers always improve performance.

Here is a second thought exercise, this one about designing a function. You're building a command-line tool that normalizes a list of file names. The caller should keep its original list unchanged, and the function should return a normalized list. Would assigning the incoming slice to a new variable give you that independence?

No. That copies the slice value, not the names it refers to. If your function replaces elements in the copied slice, the caller can observe those replacements. A safer approach is to allocate a new slice, copy the elements, and normalize that new slice. Because Go strings are immutable values, copying the string elements is enough for this example. If the elements were structs containing further mutable shared data, you'd need to inspect those fields too.

This is where being precise pays off. Sometimes you do want shared data. A function that sorts a caller's slice in place is deliberately modifying the caller's elements. Sometimes you want isolation, such as when preserving an original configuration or returning a snapshot. Make that choice explicitly, rather than assuming the assignment operator made it for you.

There's one more practical habit worth developing. When you see an assignment or function parameter in Go, ask two questions in sequence. First: what exactly is the value being copied? A number? An entire struct? An array? A slice description? A map value? A pointer? Second: does that copied value grant access to data that can still change elsewhere?

These questions are better than memorizing a list of types that are supposedly “by reference.” Go's model is consistent. The apparent inconsistencies come from values that contain access to shared data.

Let's finish with three things to carry forward.

First, assignment in Go copies a value, and function parameters receive values too. For an ordinary struct, that means changing the copy's fields doesn't change the original struct.

Second, a copied value can still refer to shared mutable data. Slices, maps, pointers, and structs containing them need a second level of reasoning.

Third, independence is a design decision. If you need a separate collection, make a deliberate copy of its contents. If you want shared mutation, make that intention clear.

In the next episode, we'll examine pointers. They're one of the clearest ways to make shared access explicit in Go. And with today's distinction between copying a value and sharing the data it reaches, we'll already have the right foundation.
