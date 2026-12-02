A Python program reads a file containing customer names. It counts how often each name occurs, then generates a report. You rewrite it in Go. The program compiles, the counts look reasonable, and everything seems fine. Until you discover that a name containing an accented letter has a different length in Go, and that your report doesn't always list names in the same order.

Neither of these differences is necessarily a bug in the language. But both can become bugs in your application. Today, we'll understand why. We'll start with maps, move into strings and Unicode, and then bring them together in a small text-processing application.

Python dictionaries are versatile: they accept many kinds of values and hashable keys, preserve insertion order, and raise a KeyError when ordinary indexing misses a key.

A Go map serves much the same basic purpose. It associates keys with values. But rather than starting with a general-purpose container, you normally start with a particular relationship between two types. A map from strings to integers might represent the number of requests made to each endpoint. A map from integers to customer records might represent customers indexed by their IDs.

The compiler can reject a string accidentally stored as an integer count. Heterogeneous maps are possible using interface types, but concrete types are usually a better starting point.

Now consider a request counter. Your service receives its first request for the search endpoint. You look up the endpoint in the map, add one to its count, and store the result. In Python, you might use a Counter, a default dictionary, or an ordinary dictionary with a default supplied through its get method.

Go makes that particular pattern convenient directly through ordinary map indexing. When a key is absent, a lookup produces the zero value of the map's value type. For integers, that means zero. So incrementing a count works even when the key has never appeared before, provided the map has been initialized.

Notice the distinction between looking up a value and creating an entry. Reading a missing key doesn't insert anything. Incrementing its count does, because you're writing a new value back into the map.

This behavior is excellent for counting. But what if you're storing something other than counts?

Suppose you're building a configuration loader. You have a map that associates service names with their configured retry limits. A retry limit of zero is meaningful. It means the service should not retry failed requests. But a service that is absent from the configuration should inherit the default retry limit, perhaps three.

An ordinary lookup produces zero in both situations. The stored zero and the missing entry look identical if you only ask for the value.

Go provides another form of map lookup. You can request two results instead of one. The first is the value, and the second is a Boolean telling you whether the key actually exists. Go programmers commonly call this the comma-ok pattern. The second result is often named ok.

Unlike the error result we discussed earlier, this flag simply reports presence, not failure.

Python can distinguish absence using membership or a sentinel default, too.

Another detail connects maps to our earlier discussion of values and assignment. If you assign one map variable to another, you don't create an independent collection of entries. Both variables refer to the same underlying map. A change through one can be observed through the other. If you need independent entries, create a new map and copy them. Even then, if the values themselves contain slices or pointers, copying those values doesn't automatically duplicate everything they refer to.

There is also a difference between an initialized empty map and a nil map. Nil is Go's term for the absence of an underlying value for certain types. You can read from a nil map. You'll get the same missing-key behavior we've just described. But attempting to insert an entry into a nil map causes a panic. So before you start accumulating counts, create the map using make or a map literal. We'll explore nil more carefully in the next episode.

Now let's return to the report that changes order. In Python, insertion order is part of the dictionary contract. In Go, map iteration has no promised order. It may even differ between two traversals of an unchanged map. That doesn't mean Go promises to shuffle the entries each time. It means your program must not rely on any particular sequence.

For an alphabetical report, collect keys into a slice, sort them, and visit the map in that order. To preserve arrival order, maintain a separate slice.

That costs extra work when insertion order is what you want. Go leaves ordering to the application; neither choice guarantees better performance.

Here's a short prediction exercise. Thinking about it silently is optional. Your retry configuration contains a service called search with an explicit retry limit of zero. It contains no entry for billing. You perform a two-result lookup for each service. What do you receive?

Both lookups give you the integer zero. But the presence flag is true for search, and false for billing. That flag is what allows your program to respect the explicit setting while applying the default only to the missing one. Whenever a zero value carries real meaning, remember to ask whether the entry exists.

Let's move to text. In Python, the distinction between a string and bytes is one you've probably encountered while reading a file, making a network request, or decoding an HTTP response. A Python string represents Unicode code points. A bytes object represents individual byte values. You encode text into bytes and decode bytes into text.

Go draws the boundary differently. Its string type is an immutable sequence of bytes. That doesn't mean Go only supports English text, or that its strings are limited to ASCII. It means that the underlying unit of a string, as far as indexing and length are concerned, is a byte.

Separate three units: bytes, Unicode code points, and characters a reader perceives.

Unicode assigns numerical identities, called code points, to elements of text. UTF-8 is a way of encoding Unicode text into bytes. Ordinary ASCII letters need one byte each. Other code points can require two, three, or four bytes.

