{
  "title": "Why Doesn't Go Use Exceptions for Ordinary Errors?",
  "weight": 4,
  "module": 1,
  "slug": "04-errors-as-values",
  "duration": "13:33",
  "duration_label": "13 minutes, 33 seconds"
}

- **Course:** Go by Ear — Track A, Module 1: Go's Design Philosophy
- **Duration:** approximately 14–15 minutes at 145–155 spoken words/minute (2,138 words; timing not validated with audio)
- **Prerequisites:** Episodes 01–03; familiarity with Python `try`/`except`, function returns, and type hints
- **Learning promise:** Understand why Go makes ordinary failure a returned value, how to propagate that failure deliberately, and when panic belongs in a different category.

## Learning objectives

1. Explain why an ordinary Go function commonly returns `(result, error)` and what `nil` means in this contract.
2. Distinguish **handling**, **returning**, and **wrapping** a failure across function boundaries.
3. Explain that returned errors do not automatically propagate and may be ignored by a caller.
4. Distinguish expected errors from panics, without incorrectly treating either mechanism as a literal equivalent of Python exceptions.
5. Evaluate trade-offs with Python's exception handling, including tracebacks, concise success paths, and precise catch boundaries.

## Core mental model

**Python intuition:** Ordinary Python API failures often raise exceptions, and uncaught exceptions automatically move toward callers until handled. `try`/`except` can surround several operations. This is a common convention, not a requirement of Python programming.

**Go model:** A function commonly returns a useful result **and** an `error` interface value. `nil` means no error was reported. A non-nil error is just a returned value: callers decide how to handle or propagate it. A signature exposes the error-return channel but does not force the caller to inspect it.

```go
func parsePort(text string) (int, error) {
    n, err := strconv.Atoi(text)
    if err != nil {
        return 0, fmt.Errorf("parse port %q: %w", text, err)
    }
    if n < 1 || n > 65535 {
        return 0, fmt.Errorf("port %d outside valid range", n)
    }
    return n, nil
}
```

On the error path, `0` is the ordinary zero value for `int`, **not** a successful port; the caller must consult `err`.

```go
port, err := parsePort("8080")
if err != nil {
    // Handle locally, or return an error to a higher layer.
    return err // valid here only in an enclosing function returning error
}
fmt.Println(port)
```

## Mechanics and technical distinctions

| Category | Claim | Notes |
| --- | --- | --- |
| **Language guarantee** | Functions can return multiple results. | Errors are not a special return slot; `(T, error)` is a convention. |
| **Language guarantee** | The predeclared `error` interface has an `Error() string` method. | Concrete types satisfying the method set can be errors. |
| **Language guarantee** | `nil` is a predeclared identifier for the zero value of specified types, including interface types. | Non-nil error means the error interface has a value; a typed-nil implementation can make this surprising (Episode 09 / 22). |
| **Language guarantee** | An error return does not unwind the stack or force the caller to handle it. | A caller can discard a result using `_`; compiler does not enforce error handling. |
| **Common pattern** | Check `err != nil` and return early. | Keeps the normal operation at the left margin. |
| **Common pattern** | Add context with `fmt.Errorf("operation: %w", err)`. | `%w` preserves access to the cause; `errors.Is` and `errors.As` can inspect wrapped errors. |
| **Common pattern** | Prefer returning errors for anticipated failures. | Panic for genuine exceptional/unrecoverable program conditions or broken invariants; some packages use panic internally and recover. |
| **Language guarantee** | `panic` starts unwinding of the current goroutine, executing deferred calls; `recover` has constrained use from a deferred function. | An unrecovered panic terminates the program; it does **not** behave exactly like ordinary Python exception handling. |
| **API-specific** | A non-nil error means other returned results are unusable. | **Not a universal guarantee.** Some APIs allow useful partial data (e.g., `io.Reader`). Read the contract. |
| **Design judgment** | The boundary with enough context should decide whether to retry, skip, or report. | Keeps low-level libraries from defining application policy. |

### Python comparison: what is gained and lost

