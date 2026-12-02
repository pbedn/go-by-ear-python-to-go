{
  "title": "Why Are Packages the Main Unit of Go Design?",
  "weight": 14,
  "module": 3,
  "slug": "14-why-are-packages-the-main-unit-of-go-design",
  "duration": "13:28",
  "duration_label": "13 minutes, 28 seconds"
}

**Track A · Module 3 — Behavior Without Classes**  
**Prerequisites:** episodes 03, 05–06, 09–13.  
**Learning promise:** Design a coherent package API whose implementation can evolve independently of its callers.  
**Target:** 10–15 minutes at a natural conversational pace.

## Learning objectives

- Explain the distinction between files, packages and modules.
- Predict which declarations can be accessed across package boundaries.
- Choose names that make sense when qualified by the package name.
- Diagnose direct and indirect import cycles and identify appropriate remedies.
- Separate exported operations and documented behavior from implementation details.

## Technical teaching notes

### 1. Scope and organization

**Language guarantee:** Package-level constants, types, variables and functions (excluding special cases such as `init`) have package scope. Imports bind package names in the importing file's file block, not the package block. Local scopes still apply. Files of the same package need not import one another.

**Toolchain convention:** In ordinary module-based projects, a directory contains a package's buildable source files. Build constraints select applicable files; external test packages (`foo_test`) are a notable testing exception. A module is a collection of packages versioned together, with its root identified by a `go.mod` file. A repository can contain more than one module. The package declaration determines the default qualifier used by importers; the import path locates the package. They need not have identical final components. An explicit import alias resolves naming conflicts.

**Python contrast:** A Python module has its own namespace, and a Python package is a module with submodule search locations. Regular packages commonly use `__init__.py`; namespace packages need not. Python's module is closer to a namespace-bearing unit than a Go module is. Python supports deliberate public API design without Go's visibility rules.

### 2. Export and encapsulation

**Language guarantee:** An identifier is exported if its first character is a Unicode uppercase letter (category Lu) and it is declared in the package block, or is a field or method name. An uppercase local variable is not exported. The visibility rule applies across packages, not across files or individual struct types. An ordinary cross-package selector cannot access an unexported member by name.

**Nuance:** An unexported type can still be returned by an exported function; callers can use its values through inference and access exported methods. Export rules are not a security sandbox. Reflection and unsafe operations have their own rules. Unexported fields do not guarantee immutability: an exported method could return a slice aliasing private storage, for example (recall episode 07).

**Python contrast:** A leading underscore conventionally marks non-public names. `__all__` determines wildcard-import exposure rather than preventing explicit imports. Class name mangling addresses accidental collisions, not general access control.

**Design judgment:** Export operations rather than unnecessary mutable representation. Document zero-value behavior, valid inputs, errors, ownership of mutable results, and concurrency guarantees when relevant. An exported identifier may be experimental or internal to a larger project; export alone is not a permanent compatibility promise.

### 3. Naming at the call site

**Common pattern:** Use concise, meaningful package names, usually lowercase single words. Evaluate names in qualified form: `strings.Contains`, `invoice.New`, `http.Client`. `New` is an ordinary function, not a language feature. When multiple types or construction operations exist, a more specific name may be clearer. Avoid both redundant names and vague catch-all packages; these are guidelines, not compiler restrictions. Keep a coherent shared utility package when it has a real responsibility.

### 4. Dependency direction

**Language guarantee:** A package may not import itself, directly or indirectly. Imports are top-level declarations. Initialization respects dependencies; imported packages are initialized before importing packages. A blank import still establishes a dependency. Python's import machinery instead caches a module before executing its code; cycles can work, but can expose incomplete initialization. Local imports can sometimes defer the problem.

**Design judgment:** A cycle is a reason to inspect responsibility, not automatically a reason to introduce an interface. Options:

- Let the application orchestrate independent operations (generate a report, then save it).
- Define a narrow interface in the consuming package when a component genuinely needs external behavior. The concrete implementation may depend on the consumer's types, without the consumer importing the implementation.
- Extract a genuinely shared domain concept into a small dependency.
- Merge packages if their responsibilities are inseparable. Avoid a dumping-ground `common` package.

### 5. Internal packages and public contracts

**Go command rule, not the language's capitalization rule:** Code in or below an `internal` directory is importable only from within the directory tree rooted at the parent of that `internal` directory. For example, a module at `example.com/app` may contain `internal/report`; packages within the allowed parent tree may import it, but unrelated projects may not. Exported identifiers in an internal package remain usable by permitted importers. Nested `internal` directories can impose narrower restrictions.

**Design judgment:** Start with few packages. Keep implementation details unexported; use internal packages for cooperating application components when appropriate. Maintain documented behavior as well as signatures. Avoid speculative abstraction and premature splitting.

