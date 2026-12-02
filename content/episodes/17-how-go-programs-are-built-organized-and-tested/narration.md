You've written a useful little Python script. It cleans up text before you feed it into another program. A colleague asks for a copy. Then someone asks whether the cleaning function can be reused in a service. Soon you need to think about dependencies, formatting, tests, and how other people will run the thing.

Now suppose you write the same utility in Go. Before choosing a project template, a test framework, or a build system, there's an interesting question worth asking. How far can you get with the tools that came with the language?

Quite far, as it turns out. And the interesting part isn't memorizing commands. It's understanding how those commands share a model of your software. Once that model becomes familiar, starting a new Go project becomes a fairly predictable activity.

In Python, you have a flexible collection of tools. Different projects can reasonably choose different workflows. You can execute a file directly with the interpreter. You can create a virtual environment to isolate installed packages. You might declare dependencies in a project configuration file, use a formatter such as Black, and choose between the built-in unittest framework and pytest. Modern project managers can bring much of this together into a single workflow.

Go makes a different choice. It provides a standard command, simply called Go, that coordinates much of the development process. Building, running, resolving dependencies, and testing all use closely related conventions. Formatting has its own standard tool, too.

Let's begin with the unit that ties the workflow together. A module.

We've already talked about packages as a way to organize responsibilities. A package brings together related declarations, usually from Go source files in a directory. A module is something different. It groups packages into a unit that can be versioned and distributed together.

Our text cleaning utility might contain a main package, responsible for running the command, and a separate package called normalize, responsible for the actual transformation. Both can belong to one module. We don't need to create a module for every package, just as we don't need to publish every Python module as a separate distribution.

To start a new Go module, use the command go mod init, followed by a module path. That path is the identity of the module. For a published project, it's normally related to the location from which people can obtain the source. For local practice, you can choose a suitable example path without publishing anything.

The command creates a file called go dot mod. This records the module path and a Go version requirement. As the project acquires external dependencies, it also records module requirements.

When you use an external package, the Go tool works with module versions to determine which source is needed for the build. The command go mod tidy brings the declared requirements into line with the packages needed by the module, including its tests. It can add missing requirements and remove unnecessary ones.

You may also see a file called go dot sum. It records cryptographic checksums used when verifying downloaded module content and module metadata. It is not simply a lock file listing the exact complete set of dependencies. The module requirements and Go's version selection rules determine the selected versions. A project that uses only the standard library might not need a sum file at all.

Coming from Python, resist the urge to create a virtual environment for every ordinary Go application. Go modules and the usual shared dependency cache already address much of the dependency management problem, although they're not equivalent to virtual environments. Go isn't isolating a directory of packages installed into a Python interpreter. It's selecting source dependencies for a build. You can still need separate environments for databases, external tools, or native libraries.

Now let's turn that source into a running program.

Our main package calls a function in normalize. That function takes text, removes surrounding whitespace, and replaces runs of whitespace with single spaces. The main package prints the result.

From the module's root directory, we can use go run, followed by a dot. The dot means the package in the current directory. If it's an executable main package, Go builds the program and runs it. This feels a little like launching a Python script, but compilation is part of the process. Go can reuse cached build results, so running it again doesn't necessarily mean compiling everything from scratch.

When we're ready to keep the executable, we use go build, followed by a dot. For this main package, the command produces an executable instead of launching the application. We can then run that executable independently of the source tree. There is no need to have a Go compiler installed just to launch the resulting program.

For many pure Go utilities, that makes distribution pleasantly simple. But don't turn that observation into a universal guarantee. The executable is built for a particular operating system and architecture. Some programs also depend on native libraries, external files, or other services. A single executable is a useful possibility, not a promise that every application has no external requirements.

And building a library package is different from building a main package. A library can be compiled and checked without producing a standalone program you can launch.

Here's an optional prediction question. No need to do anything except think about it, if you're able to. Suppose our main package grows into two source files. One contains the entry point, and the other contains a helper function. Both belong to the same package. What happens if you ask go run to execute only the file containing the entry point, instead of asking it to run the package?

