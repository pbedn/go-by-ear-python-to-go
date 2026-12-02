{
  "title": "How Does JSON Reveal Go's Type Philosophy?",
  "weight": 29,
  "module": 7,
  "slug": "29-how-json-reveals-gos-type-philosophy",
  "duration": "10:53",
  "duration_label": "10 minutes, 53 seconds"
}

Track B · Module 7 · Standard Library as Design Education

**Learning promise:** Turn external JSON into a useful typed boundary without mistaking decoding for validation.

**Curriculum outcome:** Explain structs, tags, optional fields, decoding, and schema boundaries versus Python dictionaries.

Suggested prerequisites: episodes 05–10 (types, zero values, pointers and structs), 15 (errors), 22 (interfaces), 26–28 (readers, streaming, bytes and text). These are editorial connections, not formal curriculum prerequisites.

## Objectives

- Decode and encode a typed struct with JSON field tags.
- Explain missing, null, and zero-value semantics, and choose a suitable optional-field representation.
- Distinguish decoding errors, schema policy and business validation.
- Choose between typed structs, dynamic maps and deferred decoding.

## Technical model

**Language guarantees:** Struct fields have declared types; zero values include false, zero, empty strings and nil pointers. Struct tags are metadata accessible through reflection; JSON-specific meaning comes from the library, not the compiler. See [Go specification: struct types](https://go.dev/ref/spec#Struct_types) and [zero values](https://go.dev/ref/spec#The_zero_value).

**Library behavior:** This lesson uses the established `encoding/json` API and its default compatibility semantics. `Unmarshal` accepts bytes and a non-nil pointer destination. `Marshal` returns bytes and an error. Tags rename fields, `json:"-"` excludes a field, and `omitempty` affects encoding only. Ordinary unexported fields are ignored. Matching can be case-insensitive; exact matches are preferred. Missing members do not overwrite existing fields. JSON null sets pointers, maps, slices and interfaces to nil; for ordinary scalar fields it has no effect and does not itself produce an error. A type mismatch may leave a partly populated destination. Discard failed decodes. See [Unmarshal](https://pkg.go.dev/encoding/json#Unmarshal) and [Marshal](https://pkg.go.dev/encoding/json#Marshal).

### Presence and encoding

For fresh destinations with an `Enabled` field:

| JSON input | `bool` | `*bool` |
|---|---|---|
| `{}` | false | nil |
| `{"enabled":null}` | false | nil |
| `{"enabled":false}` | false | pointer to false |
| `{"enabled":true}` | true | pointer to true |

A pointer is suitable when absent and null can share a meaning. If they cannot, use explicit presence tracking or a `json.RawMessage` field: in a fresh struct, absent leaves it nil, whereas null stores the bytes of `null`. Test the value and validate the raw contents before using them. See [RawMessage](https://pkg.go.dev/encoding/json#RawMessage).

With `omitempty`, false on a bool is omitted; a non-nil pointer to false is emitted. A nil pointer without this option encodes as null. Do not confuse `omitempty` with `omitzero`, a separate option on newer toolchains.

### Dynamic data and Python

Python's `json.loads` ordinarily creates dictionaries, lists, strings, integers, floats, booleans and None; membership tests preserve key presence. Dataclasses, annotations, custom hooks and validation libraries offer additional structure. Go's `map[string]any` is appropriate for genuinely unknown shapes. Values decoded into an empty interface use `float64` for numbers by default; `Decoder.UseNumber` preserves the number token as `json.Number`, which can be parsed explicitly. Typed integer fields avoid the intermediate float conversion, but still have finite range. See [Python JSON documentation](https://docs.python.org/3/library/json.html) and [UseNumber](https://pkg.go.dev/encoding/json#Decoder.UseNumber).

### Boundary policy and trade-offs

**Common pattern:** Decode into a fresh transport type, reject failures, validate required fields and domain invariants, then map to internal types if useful. Separate creation and patch types when presence semantics differ. Avoid leaking secrets by relying on deliberate response types rather than accidental serialization of internal structs.

**Design judgment:** Reject unknown fields for tightly controlled configuration or request formats where mistakes should fail visibly; tolerate them for compatible evolving external responses where appropriate. This is a contract decision, not a universal Go rule.

**Limits:** `DisallowUnknownFields` does not enforce required fields, reject duplicate keys generally, enforce exact case or validate domain constraints. The established API can process repeated members and later values may replace or merge earlier ones depending on destination. For strict protocols, specify these policies separately. For untrusted inputs, cap input size and apply appropriate resource limits; a streaming decoder is not automatically a bounded-memory parser for one enormous object. For exactly one value, check that a second decode returns `io.EOF`. See [Decoder](https://pkg.go.dev/encoding/json#Decoder) and package security considerations.

## Runnable example and verification

Save as `examples.go` and run `go run examples.go`. This demonstrates presence, round-trip encoding, strict unknown-field policy, a single-value boundary, basic domain validation and preservation of number tokens.

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type Update struct {
	Enabled *bool `json:"enabled,omitempty"`
}
type Delivery struct {
	City  string `json:"city"`
	Count int    `json:"package_count"`
}

func decode(s string) (Delivery, error) {
	var d Delivery
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return Delivery{}, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Delivery{}, fmt.Errorf("expected exactly one JSON value")
	}
	if d.City == "" || d.Count <= 0 {
		return Delivery{}, fmt.Errorf("invalid delivery")
	}
	return d, nil
}
func main() {
	for _, s := range []string{`{}`, `{"enabled":null}`, `{"enabled":false}`, `{"enabled":true}`} {
		var u Update
		if err := json.Unmarshal([]byte(s), &u); err != nil {
			panic(err)
		}
		b, err := json.Marshal(u)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s -> %s\n", s, b)
	}
	for _, s := range []string{`{"city":"Krakow","package_count":3}`, `{"city":"Krakow","package_count":"3"}`, `{"city":"Krakow"}`, `{"city":"Krakow","package_count":3,"extra":1}`, `{"city":"Krakow","package_count":3} {}`} {
		d, e := decode(s)
		fmt.Printf("%s -> %v, %v\n", s, d, e)
	}
	var a any
	dec := json.NewDecoder(strings.NewReader(`9007199254740993`))
	dec.UseNumber()
	if err := dec.Decode(&a); err != nil {
		panic(err)
	}
	fmt.Printf("%T %v\n", a, a)
}

```

Actual output (`go run /tmp/ep29.go`, Go 1.23.2 linux/amd64):

```text
{} -> {}
{"enabled":null} -> {}
{"enabled":false} -> {"enabled":false}
{"enabled":true} -> {"enabled":true}
{"city":"Krakow","package_count":3} -> {Krakow 3}, <nil>
{"city":"Krakow","package_count":"3"} -> { 0}, json: cannot unmarshal string into Go struct field Delivery.package_count of type int
{"city":"Krakow"} -> { 0}, invalid delivery
{"city":"Krakow","package_count":3,"extra":1} -> { 0}, json: unknown field "extra"
{"city":"Krakow","package_count":3} {} -> { 0}, expected exactly one JSON value
json.Number 9007199254740993
```

## Optional practice (5–10 minutes)

Extend the update model to support four states: absent (leave unchanged), null (reset to default), false, true. Reject strings and numbers. Use a fresh struct and a raw-message field.

Suggested solution (exercise snippet; not executed separately):

```go
type Patch struct {
    Enabled json.RawMessage `json:"enabled"`
}

func action(p Patch) (string, error) {
    if p.Enabled == nil { return "unchanged", nil }
    if string(p.Enabled) == "null" { return "reset", nil }
    var enabled bool
    if err := json.Unmarshal(p.Enabled, &enabled); err != nil {
        return "", err
    }
    if enabled { return "enable", nil }
    return "disable", nil
}
```

Call `action` only after a successful decode of the surrounding object. Expected cases: `{}` → unchanged; `{"enabled":null}` → reset; `{"enabled":false}` → disable; `{"enabled":true}` → enable; `{"enabled":"false"}` → error. If the enclosing JSON must be an object, reject top-level null separately. For robust standalone handling of arbitrary raw messages, trim surrounding whitespace before testing for null.

## Review and production notes

- Official Go package documentation, Go specification and Python JSON documentation consulted on 2026-12-01. The local Go 1.23.2 toolchain is older than the documentation version; executable results are verified only on that installed toolchain. The episode deliberately avoids newer JSON APIs and version-specific features.
- Narration: 2,018 words; about 13–15 minutes at 140–155 words/minute plus modest reflective pauses. Actual timing depends on delivery.
- Two optional mental exercises, answers included; no code blocks, citations or visual dependencies in narration.
- Pronunciation: JSON = JAY-sun; nil = nil; `omitempty` = omit empty; `Unmarshal` = un-marshal; `UseNumber` = use number; `any` = any.
- Three closing takeaways: typed boundary, presence semantics, validation. Connection: episode 30 (HTTP services).
- Status: technically reviewed against documentation; main example executed successfully. Listening/TTS QA and separate practice execution pending. Lesson and review combined into these technical notes to satisfy the requested two-file format.
