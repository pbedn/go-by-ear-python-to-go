A customer enters their name into an application you are building. The application allows twenty characters, so you check the length of the name before saving it. Everything works beautifully in your tests. Then someone enters a Polish name with a few accented letters, and your application rejects it, even though the name appears to be short enough. You investigate and discover that the length function in Go is working perfectly. Your assumption about what it measures is the problem.

This is one of those moments when moving from Python to Go exposes a distinction that was always important, but rarely needed your attention. What exactly is text? And what exactly is its length? Today, we will build a mental model that helps you answer those questions, whether you are processing files, implementing a network protocol, or building a service that accepts human language.

In Python three, you are accustomed to two different worlds. There is the string type, which represents Unicode text, and there is the bytes type, which represents binary data. When you open a text file, Python can decode the bytes for you. When you send text over a socket, you generally encode it into bytes first. That boundary is useful. Inside the application, you can often think about text without thinking about its encoding.

If you take the length of a Python string, you get a count of Unicode code points. If you index the string, you get another string containing one code point. That does not necessarily mean one visible character, as we will discover shortly, but it does mean that your choice of encoding does not determine the result of those operations.

Go makes a different choice. A Go string contains bytes. Those bytes are immutable, meaning you cannot modify them through the string. But there is no requirement that they represent valid text. A string might contain a sentence, a binary identifier, or a sequence of bytes that makes no sense in any text encoding. The type itself does not distinguish between those cases.

Alongside strings, Go has byte slices. A byte is an unsigned eight-bit integer. A slice of bytes is a convenient way to hold data that you may want to inspect or modify. If you listened to our earlier lesson about slices, remember that slices can share an underlying array. That sharing is important when working with reusable input buffers.

So the distinction between a string and a byte slice in Go is not quite the same as the distinction between text and bytes in Python. It is primarily a distinction between immutable byte sequences and mutable byte-oriented storage. The meaning of the bytes comes from the operation you perform and the contract of your application.

Why is that an attractive design? Consider a network server. Much of its work involves receiving bytes, recognizing delimiters, and passing data to other components. It may not need to decode every incoming byte as a Unicode code point. A Go string can represent a meaningful piece of that data without requiring an alternative internal character representation. Yet when the server does need to interpret text, the language and standard library offer support for doing so.

The cost is that you must know which interpretation you are using. The compiler cannot tell you that a string contains a valid customer name, or even that it contains valid Unicode text encoded in the usual way.

To understand how Go bridges the two worlds, we need two concepts: Unicode and U T F eight. Unicode assigns numbers to elements of text. Those numbers are called code points. For example, the ordinary capital letter A has an assigned number, and the accented letter E used in many European languages has another assigned number. Unicode establishes the identities of those elements. It does not mean that each one must occupy the same amount of storage.

U T F eight is an encoding. It tells us how to represent Unicode scalar values as sequences of bytes. A scalar value is a Unicode code point other than the reserved surrogate code points. For everyday text, you can think of the encoding as a recipe for converting each element into between one and four bytes.

The common English letters and digits use one byte each. An accented Latin letter such as a precomposed E with an acute accent uses two bytes. Many Chinese characters use three. Many emoji use four. This arrangement preserves the familiar ASCII representation for basic English text while allowing the same encoding to represent a much larger range of writing systems.

Go calls its code-point type a rune. A rune is an alias for a signed thirty-two-bit integer. That means it has room for every Unicode code point, although the type can also hold numbers that are not valid Unicode scalar values. A rune is not a miniature string. It is a number that we conventionally use to represent a code point.

Go source files use U T F eight, so ordinary text written directly in a string literal normally becomes U T F eight bytes. You can also use byte escapes or construct strings from arbitrary binary data, so you should never mistake that convenient default for a guarantee about all strings.

Here is where the mental model starts paying off. Suppose a Go string contains three elements: the letter A, a precomposed accented E, and a Chinese character that takes three bytes. The first uses one byte, the second uses two, and the third uses three.

If you call the built-in length function, you get six. If you index the string, you get one byte, not one rune. If you want to count the decoded code points, the standard library provides a function called Rune Count In String.

There is also a particularly convenient feature of Go's range loop. When you range over a string, Go decodes it as U T F eight and gives you a rune on each iteration. It also gives you a position, but that position is a byte offset into the original string. This is a deliberate combination: decoded text for interpretation, byte positions for working with the original storage.

Here is an optional prediction. Think about that three-element string again. A, accented E, and the Chinese character. A range loop visits all three. Will the positions it reports be zero, one, and two? Or something else?