Python's exception propagation often makes a sequence of operations compact; detailed tracebacks help diagnostics. Python supports exception chaining (`raise ... from ...`), custom types, and targeted `except` clauses. Go instead places error branches at call sites, which can make decisions and contracts more visible but introduces repeated checks. Go ordinary errors **do not inherently include stack traces**; wrap with useful context. Neither language guarantees thoughtful handling.

### Panic is not the ordinary alternative

- `os.ReadFile` failing due to a missing file: normal `error` return.
- `strconv.Atoi` with malformed input: normal `error` return.
- Bounds violation in a slice access: runtime panic.
- Public API accepting an invalid filename: generally **return an error**, not `panic`.
- Python's raised exceptions handle a broad range of normal operating failures, whereas Go conventionally reserves panic for a narrower set of conditions.

### Counterintuitive cases

1. Ignoring `err` does not automatically produce a panic or propagate it.
2. A call can return **some useful data and an error simultaneously**; `io.Reader` documentation defines how `n > 0` interacts with an error and EOF. For `strings.Reader`, a short read may return data with nil error, and EOF on the next read.
3. Wrapping low-level errors with `%w` makes underlying identities visible to callers and can become part of the public API. Use `%v` or translate to a package-specific error if you do not want to expose the cause's identity.
4. Errors are interfaces; a typed nil pointer stored inside an error interface is **not necessarily** a nil interface. Save detailed treatment for later episodes.

## Optional after-listening exercise (5–15 minutes)

Write `readOptionalConfig(path string) (string, error)` with these behaviors:

- When the file exists, return trimmed contents and nil error.
- When it is missing, return the string `"defaults"` and nil error.
- For any other read failure, return an error with context.

**Hint:** `os.ReadFile`, `errors.Is(err, os.ErrNotExist)`, `strings.TrimSpace`, and `fmt.Errorf("read optional config: %w", err)`.

**Suggested solution:**

```go
func readOptionalConfig(path string) (string, error) {
    data, err := os.ReadFile(path)
    if errors.Is(err, os.ErrNotExist) {
        return "defaults", nil
    }
    if err != nil {
        return "", fmt.Errorf("read optional config: %w", err)
    }
    return strings.TrimSpace(string(data)), nil
}
```

Try a missing path and a temporary file with whitespace around its contents. Avoid designing a test that depends on operating-system-specific permission behavior.

## Exact runnable companion

`examples.go` runs standalone using the standard library:

```sh
go run examples.go
```

It demonstrates success, an invalid argument, wrapping plus `errors.Is` for missing files, and EOF behavior. It uses no external dependencies. Full program in the adjacent file.

## Sources and verification

Official Go sources:

1. [Error handling and Go](https://go.dev/blog/error-handling-and-go) — errors as values, idiomatic checking, meaningful error messages.
2. [Effective Go: Errors and Panic](https://go.dev/doc/effective_go) — return errors, early returns, panic/recover guidance.
3. [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) — `%w`, `errors.Is`, `errors.As`, API commitments of wrapping.
4. [Go language specification](https://go.dev/ref/spec) — `error`, `nil`, function results, panic and recovery.
5. [`io.Reader` documentation](https://pkg.go.dev/io#Reader) — partial reads and non-nil errors.
6. [`errors` package](https://pkg.go.dev/errors) — error matching and wrapping contracts.

Official Python sources:

7. [Python: Errors and Exceptions](https://docs.python.org/3/tutorial/errors.html) — exceptions, handling and chained exceptions.

**Executed locally:** Go `go1.23.2 linux/amd64` via `go run examples.go`. This verifies demonstrated behavior on that version; official documentation is the basis for general language claims. No TTS audio has been generated or listened to.

## Pronunciation notes

- `nil`: “nill” (rhymes with hill).
- `panic`: ordinary English “PAN-ik”.
- `error`: ordinary English “AIR-er”.
- `Go`: “goh”.
- `EOF`: in audio, say “end of file”; avoid speaking each letter repeatedly.
- `errors.Is` and `errors.As`: spoken as “error matching” or “error type inspection” where naming the identifiers is unnecessary.

## Connection ahead

Episode 15 expands handling vs. propagation into structured wrapping, sentinels, typed errors, and the boundary between logging and returning.
