Suppose someone asks you to build a tiny inventory service. It needs one endpoint that returns information about a product, another that reports whether the service is alive, and perhaps a little logging. If you have spent years building Python applications, you might immediately reach for Flask or FastAPI. You know roughly how the project will look before you have written the first endpoint.

Now suppose you're building the same service in Go. A colleague suggests that you start with the standard library. Not a miniature framework that somebody published last week. Just the networking and HTTP packages that come with the language.

Is that really enough? And if it is, why does writing a web service this way feel different from building one from low-level sockets?

The answer has surprisingly little to do with saving dependencies. It has much more to do with the shape of the abstractions you are given.

Think about a typical Python web application. You write a function, register it against a route, and let the framework invoke it when a matching request arrives. Your function might return a dictionary, and the framework turns that dictionary into a JSON response. A decorator can attach authentication requirements. Validation may happen before your function is even called.

These are useful conveniences. They eliminate repetitive work and make applications with hundreds of endpoints more consistent. And underneath them, Python already has ways to separate servers from applications. WSGI and ASGI are examples of application interfaces that allow different pieces of the ecosystem to cooperate. You can write Python web software without a framework, too.

What is interesting about Go is that its standard HTTP library already occupies much of the space between the transport layer and your application. It can serve HTTP requests, dispatch them according to routing rules, and give application code a common contract to implement.

That contract is the handler. A handler is simply something capable of serving an HTTP request. Technically, it is an interface with one method, called Serve HTTP. The method receives a request and something called a response writer. It doesn't return a response object.

That last detail deserves attention. In many Python frameworks, you return a value describing the response. In Go's standard approach, you use the response writer to construct the response as part of executing the handler. You decide the headers, the status and the body.

A handler doesn't have to be an elaborate object. An ordinary function with the appropriate parameters can be adapted into one. Alternatively, a struct might implement the handler interface with a method, using fields to hold dependencies such as a database connection. Both can participate in exactly the same server architecture.

Remember implicit interface satisfaction? We don't need all our handlers to inherit from a common application class. A type that supplies the required method satisfies the contract. The HTTP server doesn't need to know what kind of business logic is behind it.

Now follow a request through a small inventory application. A client wants information about item forty-two. The HTTP server receives the request and parses the protocol. It passes the request to its configured handler. But that handler doesn't have to be the function that actually looks up the item. It can be a router.

Go's standard router is called Serve Mux. Mux is short for multiplexer. Here, that means something which takes incoming requests and chooses where they should go. You register a pattern describing a request, along with a handler for that pattern.

Modern versions of Go let you include the HTTP method and named path segments in a pattern. So you can describe a request for getting an item, with an identifier at the end of the path. When the request arrives, your handler can retrieve the identifier by name. You can register a different handler for creating an item with a POST request.

The router handles the distinction between a request whose path is unknown and one whose path is recognized but whose method isn't supported. There are also rules for more specific patterns taking precedence over broader ones. This is not a fully featured application framework, but it is enough routing machinery for a considerable number of services.

Here is the beautiful part of the arrangement. The router is itself a handler. The server sees a handler, and the router sees a collection of handlers. The same small abstraction applies at two different levels. That means we can build another layer without inventing a new interface.

Before doing that, let's consider what happens inside the endpoint.

The request contains information about what the client wants. Its method, its URL, its headers, and possibly a body. The body can be consumed as a stream. If you remember the episode on readers, you already have the right mental model. You don't necessarily need to load the entire incoming message into memory. For a small JSON request, you might use a decoder, while taking care to limit how much input you accept.

For the inventory lookup, the handler extracts the item identifier, asks an application function for the corresponding product, and checks whether that operation succeeded. If the item doesn't exist, the handler sends a not-found response. If everything went well, it sets a JSON content type and encodes the product into the response writer.

Notice how much of this is ordinary Go. An application function can return a product and an error. The handler translates application failures into HTTP responses. The business logic doesn't need to know about headers or status codes. And the JSON encoder already knows how to write to a writer, another familiar standard library interface.

This gives us a practical separation. The application decides what happened. The handler decides how to communicate it over HTTP.

There is a trap in the response writer model, though. It is easy to think of the response as a dictionary that you can keep changing until the handler finishes. That isn't the right model. Think of it as an outgoing message that may already be on its way.

Here is a short prediction exercise. You can think about it silently, or just keep listening. Your handler begins writing a successful response body. Then a database operation fails. You ask the response writer to send an internal server error status. What status should you expect the client to see?

