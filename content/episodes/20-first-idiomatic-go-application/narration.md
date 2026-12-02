You've just been asked to build a command-line utility. It takes a CSV file exported from another application, checks that the records have the expected shape, and prints a summary. Nothing revolutionary. But it's your first real Go application, and you're staring at an empty project wondering what belongs there.

Should you create a parser class, a service layer, a repository, and an abstract interface for each? Should you start a goroutine for every record? Or should you write everything in the main function and call it a day?

Today, we're going to design this application without writing a single line of code together. By the end, you should be able to sit down at a keyboard and know what to implement first, what to test, and which architectural decisions can wait.

If you've spent years writing Python, you probably already have a perfectly reasonable way to solve this problem. Open a file using a context manager, pass it to the CSV reader, iterate over the records, and count them. Maybe you expose a function that returns a dictionary with the results. If something goes wrong, an exception can travel up to the command-line boundary, where you translate it into a useful message.

That's a good design. Python doesn't require classes or a framework for a utility like this. Its standard library is capable of streaming CSV records, and you can test ordinary functions with in-memory input. Much of that intuition transfers directly.

The interesting part is where Go encourages you to make different decisions. Rather than starting with the architecture of an imagined larger application, we're going to follow the data and the responsibilities of the program we actually need.

First, let's settle the contract. Our input is a comma-separated file with no header. Every record must contain exactly two fields. We don't interpret the values in those fields yet. We simply count valid records. An empty file is acceptable and produces a count of zero. A malformed record makes the whole operation fail. We won't silently skip it, and we won't print a partial count as if it were the final result.

These are product decisions, not Go rules. Another application might need to collect invalid records and continue. Choosing the behavior now makes both the implementation and the tests easier to reason about.

Now consider how the program runs. Somebody supplies a filename. We open it, process its contents, print the result, and exit. There are two different kinds of responsibility here. One is dealing with the outside world: arguments, files, terminal output, and exit status. The other is understanding CSV data and producing a report.

I'd start with two packages. The main package owns the command-line behavior. A small package called summary owns the processing logic. You could begin with one package for a smaller utility; the separation here is useful because the processing operation has a clear contract that makes sense independently of the command line.

Go's packages are not simply folders for categorizing classes. A package provides a namespace and a boundary around a set of related declarations. You decide which names other packages can use. An identifier beginning with an uppercase letter can be exported under the language's rules. The rest of the implementation can remain private to the package.

Our summary package needs very little public surface. It exposes a function called Read and a struct called Report. Read consumes input and returns a report together with an error. Report contains the record count. We don't need a SummaryService object, a factory for constructing it, or a method for every step of the process.

A report struct names the result and leaves room for related information. An integer would also be reasonable today.

Methods are useful when behavior naturally belongs to a value. Here, local variables and a function are sufficient.

Here's the next decision, and it's one of the most valuable Go habits. What should the Read function accept? A filename? An open file? A slice containing all the bytes of the file?

Think about what the CSV processor actually needs. It doesn't need to know the filename. It doesn't need to know how to open a file. It only needs a source of bytes from which it can read.

Go's standard library already has an interface for that. It's called I O Reader. The interface describes a reading operation, including how many bytes were obtained and whether an error occurred. A file satisfies it, and so does a reader backed by a string in memory. The CSV package accepts this interface directly.

So we give our function a Reader, not a filename. We haven't invented an abstraction to prepare for a hypothetical future. We've reused a real abstraction that is already understood by the code we're calling.

Python has a similar idea in file-like objects, and its CSV reader can accept an iterable of strings. The distinction isn't that Python lacks flexible input. Go expresses this particular requirement as a statically checked interface, and implementations satisfy it through their methods rather than through an explicit declaration of membership.

Inside our function, we create the standard library's CSV reader, configure it to expect two fields, and read one record at a time. We don't need to load the entire file into memory. We don't split the input on commas ourselves, either. CSV can contain quoted commas and even newlines inside a quoted field. A proper parser handles those details.

After each successful read, we increment the count. Eventually, the reader reports end of file. That means normal completion. We return the accumulated report and a nil error. If reading fails for another reason, we return an error with useful context, including which record we were attempting to read. Under our chosen contract, we return an empty report in that case.

Here's a little prediction question. Thinking about it is entirely optional. Suppose the first hundred records are valid, but the next record has only one field. What should the calling code receive, and what should it print?

