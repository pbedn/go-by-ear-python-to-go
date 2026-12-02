You have just written a small program that reads sales records from a file and calculates a daily total. It works. Now a colleague wants to use the calculation in a web service, without bringing along your command-line program. In Python, you might move a class into another module, or extract a function into a shared library. In Go, there is another question worth asking first. What should the sales package promise to the rest of the program?

That question changes how you organize code. Instead of beginning with a hierarchy of classes, or deciding which file deserves which function, you start thinking about boundaries between packages. Today, we'll explore what those boundaries mean, what the compiler enforces, and how they help you design software that can change without making every caller change with it.

Python already gives you excellent tools for organizing programs. A module is an object with its own namespace. You can group modules into packages, expose a convenient interface through a package's initialization file, and use a leading underscore to mark a function as an implementation detail. Experienced Python developers know not to depend on those details unless they have a very good reason.

But that convention usually leaves the decision to the caller. If you know the name of an internal function, you can often import it directly. Even the special list of public names, called double underscore all double underscore, primarily controls what a wildcard import brings into the caller's namespace. It is not a general access restriction. This flexibility can be very useful when debugging, experimenting, or adapting a library that doesn't quite expose what you need.

Go makes a different choice. It gives the package a boundary that ordinary source code cannot simply ignore. To understand that choice, separate three ideas: a file, a package, and a module.

A file is a convenient way to organize source text. A typical Go package can contain several source files in one directory. They declare the same package name, and the declarations at package level belong to that shared package. A module, in Go terminology, is a collection of packages managed together for dependency and versioning purposes. A project may have a single module containing many packages. The word module therefore means something different from what it usually means in Python.

Suppose our sales package has one file containing a total calculation and another containing validation helpers. The total calculation can call a package-level validation helper directly. There is no need to import the other file. Moving the helper between those two files does not change the package's public interface. You can split a large file simply to improve readability without inventing a new architectural boundary.

There is one detail worth remembering. Imports themselves belong to individual source files. If two files both use the formatting package, each normally needs its own import for it. Sharing package declarations does not mean sharing import declarations.

Now consider what happens when another package wants to use our calculation. Go uses a naming rule to decide which declarations are exported. For ordinary names written with English letters, an exported name starts with an uppercase letter. A lowercase name is not exported. The precise rule also covers uppercase letters from other writing systems, but for most everyday Go code, the uppercase distinction is enough.

Suppose the sales package has a function called Total, beginning with a capital T, and a helper called validate, beginning with a lowercase V. Another package can import sales and call Total. It cannot directly call validate. The compiler rejects that reference. But every ordinary source file belonging to sales can use validate, subject to normal scope rules.

The same idea applies to package-level types, variables and constants, and to fields and methods. A capitalized local variable inside a function is not suddenly public, though. It remains local. Capitalization controls export only in the relevant declaration contexts.

Consider a sales report with an unexported running total. Any function in the sales package can access that field if it has the report. An outside package cannot directly select it. Unlike class-private access, this boundary surrounds the whole package.

That makes it useful to keep closely related behavior together. It also means the people maintaining that package must preserve its invariants themselves. Merely making a field unexported doesn't make every operation safe, and exporting a function that exposes mutable internal data can still undermine encapsulation. Visibility is a tool for designing a contract, not a substitute for designing it well.

Here's a short prediction exercise. Thinking silently is optional. Suppose you have two files in the sales package. One declares an unexported validation function. The other declares an exported calculation that calls it. A third file, belonging to a different package, tries to call that same validation function through an import. Which calls are allowed?

The calculation inside sales can call the helper. The other package cannot. The distinction is not which file contains the helper, but which package owns the declaration. If you move that helper to a separate package, the original call may no longer work without redesigning the boundary. Moving between files is often organization. Moving between packages is potentially an API change.

There is a second design consequence of packages that becomes apparent when you read the standard library. Names are chosen with their package in mind. In Python, you might use a direct import that brings a function or class into your local namespace. Go usually calls imported functions through the package name. When you use the strings package, for example, you can call Contains. You don't need a function called StringsContains, because the package already supplies the context.

Think about a package called invoice. If it has a central Invoice type and a function that constructs one, the constructor might simply be called New. At the call site, you read invoice dot New. Calling it NewInvoice might be reasonable if the package constructs several different kinds of things, but repeating the package name without adding meaning creates noise.

