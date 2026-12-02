{
  "title": "How Do You Read the Go Standard Library Source?",
  "weight": 42,
  "module": 10,
  "slug": "42-how-do-you-read-the-go-standard-library-source",
  "duration": "11:49",
  "duration_label": "11 minutes, 49 seconds"
}

**Course:** Go by Ear · Module 10 — From Python Expert to Go Engineer  
**Target:** 10–15 minutes; 2,139 spoken words, approximately 14–15 minutes at 150–160 words/minute including brief reflective beats. A slower reading may exceed 15 minutes.  
**Prerequisites (editorial selection):** packages, strings and slicing, multiple returns, and Go testing; Episode 41 as contextual lead-in.  
**Curriculum outcome:** Trace an API from documentation through source and tests; recognize why implementation details can change.

## Learning objectives

- Locate documentation and source for an installed Go standard library package.
- Trace an exported function through a private helper and explain its behavior.
- Interpret table-driven tests and identify edge cases.
- Separate documented semantics from implementation, observed behavior, and performance assumptions.

## Technical teaching notes

Python provides useful introspection through `inspect`, but `inspect.getsource` cannot retrieve Python source for built-in C functions. Source exploration is useful in both languages; the Go toolchain makes much standard-library Go source readily accessible. Python's `str.partition` is an analogous API, not an identical operation.

### 1. Start with the contract

```go
func Cut(s, sep string) (before, after string, found bool)
```

`strings.Cut` (introduced in Go 1.18) splits at the first matching separator, excludes that separator from both returned strings, and reports presence separately. No match returns the original input, an empty string, and false. This is documented API behavior. The Boolean distinguishes an absent separator from a present separator followed by an empty value. Compare with `str.partition`, which returns the separator itself as its middle tuple element and raises `ValueError` for an empty separator.

| Input | Separator | Before | After | Found |
|---|---|---|---|---|
| `mode=` | `=` | `mode` | empty | true |
| `mode` | `=` | `mode` | empty | false |
| `url=a=b` | `=` | `url` | `a=b` | true |
| `mode` | empty | empty | `mode` | true |
| empty | empty | empty | empty | true |
| `żółć=tak` | `=` | `żółć` | `tak` | true |

### 2. Trace the implementation

```sh
go version
go env GOROOT
go doc strings.Cut
go doc -src strings.Cut
go list -f '{{.Dir}}' strings
```

The last command prints the selected package directory. The standard library normally resides under the selected toolchain's `GOROOT/src`. The commands are platform independent; use your shell's quoting conventions. Go doc's source flag displays the public function but does not recursively expand helpers.

Source path in the official browser and installed Go 1.23.2:

1. `src/strings/strings.go`: exported `Cut` delegates to `stringslite.Cut`.
2. `src/internal/stringslite/strings.go`: helper calls `Index`, checks for a nonnegative byte offset, and returns substrings around the separator or the no-match result.
3. `Index` handles an empty separator by returning zero; other cases use different search paths. Stop here for parsing semantics; deeper optimization investigation is a different task.

**Implementation detail:** the delegation, package organization, algorithm, and allocation behavior are not frozen by the API. Internal package import restrictions prevent unrelated application packages from importing these standard-library internals in normal Go builds. Separating foundational operations can help control dependencies; the explanation is architectural interpretation, not a claim about a specific historical design decision.

**Language guarantee:** Go strings are immutable byte sequences; slicing strings uses byte offsets. The byte offset returned by the search and byte length of the separator are compatible. Do not equate byte offsets with Unicode character positions.

**Compatibility:** Go 1 compatibility protects public language and library use subject to the documented exceptions, including security fixes, specification errors, and unspecified behavior. The policy does not promise a fixed search algorithm or fixed performance. Tests can clarify intended behavior, but private test expectations are not necessarily public API obligations.

### 3. Read the tests

