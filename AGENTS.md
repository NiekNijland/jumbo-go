# AGENTS.md

Unofficial, anonymous, read-only Go client for the GraphQL endpoint behind `jumbo.com`, for personal, low-volume use (Jumbo's terms restrict automated access; the README and docs open with that notice and it must stay there). Package `jumbo`, fakes in `jumbotest`. It is the Go member of three packages (PHP, Go, Rust) that share one behaviour; the shared Jumbo spec (`docs/jumbo-spec.md` of the spec repository, including its Clarifications section) binds all three and the PHP package is the behavioural reference. No login, no writes, no basket/list/checkout, no mobile app API, no introspection, no arbitrary URL fetch.

- Run `scripts/check.sh` (`FULL=1` adds the coverage floor of 85%). It must exit 0 with zero findings.
- Lints are strict (see `.golangci.yml`, from the go-strong baseline). Do not lower the configuration; use `//nolint:name // specific reason` sparingly.
- Every request goes through the unexported `exchanger` in `exchange.go`, which owns spacing, retries, status mapping, GraphQL error mapping and challenge detection. Never bypass it. Time only goes through `Clock`; never call `time.Sleep` in library code.
- The query documents in `documents.go` are byte-identical to `docs/jumbo-graphql-documents.md` of the spec repository and pinned by SHA-256 in `documents_test.go`. Never reformat them; values travel as variables, in the documented order, and nothing is ever interpolated into a document.
- Default `User-Agent` is `jumbo-go/0.1.0 (read-only)` with no URL (the edge resets user agents that contain one). `New` refuses browser-like user agents and client names that start with `jumbo_`. Keep `String` and `GoString` of `Client`, `Config`, `Request`, `Response`, `Header`, `HTTPTransport` and `SearchOptions` free of bodies, headers and pointers.
- Do not work around blocks: a 403 or a challenge is `access_denied` and is never retried.
- Goldens in `golden/` are canonical JSON and are byte-diffed against the other ports. Change them only for an intended behaviour change (`JUMBO_UPDATE_GOLDEN=1 go test -run Golden .`). Fixtures in `testdata/` are real anonymous captures: never edit or re-record them.
- Numbers that Jumbo writes as decimals keep their upstream literal (`Number`); prices are integer cents.
- Error messages are fixed strings from the spec and never contain response bodies, headers, upstream error messages or stack traces. Do not chain transport errors, only context errors.
- Offline tests only: no default test may call the network. Live tests are behind the `live` build tag and `JUMBO_LIVE_TESTS=1`, anonymous and read-only; stop on any block or connection reset.
- No comments beyond doc comments, no em-dashes. Do not name other projects or sites as a source or credit in code or docs.
