{
  "title": "Why Can You Build HTTP Services Without a Framework?",
  "weight": 30,
  "module": 7,
  "slug": "30-why-build-http-services-without-a-framework",
  "duration": "11:36",
  "duration_label": "11 minutes, 36 seconds"
}

Track B · Module 7 · Standard Library as Design Education. Target: 10–15 minutes. Suggested prerequisites: episodes 11, 13, 15, 18, 26, 27 and 29. Next: episode 31, context.Context.

## Learning promise and objectives
Understand handlers, requests, responses, middleware composition, and the usefulness of net/http (curriculum outcome).

- Explain the server–router–handler separation and structural interface satisfaction.
- Explain request inputs and the response writer's commitment and lifetime.
- Compose middleware and predict short-circuiting and ordering.
- Use standard routing and handler tests; identify when additional libraries are worthwhile.

## Technical model

**API contracts:** `http.Handler` has one method, `ServeHTTP(http.ResponseWriter, *http.Request)`. `http.HandlerFunc` adapts a function with that signature to the interface. `http.ServeMux` implements Handler; it dispatches to registered handlers. `http.Server.Handler` accepts any Handler. A nil Handler selects DefaultServeMux; prefer an explicit mux for isolation. Registration should happen before serving in the example.

Modern mux patterns (Go 1.22+, modern routing behavior enabled) can match method, host and path. `GET /items/{id}` matches GET and HEAD, and `r.PathValue("id")` retrieves the wildcard. The most specific matching pattern wins; conflicting incomparable patterns panic during registration (there is a host-specific compatibility exception). A wrong method on an otherwise matching path normally yields 405 with Allow; unknown paths yield 404. Redirects and path cleaning can affect matching. The legacy `GODEBUG=httpmuxgo121=1` setting changes routing behavior.

`Request` provides method, URL, headers, body and context. Server request bodies are closed by the server; read and validate input before writing where possible. `ResponseWriter` exposes Header, WriteHeader and Write. Set ordinary headers before the final status or first body write. First Write implicitly selects 200 if no final status was sent. Informational 1xx statuses are a special case. Once final status is committed it cannot be replaced with a new final status. A successful Write is not proof the client received the bytes. Do not use the writer after ServeHTTP returns; do not assume optional interfaces such as Flusher are present on arbitrary wrappers. `http.Error` writes a plain-text error response; it does not return from your handler. Explicitly return after it. Use a consistent custom JSON error helper if required by the API contract.

**Concurrency:** handlers can execute concurrently; do not assume requests are serialized. Local variables generally provide request-local state, but pointers captured by handlers can refer to shared objects. Synchronize shared mutable state or use a concurrency-safe dependency. A handler can perform ordinary sequential blocking operations without launching a goroutine per operation. Avoid retaining the request body or response writer for background work after return. Request context can signal cancellation; dependencies must cooperate. Episode 31 expands this.

**Common pattern:** middleware accepts an `http.Handler` and returns another. It can run before/after the next handler, replace input, add headers before delegation, or stop without calling next. `outer(inner(endpoint))` enters outer first. Timing middleware should not assume it knows the status without recording it. Writer wrappers may need to preserve optional capabilities. Prefer explicit composition to global state.

**Design judgment:** start with standard primitives for a modest service; add libraries when routing conventions, validation, authorization, OpenAPI integration or team consistency warrant it. A framework is not intrinsically slower or less idiomatic. Python also supports composable WSGI/ASGI applications and middleware, and can operate without a framework. WSGI's reference server is not production-oriented; do not confuse that with limitations of Python itself.

## Runnable demonstration
Save as `examples.go` and run `GODEBUG=httpmuxgo121=0 go run examples.go`. This exercises the handler in memory, not a live network server.

