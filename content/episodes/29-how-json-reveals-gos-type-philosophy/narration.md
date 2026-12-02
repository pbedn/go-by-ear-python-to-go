A customer sends your service a JSON document asking to change their notification settings. They want to turn notifications off. Your program accepts the request, reports success, and leaves notifications enabled. Nothing crashes. The JSON is perfectly valid. The problem is that your program confused an explicit false with the absence of a value. How you represent that distinction in Go tells you quite a lot about the language.

Today we are going to follow a JSON document from the outside world into a Go program, and then back out again. The interesting part is not the syntax of serialization. It is the moment when loosely structured external data becomes something your application can reason about.

In Python, the natural starting point is often the standard JSON library. Load an object, and you normally get a dictionary. Nested objects become dictionaries too, arrays become lists, and the values retain appropriate Python types. You can inspect the keys, access the ones you care about, and ignore the rest.

This is genuinely useful. Suppose you are exploring a new web API and do not yet know what it returns. A dictionary lets you discover the shape of the data without designing a model in advance. You can also distinguish a missing key from a key explicitly associated with None. And if you know the expected shape, Python offers type annotations, data classes, and validation libraries. Python does not force you to leave everything unstructured.

But the standard decoding operation itself does not establish that a dictionary represents a valid customer or a valid order. That responsibility remains with your application. If you have ever chased a key error through several layers of a Python service, you know the cost of letting uncertainty about external data travel too far into your program.

Go gives you another convenient starting point. Rather than first constructing a general collection of values, you can describe the destination you want the decoder to populate.

Suppose we are building a small service that receives a request to create a delivery. We expect a destination city and a number of packages. We define a struct with a string field for the city and an integer field for the package count. The struct is a Go type, not a JSON object. It tells the rest of the program what kind of data it can work with.

The standard library package for JSON can decode directly into that struct. For data you already have in memory, the usual operation is called Unmarshal. You give it the JSON bytes and the address of the destination. That address matters because the decoder needs to modify your variable, rather than a copy of it. It returns an error, which you check before using the result.

Notice the shift in responsibility. Your business logic no longer needs to look up an arbitrary key and discover whether its value is an integer. It accesses an integer field. If you accidentally try to use that field as a string, the compiler can catch many such mistakes before your program runs. Whether a particular incoming document can actually populate the field is still determined at runtime.

There is a little tension between the names you want in Go and the names that appear on the wire. A public struct field in Go starts with an uppercase letter. But perhaps the API calls its package count field package underscore count. You do not need to make the external naming convention dictate the names in your application.

Go supports something called a struct tag. A tag is metadata attached to a field declaration. The JSON library reads the relevant tag and uses it to determine the external name and certain encoding options. The Go compiler does not interpret a JSON tag as a validation rule. The library gives that metadata its meaning.

This separation lets you change a Go field name during a refactoring while keeping the external JSON name stable. It also lets you deliberately exclude a field from JSON processing. Ordinary unexported fields, those whose names begin with a lowercase letter, are not directly serialized by the standard JSON machinery. That is useful to remember when something appears to be mysteriously missing from your output.

Now consider what happens when the incoming package count is the text version of the number three, instead of a JSON number. In an ordinary integer field, the decoder reports a type mismatch. It does not generally decide that a string containing a digit should be treated as an integer. You can explicitly arrange different conversion behavior if a particular protocol requires it, but that is a separate choice.

The error is valuable, but there is a subtle point here. Decoding is not necessarily an all-or-nothing transaction. Some fields may have been populated even if an error is returned. A good default is to decode into a fresh request variable and discard it if decoding fails. Do not send a partially decoded request into business logic.

So far, this sounds like a strong way to establish a boundary. And it is. But the boundary is not quite as strong as you might expect.

Suppose the city is missing entirely. You might expect decoding to fail because the struct has a city field. With the standard encoding JSON package, that is not what normally happens. A fresh string field starts as an empty string, and a missing JSON member leaves that field unchanged. The decoder does not know that the city is mandatory for your delivery service.

Similarly, a negative package count is a perfectly representable integer. Decoding it can succeed. The number makes no business sense, but the library is not in the business of delivering packages.

That gives us two separate questions. Can the incoming representation be decoded into this Go type? And does the resulting value satisfy the rules of the application? You need to answer both. Static typing helps with the first question and with subsequent use of the data. Validation is still necessary for the second.