Remember that our contract distinguishes completing a summary from attempting one. The caller receives an empty report and a non-nil error. It reports the failure, not a successful summary of a hundred records. Returning a partial result would also be possible in Go, but the API would need to explain when and how callers may use it. Multiple return values alone don't decide that policy.

There's another responsibility we haven't discussed: closing the file. The command-line code opens it, so that code is responsible for closing it. Once the open operation succeeds, we arrange a deferred close. The processing function receives only a reader and doesn't assume ownership of that resource. This is a useful convention, not a restriction enforced by the Reader interface. If an API transfers ownership, that needs to be clear.

For this small program, I would put the command-line work in a function called run, returning an error to main. Main can then print a diagnostic to standard error and exit with a nonzero status. The run function gets to finish its deferred cleanup before main terminates the process.

That's more important than it might sound. Calling the operating system exit function directly from deep inside the processing code would terminate the program without running deferred functions. It would also make the processing code much harder to reuse and test. Let the place that owns the command decide when to terminate it.

Now for a trap that often appears when developers make their first Go design more flexible. They create an interface for everything: a file opener interface, a report builder interface, a parser interface, and perhaps a separate interface for the summary service itself. Suddenly the project has more contracts than behavior.

Go makes small interfaces convenient, but that doesn't make interfaces free. Every abstraction introduces another contract to understand and maintain. In this example, the standard Reader is enough to substitute input. We can also accept a standard Writer for output in our run function, which lets us test printed results without intercepting the terminal. The concrete report is easy to inspect. We can call the summary function directly. No mock framework is necessary.

A custom interface may become useful when a consumer genuinely needs interchangeable implementations. Introduce it for that reason, not because every type needs an abstract counterpart.

How do we know the design works? Start with a handful of tests. Feed the summary function two valid records and expect a count of two. Give it empty input and expect zero without an error. Give it a malformed record after a valid one and expect an error rather than a successful partial result. Include a quoted field containing a newline, and check that it's still a single record.

Use a string reader for processing tests. At the command-line boundary, use a temporary file and memory buffer. Test missing arguments, missing files, and a writer that deliberately fails.

Go's standard testing tools can run these package tests together. We haven't introduced a framework. More importantly, the tests exercise actual behavior through useful boundaries, rather than verifying that a chain of internal mock objects called one another in a particular order.

What about concurrency? After the previous episodes, you might feel that a proper Go application should demonstrate goroutines and channels. But our CSV file is a stream of records. Counting them is almost no work once they've been parsed. Starting a goroutine for each record adds scheduling and coordination, and may make failure handling harder. It doesn't automatically make the parser faster. For now, keep the program sequential.

Suppose the requirements change. The utility must summarize a hundred independent files. Each file takes appreciable time to process. Now there may be an opportunity to overlap work, depending on storage, processor capacity, and the nature of the processing. We can measure first and, if it helps, process a limited number of files concurrently.

Here's our second mental exercise. Each worker produces a report for one file. Should all the workers increment a shared global count, or could they each return their own result to a coordinator?

I'd begin with independent results. A channel can carry each completed report and its error to the coordinating goroutine, which combines the counts. A bounded worker group limits how many files are open at once. The coordinator must account for workers finishing, including when a file fails. We would also have to decide whether to stop early or collect all errors, and whether to preserve the original order of filenames.

A mutex protecting a shared total would also be a valid synchronization choice. Channels aren't compulsory. But local counts with one place responsible for aggregation fit this particular problem nicely. Don't implement any of this until the new requirement and measurements justify the additional machinery.

To implement this tomorrow, create a module, write the processing function and tests, then wire up the command-line boundary. Format, test and build with Go’s standard tools. Try a representative file before expanding the design.

We've reached the end of the core course, and the most important thing about this application is how ordinary it is. We've used packages to express responsibilities, a struct to express data, and an existing interface to express a dependency. We've chosen explicit failure behavior and written tests around it. And we've deliberately left concurrency out until it solves a real problem.

Take three ideas with you. First, design around the operation and its contract, not around an inherited class hierarchy. Second, expose only the abstractions you can explain in terms of actual responsibilities. Third, make failure, ownership, and coordination deliberate decisions.

In the next part of the course, we'll examine the mechanics behind these decisions more deeply, beginning with what a slice really contains. Later, we'll return to the Reader interface and discover how far this modest streaming design can take us.