```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "42" {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(struct {
			ID int `json:"id"`
		}{42}); err != nil {
			fmt.Println("write:", err)
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Service", "inventory")
		mux.ServeHTTP(w, r)
	})
}
func main() {
	h := routes()
	for _, c := range []struct {
		method, path string
		status       int
		body         string
	}{{"GET", "/items/42", 200, "{\"id\":42}\n"}, {"GET", "/items/99", 404, "not found\n"}, {"POST", "/items/42", 405, "Method Not Allowed\n"}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		res := w.Result()
		res.Body.Close()
		if res.StatusCode != c.status || w.Body.String() != c.body || res.Header.Get("X-Service") != "inventory" {
			panic("unexpected response")
		}
		fmt.Printf("%s %s: %d\n", c.method, c.path, res.StatusCode)
	}
}
```

To serve this handler over the network, replace the demonstration's main function with the following (add `log` and `time` imports, remove `net/http/httptest`):

```go
func main() {
    srv := &http.Server{
        Addr: "127.0.0.1:8080",
        Handler: routes(),
        ReadHeaderTimeout: 5 * time.Second,
        IdleTimeout: 60 * time.Second,
    }
    log.Fatal(srv.ListenAndServe())
}
```

This illustrative startup variant was not run. It is not a production deployment recipe. Tune read/write deadlines for workload, use TLS or a trusted terminating proxy, limit request bodies (`http.MaxBytesReader`), authenticate and authorize, validate inputs, manage graceful shutdown, and add observability. Streaming workloads need special care with write deadlines. For JSON responses that must be all-or-nothing at the application level, marshal into a buffer before committing headers; network writes still can fail. The demonstrated fixed integer payload is deliberately simple; logging an encoder error after commitment cannot repair the response.

## Optional practice (5–10 minutes)
Add a middleware that requires a test token. This is a toy exercise, not a real authentication scheme. Wrap `routes()` with the following and use `httptest.NewRequest` and `NewRecorder` to verify that a missing token gives 401 and the valid token preserves the 200 response. The existing demonstration's requests lack the token, so update them or keep the original checks separate.

```go
func requireToken(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("Authorization") != "Bearer demo" {
            w.Header().Set("WWW-Authenticate", "Bearer")
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

Suggested extension: add a POST endpoint and check the distinction between method routing, JSON decoding errors and application errors. Practice snippet not executed.

## Sources and verification
- [net/http package documentation](https://pkg.go.dev/net/http): Handler, HandlerFunc, Request, ResponseWriter, ServeMux, Server, Error, MaxBytesReader.
- [Official routing enhancements article](https://go.dev/blog/routing-enhancements) and [Go 1.22 release notes](https://go.dev/doc/go1.22): method matching, wildcards, precedence and compatibility.
- [net/http/httptest](https://pkg.go.dev/net/http/httptest): recorder and synthetic requests.
- [Python wsgiref documentation](https://docs.python.org/3/library/wsgiref.html): framework-neutral WSGI interface and reference implementation limitations.
- [Go specification](https://go.dev/ref/spec#Implementing_an_interface): structural satisfaction.

Official package and routing references retrieved during research. The example was formatted and executed on the available Go 1.23.2 linux/amd64 toolchain (older than the current release; no claim of testing on current supported Go). Exact command: `GODEBUG=httpmuxgo121=0 go run /tmp/ep30.go`. Exit status 0; output:

```text
GET /items/42: 200
GET /items/99: 404
POST /items/42: 405
```

All three checks also assert body and middleware header. Not a network, load, race, security or production test.

## Review and pronunciation
- Technical: curriculum outcome covered; example checked; startup and optional practice snippets unexecuted. No performance claims.
- Audio: written for screen-free listening; exactly two optional mental exercises, answered in sequence; no code or URLs in narration. Actual rendered audio and listening feedback not checked.
- Editorial: balanced Python comparison, explicit trade-offs, three takeaways and bridge to context. Prerequisite choices are editorial rather than mandated individually by curriculum.
- Pronunciation: HTTP = H T T P; JSON = jay-son; mux rhymes with bucks; ServeHTTP = serve H T T P; middleware = middle-wear; API = A P I.
- Status: technically reviewed draft, pending human listening review and approval. Lesson and review combined here to honor the requested two-file delivery; executable code embedded for copying.
