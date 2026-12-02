{
  "title": "Why Does Go Code Look So Similar Across Projects?",
  "weight": 2,
  "module": 1,
  "slug": "02-go-code-look-similar",
  "duration": "12:09",
  "duration_label": "12 minutes, 9 seconds"
}

- **Track / module:** Core / Go's Design Philosophy
- **Target audio duration:** 10–15 minutes
- **Prerequisite:** Episode 01, *Why Does Go Exist?*
- **Guiding question:** Why does Go encourage a small set of conventions and ordinary-looking code?
- **Curriculum outcome:** Explain idiomatic Go, `gofmt`, deliberate language constraints, and why clever abstractions often lose to straightforward code.

**Learning promise:** You will be able to recognize why familiar Go code looks deliberately unremarkable—and decide when to prefer ordinary code over an abstraction.

## Learning objectives

1. Distinguish a **Go idiom** (a useful community convention) from a **language rule** (enforced by compiler/specification) and a **formatting rule** (implemented by `gofmt`).
2. Explain what `gofmt` does and *does not* standardize.
3. Identify how Go's limited set of syntax and features reduces some choices, without claiming every Go program is structured identically.
4. Evaluate a small helper or framework by its actual benefit to callers, rather than by code brevity alone.
5. Compare Python's expressive choices and Go's explicit conventions fairly.

## Central mental-model correction

**Unhelpful Python-to-Go assumption:** “Good Go should reproduce the elegant Python expression using helpers, fluent chaining, or metaprogramming.”

**Better mental model:** Start from readable operations and explicit control flow. Extract an abstraction when it makes *this domain* or *multiple real callers* clearer—not merely because it removes several lines. Go supports abstraction (functions, interfaces, methods, generics, reflection), but idiomatic use is often selective.

## Technical notes, by claim type

### Language guarantees and constraints

- Go's grammar defines a smaller set of forms than languages that support operator or method overloading; Go does **not** support user-defined operator overloading or ordinary method overloading. This is a language-design choice, not proof that code is always simpler. [Go FAQ](https://go.dev/doc/faq)
- Go's syntax requires a particular placement of opening braces in many constructions, owing in part to automatic semicolon insertion. Thus, not *all* stylistic differences can be achieved in valid Go source. [Go FAQ](https://go.dev/doc/faq), [Go specification](https://go.dev/ref/spec)
- The compiler checks such things as unused imports and declared-but-unused local variables. A call's return value *can* be discarded in some contexts; therefore **do not** claim Go forces all errors to be handled. [Go specification](https://go.dev/ref/spec)

### Standard tool behavior

- `gofmt` produces a canonical formatting style for valid Go source, adjusting layout, whitespace, and some formatting of comments. `gofmt -w file.go` writes changes to the file. `go fmt ./...` invokes formatting for packages. [Effective Go](https://go.dev/doc/effective_go), [gofmt blog](https://go.dev/blog/gofmt)
- `gofmt` **does not** choose the best algorithm, design packages, rename everything idiomatically, or decide whether an interface should exist. `go vet` and linters have different roles; even they cannot settle architectural judgment.
- `gofmt` is not a syntax validator that turns arbitrary invalid Go into valid code; it operates on parseable input.

### Common conventions and trade-offs

- **Idiom** means a pattern that Go programmers generally find clear and maintainable, such as ordinary `for` loops, short local variable names in small scopes, and small interfaces defined as needed. Conventions are context-dependent and can evolve.
- A direct loop is often easier to maintain than a one-off generic map/filter pipeline. But a transformation function becomes worthwhile when it names a domain concept, is independently testable, or serves genuine repeated uses.
- Go's conventional style can lower orientation costs when switching repositories. It cannot eliminate differences in package layout, naming quality, dependencies, concurrency architecture, or engineering skill.
- Python is not formatting anarchy: PEP 8, Black, Ruff, type checkers, and team standards also create consistency. Python's higher-level iteration and comprehensions can be elegant and very readable for their intended audience. More expression choices provide flexibility but also more choices to coordinate.
- Go includes generics (since Go 1.18), reflection and third-party libraries. “Go forbids abstraction” is false. A more accurate maxim is “make abstraction earn its cost.”
- **Judgment, not guarantee:** preference for boring, obvious code often reduces review friction; no performance, readability, or maintainability outcome is automatic.

## Example: simple normalization

See [`examples.go`](examples.go), designed as an optional companion, not something to read during the audio.

```go
func normalizeNames(names []string) []string {
    result := make([]string, 0, len(names))
    for _, name := range names {
        name = strings.TrimSpace(name)
        if name == "" {
            continue
        }
        result = append(result, strings.ToLower(name))
    }
    return result
}
```

This is intentionally unremarkable: a named function, a loop, one clear skip condition, and a result slice. It is **not** the only idiomatic implementation. A helper could improve it if the transformation is reused or gains meaningful domain semantics. Also, allocating a result and applying several operations have costs; this example makes no benchmarking claim.

Example expected output:

```text
[ada grace]
```

## Listening exercises (with answers)

1. **Prediction:** Two valid Go files differ only in tabs and line breaks. After running `gofmt`, should those differences remain? **Answer:** Usually not for formatting choices controlled by `gofmt`; semantic choices such as variable names and structure remain. The question intentionally excludes comments or alternative valid constructions, which can preserve meaningful differences.
2. **Application:** A file-processing service needs one routine that trims incoming names and skips blanks. Should we design a configurable generic processing pipeline first? **Answer:** Usually start with a simple function and loop; revisit the abstraction if distinct real use cases make it valuable. Consider team expectations and existing library APIs, not a universal ban on pipelines.

## Optional hands-on exercise (5–15 minutes)

1. Run `go run examples.go` and confirm the output.
2. Change indentation and alignment, then run `gofmt -w examples.go`; inspect what changed and what did not.
3. Add a second real requirement: preserve original capitalization for names beginning with `Dr.`. Decide whether the cleanest change is a local condition, a named helper, or a larger reusable abstraction. Explain *why* before coding.
4. Optional: Run `go vet examples.go`; note that a clean result is not a proof of correct design.

**Suggested solution:** Add one clear condition inside the loop for the exceptional case; extract a named helper only if it makes the rules clearer or they are reused. The desired output and interpretation of `Dr.` should be specified before implementation.

## References and verification

- [Effective Go — Introduction / Formatting](https://go.dev/doc/effective_go) (official guide; acknowledges it is old and does not cover all newer language features).
- [Go Blog — go fmt your code](https://go.dev/blog/gofmt) (official tool rationale).
- [Go FAQ — language design and semicolon/brace rules](https://go.dev/doc/faq).
- [Go language specification](https://go.dev/ref/spec).
- [Python `typing` documentation](https://docs.python.org/3/library/typing.html) (Python annotations do not automatically enforce types at runtime; only incidental comparison here).
- [PEP 8](https://peps.python.org/pep-0008/) (Python style guidance).

**Verification environment:** See `review.md` for the exact local Go toolchain and executed commands. These sources support claims about tooling and language design; “simpler code is usually better” is an editorial heuristic, not a formal guarantee.

## Key terms / pronunciation

- **idiomatic** — “id-ee-oh-MAT-ik,” a community-recognized natural way to use a language.
- **gofmt** — say “go format,” not the letters one by one.
- **abstraction** — a named way of hiding details or expressing a reusable pattern; neither automatically good nor bad.
- **boilerplate** — repeated structural code; sometimes valuable for clarity, sometimes needless.