The important event was the first write. If you hadn't already selected a final status, that write selected a successful status, two hundred, for you. The final status is now committed. Asking for an internal server error afterward doesn't replace it. The client may receive a successful status with an incomplete or otherwise invalid body.

This is why it is usually sensible to finish the operations that determine success or failure before committing a response. For a small JSON document, preparing the document in memory can make handling serialization failures simpler. For a large download, however, buffering everything would defeat the purpose of streaming. In that case, you need to accept that failures can occur after transmission begins and design accordingly. This isn't unique to Go. The underlying HTTP constraint applies to Python streaming responses as well. Go's writer abstraction makes it particularly visible.

There is another detail worth remembering. A helper that writes an HTTP error response does not automatically exit your Go function. Unless you return or otherwise change control flow, the rest of the handler continues executing. The error-handling habits from earlier episodes still apply at the web boundary.

Now imagine that every request should be logged. We could put logging into every endpoint, but that would mix a general service concern with the inventory logic. Instead, we can wrap a handler with another handler.

The wrapper receives the request first. It records when the request started, invokes the original handler, and then records how long it took. From the server's perspective, nothing has changed. It is still calling something that satisfies the handler interface. This wrapping pattern is what we call middleware.

A middleware function typically takes a handler as its input and produces a handler as its output. You can build one for logging, another for authentication, and another for adding response headers. Then you combine them. The outermost wrapper receives the request first. If it delegates inward, the next wrapper runs, until eventually the endpoint is reached. When the inner call finishes, execution returns outward.

Authentication middleware doesn't even have to call the next handler. If credentials are missing or invalid, it can send an appropriate response and return. The inventory endpoint never runs.

This is quite close to function decorators and middleware in Python. The underlying idea isn't a Go invention. The particular advantage here is that the composition operates on the same standard interface as the server and router. You can reuse a compatible wrapper across quite different services without requiring them to share an application class or framework.

One more thing: the server can handle multiple requests concurrently. A handler is not an exclusive turn at a global application object. If a hundred clients arrive, your handler may be executing for several of them at the same time. Request-local variables are useful, but a shared map captured by a handler is still shared mutable state. You need synchronization if it is being modified concurrently. A framework would not eliminate that responsibility.

You also don't need to launch a new goroutine merely because a handler calls a database. Writing sequential code inside a handler is a natural starting point. The server already manages concurrency across requests. Introduce extra concurrent work when the application actually benefits from it, and account for its lifetime.

Let's try one final mental exercise. Suppose your service needs to authenticate callers and log the duration of every incoming request, including requests that fail authentication. You have two middleware wrappers and an inventory handler. Which wrapper should be on the outside? Thinking about this is optional.

The logging wrapper should be outside authentication. It starts measuring before authentication runs. If authentication rejects the request, control still returns to the logger, which can record the duration. Put authentication outside instead, and rejected requests never reach that logging wrapper. You might choose that arrangement deliberately in some circumstances, but it doesn't satisfy the requirement we just described. Middleware order is part of your application's behavior, not just decoration.

One useful consequence of all these small contracts is testability. You don't have to start a real HTTP server to test most handlers. Go provides a testing package that can construct an incoming request and a response writer that records what was written. Call your router or handler directly, then inspect the recorded status, headers and body. A separate integration test can exercise a real server when the network behavior matters.

For a modest service, I would begin with an explicit router, a few handlers and normal application functions. I would add middleware only for concerns that really are shared. Before exposing the service publicly, I'd also address timeouts, input limits, authentication, deployment security and graceful shutdown. The standard library provides important building blocks for these jobs, but it doesn't configure all the policies on your behalf.

For a larger API, a framework or smaller third-party packages may be an excellent choice. Repeating validation and error formatting across fifty endpoints is not inherently better than sharing a well-designed abstraction. Automatic API documentation, consistent binding of request data to types, and established team conventions can be worth a dependency. The relevant question is what useful behavior the dependency provides, not whether using it is somehow less Go-like.

Keep three ideas from this episode. First, the handler is the common contract between servers, routers, endpoints and middleware. Second, an HTTP response is something you write, and once its final status is committed you cannot simply replace it. Third, composition lets you share behavior without putting all of your application inside a framework.

There is still a question we haven't answered. What happens when a client disconnects while your handler is waiting for a database? How can the rest of the application know that the work is no longer needed? That takes us to the next episode, and one of the most important interfaces in practical Go services: context.