## Runnable companion example

Create a directory with the following four files. The example deliberately uses small integer quantities and a boolean validity result to isolate package concepts. In a real API, use an informative error where callers need the reason for failure, and consider integer overflow for unbounded totals.

`go.mod`

```go
module example.com/episode14

go 1.23
```

`sales/total.go`

```go
package sales

// Total sums nonnegative quantities; ok is false for a negative input.
func Total(values []int) (total int, ok bool) {
    for _, v := range values {
        if !valid(v) {
            return 0, false
        }
        total += v
    }
    return total, true
}
```

`sales/validate.go`

```go
package sales

func valid(v int) bool { return v >= 0 }
```

`main.go`

```go
package main

import (
    "fmt"
    "example.com/episode14/sales"
)

func main() {
    fmt.Println(sales.Total([]int{2, 3}))
    fmt.Println(sales.Total([]int{-1}))
}
```

Run `go run .` from the module root. Expected output:

```text
5 true
0 false
```

The helper is callable from `total.go`, although it is declared in another file. Replace the first `sales.Total(...)` call with `sales.valid(2)` to demonstrate a compiler rejection. Restore it afterward.

### Optional exercise (5–10 minutes)

Create `dashboard/dashboard.go` with `package dashboard` and a blank import of `example.com/episode14/sales`. Create `sales/cycle.go` with `package sales` and a blank import of `example.com/episode14/dashboard`. Run `go build .`. Predict the outcome before running it.

**Expected:** import cycle rejection. Blank imports are used only to isolate the dependency rule, not as a recommended architecture.

**Solution:** Delete `sales/cycle.go`, leaving the dashboard-to-sales dependency intact. The application can coordinate the two. For a richer exercise, give dashboard a function accepting the computed total and call it from main after a successful calculation. The sales package need not know which caller presents its result.

## Official sources

Reviewed for this episode on 2026-12-01:

- [Go specification — Declarations and scope, Exported identifiers](https://go.dev/ref/spec#Exported_identifiers): visibility and declaration contexts.
- [Go specification — Import declarations](https://go.dev/ref/spec#Import_declarations): file-level imports, aliases and cycle prohibition.
- [Go specification — Package initialization](https://go.dev/ref/spec#Package_initialization): dependency ordering.
- [Go blog — Package names](https://go.dev/blog/package-names): qualification, package naming and cohesion.
- [Effective Go — Names](https://go.dev/doc/effective_go#names): naming conventions, constructor naming.
- [Organizing a Go module](https://go.dev/doc/modules/layout): package and module layouts.
- [Go command documentation](https://pkg.go.dev/cmd/go#hdr-Internal_Directories): internal directory restrictions.
- [Python tutorial — Modules](https://docs.python.org/3/tutorial/modules.html): namespaces, packages, wildcard imports.
- [Python reference — Import system](https://docs.python.org/3/reference/import.html): module cache, execution and package definitions.
- [Python reference — Simple statements](https://docs.python.org/3/reference/simple_stmts.html#the-import-statement): import semantics.

## Review and verification

**Status:** technically reviewed; audio approval pending.

Actual execution used `go version go1.23.2 linux/amd64`, the locally available toolchain, not a current release. The tested implementation was semantically identical to the formatted example above, using unnamed return values and an explicit accumulator declaration. Commands and observed results:

- `GOTOOLCHAIN=local go run .`: `5 true`, followed by `0 false`.
- `GOTOOLCHAIN=local go test ./...`: both packages compiled, no test files; this is not a unit-test pass claim.
- `GOTOOLCHAIN=local go build .` after changing the first call to `sales.valid(2)`: rejected with `name valid not exported by package sales`.
- `GOTOOLCHAIN=local go build .` with the two cycle files: rejected with `import cycle not allowed`.

The internal-directory and Unicode export nuances were reviewed against documentation, not individually executed. No performance claims are made. Python comparison was documentation-reviewed, not executed.

**Audio editorial review:** two optional, answered exercises; no visual instructions, code blocks, citations or URLs in narration; plain spoken paragraphs; balanced Python comparison; three concluding takeaways and bridge to episode 15. Approximately 2,034 words, around 14–15 minutes at 145–155 words per minute, before longer pauses. Slower delivery may exceed the target. No TTS rendering or actual listening test has been performed.

**Pronunciation:** `API` as separate letters; `__all__` as “double underscore all double underscore”; `invoice.New` as “invoice dot new”; `utils` as “yoo-tilz”; `internal` as an ordinary English word. No raw import paths in the narration.

**Packaging decision:** Technical lesson, runnable multi-file example and QA review are consolidated into this companion Markdown file to honor the requested two-file delivery; no separate source project or review file is supplied. The narration is independent. The curriculum outcome is unchanged.
