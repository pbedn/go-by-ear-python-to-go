{
  "title": "How Are Go Programs Built, Organized, and Tested?",
  "weight": 17,
  "module": 4,
  "slug": "17-how-go-programs-are-built-organized-and-tested",
  "duration": "12:18",
  "duration_label": "12 minutes, 18 seconds"
}

Track A · Module 4 — Reliable Everyday Go · 10–15 minutes

**Learning promise:** Start, organize, run, format, build and test a small Go project using the standard toolchain, without choosing a framework first.

**Prerequisites:** Episodes 02 (formatting and conventions), 03 (static typing), 14 (packages), 15–16 (reliable everyday code).

## Objectives

- Distinguish a module, a package and an executable; explain `go mod init`, `go mod tidy`, `go.mod` and `go.sum`.
- Explain `go run` versus `go build`, including file-list versus package mode.
- Use `gofmt` or `go fmt` to standardize formatting.
- Understand `go test`, internal/external package tests, and executable documentation examples.

## Mental model and trade-offs

**Language guarantee:** A package organizes declarations; a program begins in `main.main` in package `main`. Package imports and export rules define the normal visibility boundary.

**Toolchain behavior:** A module is a collection of packages versioned together. The module path is the prefix of its package import paths. `go mod init` establishes the module, and `go mod tidy` reconciles requirements with source imports (including test imports). `go.mod` records module requirements and the minimum Go version, while `go.sum` contains hashes used for module content verification; it is not a complete dependency lockfile. A standard-library-only project need not have `go.sum`. Dependencies are selected using minimal version selection, not by automatically choosing every dependency's latest release. Downloading dependencies may require network access; private repositories may require authentication.

**Toolchain behavior:** `go run .` builds and executes the current main package. `go build .` builds it without running it and ordinarily writes an executable. Building a non-main package checks compilation without writing an ordinary executable. An explicit list of `.go` files is treated as the source set, rather than automatically including sibling files. Package mode selects eligible files, subject to build constraints and platform-specific suffixes. The build cache can reuse compilation results. `go build ./...` is useful as a compilation check across packages, but does not emit one executable per command automatically.

**Implementation/deployment detail:** Typical pure-Go command-line programs can be distributed as native executables without an installed Go compiler. OS/architecture compatibility, native dependencies (e.g. cgo), data files and services still matter. Do not equate Go compilation with guaranteed static linking or zero deployment dependencies.

**Common pattern:** Run `gofmt -w` on source files or `go fmt ./...` for packages. `gofmt` without `-w` writes formatted source to stdout; `gofmt -l` lists files that would change. Formatting does not verify semantics. Shared conventions reduce formatting decisions but do not replace thoughtful API design.

**Toolchain behavior:** `go test` builds and runs test binaries for selected packages. `go test ./...` uses the recursive package pattern (not arbitrary files or nested modules). `_test.go` files are excluded from normal builds. A test function takes `*testing.T`, returns nothing, and is named `TestXxx` where Xxx does not start with a lowercase letter. An internal test uses the package name; an external test uses the package name with `_test` appended and exercises exported behavior through normal imports. Package-list mode can cache successful test results; `-count=1` disables test-result caching. Default `go test` also runs a subset of vet checks. Passing tests do not establish complete correctness.

**Toolchain behavior:** A properly named `Example` function in a test file can be associated with an exported identifier for documentation. An `Output:` comment specifies expected stdout; an empty output expectation is valid. Without `Output:` or `Unordered output:`, the example is compiled but not executed by the test runner. Documentation examples should be stable and easy to understand.

**Design judgment:** Start with standard tooling and only add build scripts, assertion libraries, or frameworks when project needs justify them. Python has mature equivalents: virtual environments, project managers, formatters, unittest, pytest and doctest. Go's distinctive benefit is the common package-oriented workflow, not an absence of good Python tooling. Go modules select build dependencies; Python virtual environments isolate installed packages for a Python interpreter. They solve related but different problems.

## Runnable companion project

A small text normalizer separates reusable transformation from terminal output. This is intentionally a fixed-input demonstration, not a fully featured CLI. Create an empty directory, run `go mod init example.com/lineclean`, then add the following four files. The example module path is for local practice, not a published dependency.

### `main.go`