The important distinction is what you asked the tool to build. When you explicitly give it a list of Go files, it builds a package from those files. It doesn't automatically include the other source file in that directory. If the entry point calls the missing helper, compilation fails. Running the package normally includes both eligible files. Build constraints and file naming rules can affect which files are eligible.

So, for ordinary application development, think in packages rather than individual files. Running one file is useful for a self-contained experiment. Running a package is usually what you want for a growing program.

There's another convention that becomes especially useful when the project grows. Formatting.

The standard Go formatter, called go format, converts valid Go source into a standard layout. You can use it directly, or use the formatting subcommand of the Go tool to format packages. Many editors can run it automatically whenever you save a file.

Python formatters give you much the same practical benefit. What's distinctive here is that the Go ecosystem has converged around a formatter supplied with the toolchain. You don't need a meeting to agree on indentation or a configuration file full of personal preferences. Code reviews can concentrate more on behavior and less on layout.

Let's say our utility now builds successfully. Does that mean it works?

Of course not. The compiler can check whether our function is called with appropriate types, but it doesn't know our business requirement for a string containing only whitespace. We need to express that requirement somewhere.

Go's testing tools fit into the same package-based model. A test source file has a special filename ending in underscore test, followed by the normal Go file extension. It lives alongside the package's ordinary source files. A typical test is a function whose name begins with Test, followed by an appropriate name, and which receives a testing object from the standard library.

The function calls the code under test, examines the result, and reports a failure through that testing object if the expectation isn't met. We don't need to inherit from a test class or install an assertion library. We can compare two strings with an ordinary conditional and report the expected and actual results.

There are two useful perspectives for package tests. Tests belonging to the package itself can access its unexported declarations. Tests in a separate external test package can import the package as a normal consumer would. The latter is valuable when you want to check the public contract rather than the implementation. You can use both approaches in the same project.

The command go test runs the tests for the specified packages. It creates and executes test binaries. Ordinary builds don't include the test source files. To test the packages under our module directory, we can use the recursive package pattern, spoken as dot slash three dots.

One detail can surprise people: in the usual package-list mode, Go can reuse successful test results when the relevant conditions are unchanged. A cached success is not a new execution. If you're investigating a test that might depend on changing circumstances, you can explicitly request an uncached run. Also, a passing test command is evidence about the tests it actually ran, not proof of correctness.

Now for one of the nicest connections between Go's tools. Documentation can participate in testing.

A documentation example can be a specially named Go function in a test file. Suppose we want to demonstrate how our Clean function handles a string with repeated spaces. The example calls the function and prints the result. A specially formatted output comment states what should appear on standard output.

When the test runner executes that example, it compares the output with the expectation. If someone changes Clean and the example no longer produces the promised result, the example can fail. The same kind of example can appear in generated package documentation. Not every documentation example is executed; an example without an output expectation is compiled but not run by the test runner.

Python has a similar idea in doctest. In both ecosystems, executable examples can reduce the distance between what a library promises and what it actually does. They're especially good at demonstrating small, deterministic operations. They aren't a replacement for tests covering failure paths, boundary cases, and larger interactions.

Here's our second optional exercise. A colleague wants to reuse the cleaning utility in another program. Should we put all the cleaning logic inside the main function and test it by launching the executable, or move the transformation into a normal function in a reusable package?

For this particular utility, the reusable function is probably the better boundary. Its behavior doesn't depend on printing to a terminal. We can test whitespace handling directly, document the function with an executable example, and let the main package focus on input and output. A small end-to-end test can still verify that the command behaves correctly when launched. For a truly disposable experiment, a single package might be enough. Don't introduce a package merely to satisfy an imagined architecture.

Three ideas are worth remembering. First, packages organize code, while modules organize versioned dependencies and distribution. Second, running and building are both operations on compiled Go code, with standard formatting keeping the source consistent. Third, tests and documentation examples belong to the ordinary package workflow, not an optional framework you must choose first.

With these tools in place, you're ready to experiment independently. In the next episode, we'll introduce goroutines, and see what changes when a Go program has more than one activity in progress.