New isn't a constructor keyword in this context. It's an ordinary function following a naming convention. It can return a value, a pointer, or even an error along with a result. Nor does every type need a constructor. As we learned with zero values, sometimes the most convenient object is one that already works without special initialization.

Package names should help callers understand what they are doing. A package called utils tells you almost nothing. It might contain date formatting, file operations, validation, and networking. Such a package can be convenient initially, but unrelated responsibilities can accumulate. Eventually, changing one little helper means navigating a package whose purpose nobody can describe clearly.

Shared utilities can be appropriate. The question is whether they have a coherent responsibility.

There's also a distinction between the package's name and its import path. The path identifies where the package comes from in the build. The declared name is normally what you use to qualify its exported identifiers. They conventionally agree at the final part of the path, but that is not required. If two imports have the same name, Go allows you to choose a local alias. You don't need to make every package name globally unique.

Now for one of the more surprising restrictions for a Python developer: Go rejects import cycles. Not just obvious cycles between two packages, but indirect ones as well. If package A imports B, and B eventually imports A through some third package, the build cannot proceed.

Python can support circular imports in some circumstances. Because a module can already exist in the import cache while its code is still running, a circular import might work, or it might expose a partially initialized module whose expected attributes aren't available yet. Moving imports into functions can sometimes solve an initialization problem. Go does not offer that escape route. Imports are declared at file level, and the package dependency graph must remain free of cycles.

Why accept that restriction? One benefit is that package dependencies have a clear direction. The tools can determine which packages must be built and initialized before others. For the programmer, a cycle also provides useful feedback: two supposed components cannot currently stand apart in the way their boundaries suggest. That doesn't prove your whole design is wrong. It may simply mean you split a coherent responsibility too early.

Return to our sales calculation. The sales package needs no knowledge of the web service. The web service depends on sales, not the other way around. But suppose sales now wants to send its results to a dashboard, and imports the dashboard package. The dashboard already imports sales so it can display the report. We've created a cycle.

One solution is to leave presentation to the caller. Sales returns a report. The application receives it and passes it to the dashboard. Now the calculation doesn't know anything about presentation. Another possibility, if sales truly needs to invoke some external behavior, is to define a small interface in sales that describes only the operation it needs. A dashboard implementation can satisfy that interface implicitly, and the application connects the two. That is the interface lesson in action. Neither approach requires creating a giant shared package for everything.

Here's our second mental exercise. Suppose a report generator imports a storage package to save reports. Storage imports the generator because it wants to know the generator's report type. The compiler reports a cycle. Would moving both functions into different files solve it? And what would you try instead?

Different files won't change the import graph. You could decide that generating and saving are separate operations and let the application coordinate them. Or, if there really is a shared domain concept, move that concept into a small package that both can depend on independently. If the two responsibilities genuinely belong together, combining the packages may be simpler. The right answer depends on what the components need to know about each other, not on how many files they contain.

This brings us to public contracts. A useful package offers callers the operations they need, without requiring them to understand its internal representation. Suppose our sales package initially calculates totals by looping through a slice. Later we might change its algorithm or split the work into several helpers. If the exported function retains the same signature and documented behavior, callers need not change just because our implementation changed.

But exporting a name is easy, and taking it away can be expensive. Callers may rely on an exported field, function, or type, even if you originally intended it to be temporary. Exported names are candidates for the contract you maintain, so choose them deliberately. That doesn't mean every exported identifier is automatically promised to remain stable forever. Documentation and versioning matter as well.

Go's tooling also recognizes a special directory name, internal, that restricts which other packages can import the packages inside it. This is different from lowercase visibility. An internal package can export names for use by permitted neighboring packages, while remaining unavailable to unrelated projects. That is handy when one application needs several cooperating packages but isn't offering them as reusable libraries.

In practice, start with a small number of packages. Keep private helpers private, expose operations that make sense to callers, and introduce new boundaries when responsibilities become clear. The trade-off is that Go's stricter boundaries sometimes require more deliberate design than Python's flexible imports. You may need to expose a supported extension point instead of reaching into another package. And splitting everything prematurely can create needless interfaces and awkward dependencies. A package boundary should earn its place.

Three ideas are worth taking away. First, files organize text, but packages organize visibility and cooperation. Second, read exported names in the context of their package, and treat the public interface as a contract rather than a collection of convenient helpers. Third, keep dependencies moving in one direction; when a cycle appears, reconsider who needs to know what.

In the next episode, we'll look at what happens when those contracts fail. We'll explore how to return errors that give callers enough information to make good decisions, without exposing unnecessary implementation details.