```go
package main

import (
	"example.com/lineclean/normalize"
	"fmt"
)

func main() { fmt.Println(normalize.Clean("  hello   Go  ")) }
```

### `normalize/clean.go`

```go
package normalize

import "strings"

// Clean trims whitespace and joins whitespace-separated fields with one space.
func Clean(s string) string { return strings.Join(strings.Fields(s), " ") }
```

### `normalize/clean_test.go`

```go
package normalize

import "testing"

func TestClean(t *testing.T) {
	if got := Clean(" \t\n "); got != "" {
		t.Errorf("Clean returned %q; want empty string", got)
	}
}
```

### `normalize/example_test.go`

```go
package normalize_test

import (
	"example.com/lineclean/normalize"
	"fmt"
)

func ExampleClean() {
	fmt.Println(normalize.Clean("  hello   Go  "))
	// Output: hello Go
}
```

## Commands to try

```sh
go mod tidy
go fmt ./...
go run .
go build -o lineclean .
./lineclean
go test -count=1 -v ./...
go doc ./normalize Clean
```

On Windows, use `go build -o lineclean.exe .` and run `./lineclean.exe` in PowerShell. The example requires only the standard library. The output of both application runs should be `hello Go`.

## Optional practice (5–10 minutes)

Add a test for input containing a tab and newline between words. Predict the result before executing tests. Then temporarily change the expected output comment of `ExampleClean` to `hello  Go` (two spaces). Run the tests and explain the failure. Restore the original comment and rerun. Finally split the main package into two source files, moving the printing operation into a helper called by main. Compare `go run main.go` and `go run .`.

Suggested solution for the added test:

```go
func TestCleanMixedWhitespace(t *testing.T) {
    if got := Clean("hello\t\nGo"); got != "hello Go" {
        t.Errorf("got %q; want %q", got, "hello Go")
    }
}
```

Expected: the added test passes; the changed documentation example fails because stdout differs; the single-file invocation fails if main references the helper in the omitted file. The package invocation succeeds. These extensions are suggested practice, not executed verification.

## Official sources

Checked 2026-12-01. References are kept out of the narration.

- [Go module creation tutorial](https://go.dev/doc/tutorial/create-module) — module initialization and project organization.
- [Go command reference](https://pkg.go.dev/cmd/go) — module commands, run/build, package patterns and testing/caching.
- [Go test tutorial](https://go.dev/doc/tutorial/add-a-test) — package-level test functions.
- [testing package](https://pkg.go.dev/testing) — test signatures and example output semantics.
- [Testable Examples in Go](https://go.dev/blog/examples) — association of examples with documented APIs.
- [gofmt reference](https://pkg.go.dev/cmd/gofmt) — formatting flags and behavior.
- [Python venv](https://docs.python.org/3/library/venv.html) — isolated installed packages.
- [Python unittest](https://docs.python.org/3/library/unittest.html) — standard testing framework and relationship to doctest.

## Review and verification

**Technical status:** Reviewed against the official sources above. Executed the four-file project with Go **1.23.2, linux/amd64**, the available local toolchain (older than current supported releases; no claim of testing on a current Go release).

Actual commands executed in a fresh module:

```sh
go mod init example.com/lineclean
gofmt -w main.go normalize/*.go
go mod tidy
go run .
go build -o /tmp/ep17-lineclean .
/tmp/ep17-lineclean
go test -count=1 -v ./...
go doc ./normalize Clean
```

Observed results: both program invocations printed `hello Go`; `TestClean` and `ExampleClean` passed. The main package reported no test files. `go doc` displayed the exported function and its documentation comment. No external dependencies were required. No cross-platform build or practice extension was executed.

**Audio/editorial QA:** Two optional exercises are answered within the spoken script. No code fences, links, citations, or screen instructions appear there. Recap contains three takeaways and connects to Episode 18. The script compares Python and Go without claiming that Python lacks integrated project tools. Pronunciation notes: `gofmt` is rendered as “Go formatter” or “go format”; `go.mod` as “go dot mod”; `go.sum` as “go dot sum”; `./...` as “dot slash three dots.” The commands and exact spellings remain here. Actual TTS rendering, pronunciation playback, listener testing and pilot feedback review have not been performed. Status: technically reviewed; audio approval pending.