Take the name José, ending with an accented e. Suppose that final letter is represented by a single precomposed Unicode code point. The first three letters each occupy one byte in UTF-8. The accented e occupies two. So the name occupies five bytes and contains four code points.

In Python, the length of that string is four. In Go, the built-in length function returns five. Both are correct. They're measuring different units.

Indexing follows the same distinction. If you retrieve the element at the fourth position, counting from one, Python gives you the accented e as a one-element string. Go gives you the first byte of its two-byte encoding. That byte alone is not the complete letter.

Slice off the first four bytes of that name and you cut the accented letter in half. The result remains a legal Go string, but is malformed UTF-8.

Go does not require every string to contain well-formed Unicode text. A string can hold arbitrary bytes, including data that was never intended to be displayed. Normal Unicode text written directly in Go source uses UTF-8, and many Go libraries work with UTF-8 text. But the string type itself does not validate that encoding for you.

So how do you work with code points? Go introduces a type called rune. A rune is another name for a signed, thirty-two-bit integer type. It is conventionally used to represent a Unicode code point, though the type itself doesn't prevent you from storing an invalid code point.

Go also has a type called byte, another name for an unsigned, eight-bit integer. The names communicate the intended interpretation. Bytes are units of encoded data. Runes are the numerical values we use to work with Unicode code points.

There's a useful feature built into Go's range loop. When you range over a string, Go decodes it as UTF-8. You receive one rune at a time, along with the byte offset where that rune begins. You don't need to manually assemble the two bytes of an accented letter. But be careful: the index is a byte position, not a count of the runes you've visited.

For code point counting, the standard library's UTF-8 package provides a function that counts runes in a string. For valid UTF-8, it gives you the number of code points without needing to create a slice containing all of them. If you need to edit individual code points or access them repeatedly by position, converting to a rune slice may make sense.

And here we reach another trap. A rune isn't necessarily what a person would call a character. The accented e in José can also be represented as an ordinary e followed by a combining accent mark. Those are two code points, even though together they may look like the single accented letter we started with.

So two names can look identical while containing different sequences of bytes. They can have different rune counts, too. Go string equality compares the byte sequences. It doesn't automatically normalize Unicode text. If you use those names as map keys, they can become two separate entries. Python also doesn't automatically treat those two different code point sequences as equal.

When your application needs to treat canonically equivalent spellings alike, Unicode normalization is a separate operation. And when you need to count user-perceived characters, you generally need grapheme cluster segmentation, which groups code points according to Unicode text rules. Counting runes alone doesn't solve that problem.

A protocol might limit bytes while a user interface limits visible characters. Choose the correct unit.

Let's put these ideas into practice with a second listening exercise. You're building a tool that reads a UTF-8 file and counts the occurrences of each Unicode code point. Would you iterate over the bytes or over the runes? And what would you use as the map key?

Think about the unit you want to count. The natural answer is to range over the string and use a map from runes to integers. Increment the count for each rune. You don't have to turn the entire input into a rune slice just to traverse it. If the file might contain malformed UTF-8, decide what to do about that first. The range loop substitutes the Unicode replacement character for each invalid byte it encounters. If silently replacing invalid input is unacceptable, validate the input before counting. Otherwise you could count malformed data together with genuine replacement characters.

Finally, suppose you need to transform the contents of a file. A string is a useful representation for data you want to treat as immutable, whereas a byte slice gives you a mutable sequence suitable for file operations and buffers. Go's file-reading functions commonly return byte slices. You can convert a byte slice to a string when a text-oriented API needs one. You can also convert a string to a byte slice, modify the slice, and turn the result into a new string. The original string remains unchanged.

Conversions can cost copying and allocation. Measure before optimizing, and consider streaming large files.

Python's separation of Unicode strings and bytes is particularly convenient when an application mainly manipulates human-readable text. Go's byte-oriented strings fit naturally with many systems and protocol operations, while its UTF-8-aware tools make code point processing straightforward. The cost is that you have to be more deliberate about encoding, indexing, and the units of length.

Three things to remember. First, a Go map returns a zero value for a missing key, so use the presence flag when absence matters. And never assume an iteration order. Second, a Go string stores immutable bytes. Its length and indexes measure bytes, not Unicode code points. Third, a rune represents a code point by convention, not necessarily a complete visible character. Choose the unit of data that matches the operation you're performing.

In the next episode, we'll return to a feature that made our map counter so simple: zero values. We'll see why Go makes so many types useful before explicit initialization, and why nil still requires careful reasoning.
