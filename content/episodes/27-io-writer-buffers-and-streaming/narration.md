Suppose your Python service receives a two gigabyte log file. It needs to compress that file, save the compressed version, and calculate a checksum of the original. You could read the entire file into memory, calculate the checksum, compress the bytes, and then write the result. It would be a perfectly understandable program. But what happens when ten customers upload files at the same time? And why should your service have to finish receiving a file before it starts processing it?

Today, we're going to build a different mental model. In Go, a stream of bytes can travel through several pieces of a program without any one of them needing to possess the entire stream. And perhaps the most interesting part is how little those pieces need to know about one another.

If you've spent years writing Python, some of this will already feel familiar. Python file objects have read and write methods. You can iterate over a text file, use a buffered binary stream, or wrap a file in a gzip compressor. There's even a function in the shutil module, called copy file object, that transfers data between file-like objects in chunks by default.

So streaming is not an invention of Go. Python is quite capable of it. The difference worth studying is the role that small, explicitly typed interfaces play throughout the Go standard library. In Go, these interfaces give you a common vocabulary for assembling components that might otherwise appear unrelated.

In the previous episode, we met the Reader interface. A reader accepts a byte slice provided by its caller, fills some of that space with data, and reports how many bytes it produced, along with an error if appropriate. It doesn't promise to fill the whole slice. And it might produce useful bytes and report the end of the stream in the same call.

Now consider the other half of that relationship. A Writer is something that accepts bytes. Its Write method receives a byte slice and returns the number of bytes accepted and an error. If it accepts fewer bytes than it was given, the Writer contract requires it to report an error.

This is a very narrow promise. It doesn't tell you whether the bytes are being sent to a disk, transmitted to a client, compressed, or kept in memory. It doesn't even guarantee that the bytes have physically reached their final destination. What it tells you is that this particular component accepted some data, or encountered a problem while trying to accept it.

Because Go interfaces are satisfied implicitly, a type doesn't need to announce that it implements Writer. It just needs the appropriate method and must honor its contract. A file can be a writer. So can a network connection. So can a compressor. Even an object calculating a cryptographic hash can be a writer, despite not preserving the original data for later retrieval.

Think about a function that generates a report. Instead of making it return one enormous string, or giving it a filename and telling it to open a file, we can give it a Writer. As the function produces each part of the report, it sends that part to the writer. Now the caller decides where the report goes. A command line tool might send it to standard output. A service might send it to a response body. A test might send it to an in-memory buffer and examine the result.

The report generator doesn't change. Its responsibility is producing the report, not deciding where the report lives. That's a design benefit quite apart from performance.

But how do we connect a reader to a writer when we don't actually need to interpret their data? The standard library provides a function called I O Copy. You give it the destination writer first, then the source reader. It transfers data until the source reaches its end, or an error interrupts the transfer. It reports a byte count and an error. Reaching the ordinary end of the source is considered successful completion.

Conceptually, Copy reads a portion of the input, writes that portion to the destination, and repeats. The storage used for one portion can be reused for another. Some concrete readers and writers provide specialized transfer methods, so the real implementation doesn't necessarily follow that exact loop. You don't need to depend on a particular chunk size or assume that every transfer copies through a Go byte slice.

This is how you might copy a huge file without allocating a huge slice to contain it. But notice the qualification. The copy operation can work incrementally. That doesn't mean every destination does. If the destination accumulates everything in memory, your program will still accumulate the entire result. Streaming describes the way data travels, not a universal guarantee about memory consumption.

Which brings us to the word buffer. In Go, you'll encounter two important kinds of object that are easy to confuse because both have buffer in their names.

The first is bytes Buffer. Think of it as an expandable in-memory collection of bytes that can be used as a reader or a writer. You can write several pieces of data into it, and later retrieve or read the accumulated contents. Python's Bytes I O offers a comparable in-memory stream, although the details of reading and positioning differ.

A bytes Buffer is useful when you genuinely need the whole result in memory. Perhaps you're generating a small message for a test, or assembling a request body. But if you copy a two gigabyte file into an initially empty bytes Buffer, you haven't solved your memory problem. The buffer must retain those bytes until you consume or discard them.

The second kind is the buffered writer from the buff I O package. Rather than being the final home of your data, it wraps another writer. It can hold small writes temporarily and send them downstream in larger batches. Large writes may also pass through without first being accumulated in the buffer.

Why bother? Suppose you're writing a report in thousands of short pieces. If every small operation reaches an expensive underlying destination, you may pay a lot of overhead. Combining small writes can reduce calls to that destination. For a file, that may mean fewer trips into the operating system. Whether it helps depends on what the underlying writer already does, and on the shape of the workload.