Open `src/strings/strings_test.go` and locate `cutTests` and `TestCut`. The official test table covers beginning, middle, end, whole input, missing separators, empty separator, and empty input. Each case checks all three results. The empty-separator behavior is explicitly covered by the tests and consistent with the search semantics; it is not separately spelled out in the short public Cut description.

```sh
go test -count=1 -run '^TestCut$' -v strings
```

The anchors select the exact test name; `-count=1` disables test-result caching. The actual run here used the locally installed toolchain, not the online source browser's revision.

### 4. Optional hands-on challenge (5–10 minutes)

Write a helper for a configuration parser that rejects empty separators and reports missing separators as errors while accepting empty values. Predict results before running your test. Suggested solution:

```go
package config

import (
    "errors"
    "strings"
)

func parse(s, sep string) (string, string, error) {
    if sep == "" {
        return "", "", errors.New("empty separator")
    }
    key, value, found := strings.Cut(s, sep)
    if !found {
        return "", "", errors.New("missing separator")
    }
    return key, value, nil
}
```

Expected: `parse("mode=", "=")` succeeds with an empty value; `parse("mode", "=")` and `parse("mode", "")` return errors; `parse("url=a=b", "=")` preserves `a=b`. Empty keys are deliberately accepted; a real configuration format may impose further rules. This suggested helper has not been separately executed.

**Design judgment:** prefer the public operation and validate domain-specific preconditions outside it. Copy private code only for a demonstrated need, after considering maintenance and compatibility. Use benchmarks rather than inferring a universal zero-allocation guarantee from a substring operation.

## Sources and verification

Official documentation and source inspected on 2026-12-01:

- [strings.Cut documentation and examples](https://pkg.go.dev/strings#Cut)
- [Public strings source](https://go.dev/src/strings/strings.go)
- [Internal stringslite source](https://go.dev/src/internal/stringslite/strings.go)
- [Standard-library strings tests](https://go.dev/src/strings/strings_test.go)
- [Go 1 compatibility policy](https://go.dev/doc/go1compat)
- [Go command documentation](https://pkg.go.dev/cmd/go)
- [Python str.partition](https://docs.python.org/3/library/stdtypes.html#str.partition)
- [Python inspect.getsource](https://docs.python.org/3/library/inspect.html#inspect.getsource)
- [Go 1.23.2 tagged strings source](https://github.com/golang/go/blob/go1.23.2/src/strings/strings.go) — reference for matching the local toolchain; local copy inspected.

### Execution record

Local toolchain: `go version go1.23.2 linux/amd64`. This is an older installed toolchain, not a claim that it is currently supported or latest. Online public wrapper, helper and tests were checked separately. Both actual Go test runs passed:

```text
$ go test -count=1 -run '^TestCut$' -v strings
=== RUN   TestCut
--- PASS: TestCut (0.00s)
PASS
ok  strings  0.044s

$ go test -count=1 -v examples_test.go
=== RUN   TestConfigurationCut
--- PASS: TestConfigurationCut (0.00s)
PASS
ok  command-line-arguments  0.001s
```

The second command was actually invoked with the absolute path to the companion file; the relative command is equivalent when in its directory. Companion covers six cases. No benchmarks or cross-platform tests were performed. The source-navigation commands above are instructional; not every command was separately run.

## Review and production notes

- Technical: checked documentation, public wrapper, internal helper, and existing tests; compiled and executed focused tests. No claim of universal performance or stable internal layout.
- Audio: plain speech-only paragraphs; two optional prediction/application questions with immediate explanations; three closing takeaways and bridge to Episode 43 (small, stable libraries).
- Pronunciation: `Cut` as the English verb; `stringslite` as “strings lite”; CPython as “C Python”; Boolean as “BOO-lee-un”; GOROOT as “Go root” when used orally; API as individual letters.
- Status: technically reviewed draft; no TTS rendering, timed listening session, or audio approval. The estimated duration depends on voice speed. The two requested Markdown deliverables consolidate lesson and review material into these notes; a separate runnable test file accompanies them.