Here is a short prediction exercise. Thinking about it is optional. Suppose you decode a notification settings update into a fresh struct with one ordinary boolean field, called Enabled. One client sends false. Another client leaves the field out altogether. Can your application distinguish the two by examining that boolean alone?

The answer is no. In both cases the boolean is false. False is Go's zero value for a boolean, just as zero is the zero value for an integer. The problem is not that either client sent bad JSON. The problem is that your chosen destination type has fewer distinguishable states than your protocol needs.

A common solution is a pointer to a boolean. Remember that a pointer can be nil, meaning it does not point to a value. In a freshly initialized request, leaving the field out keeps that pointer nil. Sending false gives you a non-nil pointer to false. Sending true gives you a non-nil pointer to true. Now your application can distinguish an absent setting from an explicit instruction to disable notifications.

But what if the client sends JSON null? With this ordinary pointer representation and a fresh destination, null also gives you nil. So the pointer does not distinguish every possible input state. If your protocol gives explicit null a separate meaning, perhaps reset the setting to its inherited default, you need a representation that also tracks whether the member was present. A small custom decoding type or an intermediate representation that preserves the raw JSON can do that.

This is a good example of designing a type around the meaning of your data rather than just picking a type that looks similar to the JSON. For a creation request, false might be a perfectly reasonable default. For an update request, absence might mean leave the existing value alone. Those are different contracts, even if both requests ultimately operate on the same customer record.

There is a related encoding trap. A commonly used JSON tag option, pronounced omit empty, tells the standard encoder to leave out certain empty values. If you attach that option to an ordinary boolean, false is omitted. If you attach it to a pointer to a boolean, a nil pointer is omitted, but a non-nil pointer to false is included. This option concerns output. It does not turn a field into an optional input field or perform validation.

Let's return to the Python dictionary for a moment. Go can decode JSON into a map with string keys and values of type any. Any is another name for the empty interface, and it can hold values of many different Go types. This is useful for data whose shape genuinely varies, such as a tool that inspects arbitrary JSON documents.

There is a cost. Before performing type-specific operations on a value, you may need a type assertion or a type switch. Also, when a JSON number is decoded into an empty interface by default, it becomes a sixty-four-bit floating-point number. That can lose precision for large integers. Python's default decoder, in contrast, normally represents integer-shaped JSON numbers as Python integers. In Go, a known integer field or a decoder option called Use Number can help preserve the precision you need. The right choice depends on what the numbers mean.

You do not have to choose between a completely rigid struct and a completely dynamic map for an entire application. You can use a typed envelope for an event's kind and identifier, while retaining the event-specific payload as raw JSON until you know which type should receive it. Flexibility can be local rather than contagious.

Another decision concerns unknown fields. The usual JSON decoder ignores members that do not match the destination struct. That can be beneficial when a remote service adds fields your client does not yet understand. But if you own a configuration format, silently accepting a misspelled setting can lead to hours of debugging. The standard streaming decoder offers an option to reject unknown fields when decoding into structs.

That option is not a comprehensive schema validator. It will not make missing fields mandatory or reject every questionable feature of an input document. And if you use a streaming decoder for a request that should contain exactly one JSON value, make sure there is no second value or malformed trailing input. A successful first decode only establishes that one value was read.

For a final optional exercise, suppose you are designing a command-line utility that reads a configuration file. You expect a server address and a timeout. Would you keep the configuration as a general map throughout the program, or decode it into a struct and validate it at startup?

For a stable configuration format, I would begin with a struct. I would reject unknown settings to catch spelling mistakes, decide explicitly what an omitted timeout means, and validate the address and timeout before launching the application. If the utility also supports arbitrary plug-in settings, those settings might deserve a more flexible representation. The goal is not to eliminate dynamic data. It is to keep uncertainty where it belongs.

This approach has a cost. You maintain types, tags, and validation code. Changes to an external protocol may require updating several pieces of your program. For small exploratory scripts, a Python dictionary may be the faster path to a working solution. For a long-lived Go service, the explicit contract often repays that investment by making internal code easier to understand and change.

Three ideas are worth taking away. First, a typed destination turns external data into ordinary Go values, while struct tags describe how those values relate to JSON. Second, missing, null, and zero are different concepts; choose a representation that preserves the distinctions your application needs. Third, decoding is only one part of a trustworthy boundary. Validate the meaning of the result before handing it to the rest of your program.

In the next episode, we will apply this approach to HTTP services, where receiving, decoding, validating, and responding to a request becomes part of a complete application built with the standard library.