The cost is that data might remain in the buffer when you expect it to have moved on. And that's where our first mental exercise comes in. Thinking about the answer is entirely optional.

Suppose we create an empty bytes Buffer. We put a fresh buffered writer in front of it, with plenty of space. We write the five letters of the word hello into the buffered writer. It reports success. Immediately afterward, we ask the underlying bytes Buffer how many bytes it contains. Will it contain five bytes, or none?

The answer in this example is none. The outer writer has accepted the five bytes, but it hasn't sent them to the inner writer yet. Call Flush on the buffered writer, and assuming success, the underlying buffer now contains five bytes.

This distinction matters even more when the inner writer is a real file or a socket. A successful Write to a buffered writer does not prove that the underlying destination has accepted the data. A later Flush might encounter the first actual output error. So you need to check the error from Flush, not merely the errors from your earlier writes.

And flushing a Go buffer is not the same as making a file durable on physical storage. There can be additional buffering in the operating system or storage system. A file synchronization operation addresses a different layer, and even then durability depends on the system and the guarantees you require.

Now let's return to the log compression service. Open the input file as a reader and the output file as a writer. Wrap the output file in a buffered writer if batching is useful. Then create a gzip writer that sends its compressed output to that buffered writer.

From the perspective of I O Copy, the gzip writer is simply the destination. Copy supplies uncompressed bytes. The compressor transforms them and passes compressed data downstream. The buffered writer may combine pieces of that compressed data before passing them to the file.

To calculate the checksum at the same time, Go offers a helper called Tee Reader. It wraps a reader and also accepts a writer. Whenever data is read through the wrapper, it sends those bytes to the supplied writer before completing the read. Give it a hash calculator as that writer, and the original bytes contribute to the checksum on their way to the compressor.

Notice how much work we've accomplished without inventing a pipeline framework. Each component understands a small contract. Copy drives the transfer. The tee observes the input. The compressor transforms it. The buffered writer batches output. The file receives it. None needs to understand the full purpose of the service.

There is no requirement to start a separate goroutine for every component. This particular arrangement can work through ordinary, synchronous function calls. If the destination becomes slow and its writes block, that delay can propagate back through the pipeline. Eventually the next input read has to wait. Buffering can absorb some temporary imbalance, but it cannot make a persistently slow destination fast. This is a simple form of backpressure: the consumer's ability to accept data influences how quickly the producer can proceed.

There's one more subtlety. When Copy finishes successfully, it doesn't automatically finish every object in the pipeline. The gzip writer may still need to emit compressed data and the final information that makes the archive complete. Closing that writer finishes the gzip stream, but does not close the writer underneath it. Our buffered writer may then still contain some of the final compressed bytes.

So the order matters. Finish the gzip writer first. Then flush the buffered writer. Then deal with the underlying file, including its close error. If you flush the buffer before finishing the compressor, you may leave newly produced data stranded in the buffer. And if anything fails, don't treat a partially produced archive as a completed result.

Here's our second mental exercise. Suppose a report generator already writes to an arbitrary Writer. Your tests need the complete report as bytes, while production needs to send a potentially enormous report to a file. Would you modify the generator so it always builds the entire report in a bytes Buffer and then copies it wherever it's needed?

Probably not. Keep the generator independent of that decision. In tests, supply a bytes Buffer and inspect the accumulated result. In production, supply the file directly, or put a buffered writer in front of it when the workload benefits. The same generator works in both situations. The caller chooses whether to retain or stream the output. That is a more useful separation than making every caller pay for the most memory-intensive case.

Of course, there are situations where keeping everything in memory is the better design. If your input is small and bounded, reading it all can make parsing simpler. If an algorithm needs to sort all records or repeatedly jump to arbitrary positions, streaming alone doesn't remove that requirement. You might need an in-memory representation, temporary storage, or a different algorithm. And if you're sending live progress messages, delaying them to fill a buffer could make your interface feel unresponsive.

Start with the behavior your application actually needs. For a large sequential copy, use Copy. For many small writes, consider buffering and measure if the difference matters. For a small result you need to inspect, an in-memory buffer may be ideal. For a transformation, see whether the library already exposes a reader or writer that you can compose. And remember that streaming doesn't by itself limit the total amount of data an untrusted client can send. You still need appropriate limits and timeouts at the boundary.

Three things to remember. First, Reader and Writer describe the movement of bytes, not where the bytes live. Second, incremental copying and buffering are different decisions: one controls how data moves, the other how it is temporarily retained or batched. Third, accepting data is not the same as finishing delivery. Check errors and finish each layer in the right order.

We've talked about bytes throughout this episode, without asking what those bytes actually mean. Next time, we'll explore why Go distinguishes byte sequences from text, and what happens when those streams contain characters from languages around the world.