The answer is zero, one, and three. The first rune starts at byte zero. The second starts at byte one and takes up two bytes. The third therefore begins at byte three. The loop gives you three runes, but its positions still belong to the byte-oriented string. This lets you find where a particular rune begins and use that offset to slice the original string without constructing a separate array of code points.

Now consider a realistic mistake. You want to produce a short preview of a title, so you take the first few bytes of the string. Perhaps it works for years on English data. Then the final byte of your preview lands in the middle of an accented letter. Go allows the slice. It has no reason to reject a byte boundary inside a string. But your resulting string now contains an incomplete U T F eight sequence.

When Go decodes malformed U T F eight during a range loop, it produces the Unicode replacement rune and advances one byte for that invalid decoding step. You may have seen the replacement character displayed as a diamond containing a question mark. This behavior lets you continue processing damaged data rather than stopping the loop with an exception.

However, it is not the same as validating the original input. A string might legitimately contain the replacement character. That valid character occupies three bytes in U T F eight. The low-level decoding functions can distinguish it from an invalid byte by reporting the number of bytes consumed. If correctness requires valid input, the standard library also provides explicit validation functions. Reject malformed text at the appropriate boundary instead of quietly assuming that a successful range loop proves everything is valid.

There is one more subtlety. Counting runes is not necessarily counting the characters that a person perceives. Take an accented E. Unicode can represent it as a single precomposed code point, or as an ordinary E followed by a combining accent. The two forms can appear identical on a screen. One has one code point and the other has two. More complicated examples include emoji assembled from multiple code points into a single displayed symbol.

A unit of text that corresponds approximately to what a user perceives as one character is called a grapheme cluster. Neither Python's ordinary string length nor Go's rune count automatically measures grapheme clusters. And neither language automatically normalizes ordinary strings before comparing them. Visually identical names can compare unequal if their underlying code-point sequences differ. Depending on your application, you may need Unicode normalization or a grapheme segmentation library. Those are separate operations, not something you get simply by switching from bytes to runes.

Let's return to everyday Go programming. You will frequently convert between strings and byte slices. For instance, an input operation may return a slice containing the contents of a file. You convert it into a string because another function expects a string. The conversion does not decode or validate U T F eight. It preserves the bytes. Converting in the opposite direction also preserves the bytes, and now gives you a mutable slice.

There is an important ownership rule here. With ordinary conversions, changing the resulting byte slice must not change the original string. Similarly, changing a source byte slice after converting it to a string must not alter that string. Think of these conversions as producing independent values. The compiler may avoid an actual copy when it can prove that the observable behavior stays the same, but you should not assume that a conversion is free. Repeated conversions of large buffers can create unnecessary copying and allocation pressure.

A conversion to a slice of runes is different. That operation decodes the text into individual code points. It can be convenient when an algorithm really needs random access by code-point position. But it requires processing the input and generally needs additional storage. If you just need to scan a string once, a range loop is usually a simpler starting point. For assembling a string from many pieces, the standard library's string builder is another useful option. For accumulating mutable bytes or combining reading and writing operations, a byte buffer may be more appropriate.

The lesson about efficient conversion is not to avoid strings or never allocate memory. It is to choose a representation that fits the work, keep it consistent where practical, and measure costs if they matter. Python's Unicode string abstraction is attractive when most of your work concerns text rather than its encoded representation. Go makes it especially natural to operate near the byte boundary, but that advantage comes with responsibility for interpreting the data correctly.

Here is our final optional exercise. You are building a service with two requirements. An incoming message must occupy no more than a thousand bytes, because that is the protocol limit. A customer's display name must contain no more than twenty user-perceived characters. Would you implement both limits with the same length function?

No. For the message, measure the encoded bytes that are actually subject to the protocol limit. For the display name, first decide how to handle invalid encoding, then use an appropriate grapheme segmentation algorithm. If the requirement instead explicitly says twenty Unicode code points, rune counting is enough after validation. The important part is to express the real requirement before choosing an operation. Otherwise even perfectly idiomatic Go code can enforce the wrong rule.

That brings us to three things worth remembering. First, a Go string is immutable bytes, and a byte slice gives you mutable byte storage. Neither type guarantees valid text. Second, U T F eight connects bytes to Unicode code points; a rune represents a code point, while string length and string offsets are measured in bytes. Third, decide what kind of text operation you need before converting or counting. Human-perceived characters, code points, and bytes are different units.

In the next episode, we will meet JSON, where those distinctions become part of a larger question: how should an application interpret incoming data, and what should it guarantee when turning that data into typed Go values?
