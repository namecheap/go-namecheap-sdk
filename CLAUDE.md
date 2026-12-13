# CLAUDE.md — go-namecheap-sdk

## Project overview

Go SDK for the Namecheap API. Module path: `github.com/namecheap/go-namecheap-sdk/v2`. Requires Go 1.26.12+.

All source code lives in `namecheap/` package. Vendored dependencies in `vendor/`.

## Prerequisites

- Go 1.26.12+
- golangci-lint
- gopls (optional — improves navigation; not required)

## Skills

Invoke these golang-skills for specific task types (via the Skill tool):

| Task type | Skill |
|---|---|
| Naming identifiers, receivers, initialisms | `golang-skills:go-naming` |
| Error handling, wrapping, sentinel errors | `golang-skills:go-error-handling` |
| General style, formatting, nesting, clarity | `golang-skills:go-style-core` |
| Writing doc comments for exported symbols | `golang-skills:go-documentation` |
| Writing or reviewing tests | `golang-skills:go-testing` |
| Linting setup or golangci-lint config | `golang-skills:go-linting` |
| Code review against community standards | `golang-skills:go-code-review` |
| Variable/struct/const declarations | `golang-skills:go-declarations` |
| Interfaces and type assertions | `golang-skills:go-interfaces` |
| Generics | `golang-skills:go-generics` |
| Package layout and import organization | `golang-skills:go-packages` |
| Optional constructor parameters | `golang-skills:go-functional-options` |
| Goroutines, channels, mutexes | `golang-skills:go-concurrency` |
| context.Context propagation | `golang-skills:go-context` |
| Conditionals, loops, switch | `golang-skills:go-control-flow` |
| Slices, maps, collections | `golang-skills:go-data-structures` |
| Defensive coding, defer, cleanup | `golang-skills:go-defensive` |
| Function signatures and return values | `golang-skills:go-functions` |
| Structured logging with slog | `golang-skills:go-logging` |
| Performance, benchmarking | `golang-skills:go-performance` |

## Verification (run in order)

```bash
make format          # go fmt ./...
make check           # go vet ./...
make lint            # golangci-lint run (16 linters enabled)
make test-unit-quiet # unit tests (only failures shown)
make test-race       # race detector
```

## Commit conventions and releases

- PR titles must follow Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`, `ci:`, `perf:`, `build:`, `revert:`) — enforced by `pr-title.yml`. PRs are squash-merged, so the title becomes the commit subject on `master`.
- Every commit needs a DCO sign-off (`git commit -s`): a `Signed-off-by: Name <email>` trailer whose name/email match the commit author — enforced by the DCO check on PRs. See CONTRIBUTING.md.
- release-please (`versioning.yml`) parses those subjects to maintain a long-lived release PR; merging it tags `vX.Y.Z`. `fix:` → patch, `feat:` → minor, `feat!:`/`BREAKING CHANGE:` → major. Full flow: RELEASE.md.
- Releasing vs non-releasing types matter: only `fix:`, `feat:`, `perf:`, `revert:` and breaking changes open or update the release PR (release-please skips it when no commit falls into a visible `changelog-sections` entry of `.release-please-config.json`; never list `docs` there). `docs:`, `chore:`, `ci:`, `test:`, `refactor:` never release. gomod Dependabot bumps use `fix(deps):` (ships to consumers), github-actions bumps use `ci(deps):` (CI-only). A change to Go doc comments that consumers read on pkg.go.dev is `fix(docs):`; repo-internal markdown is `docs:`.
- The nested `otelnamecheap` module is a second release-please package with its own release PR, `otelnamecheap/CHANGELOG.md` and `otelnamecheap/vX.Y.Z` tags. A releasing commit that touches only `otelnamecheap/` releases only it; one that touches both modules releases both. See RELEASE.md.

## General principles

- Write clean, idiomatic Go — follow Effective Go and Go Code Review Comments.
- Keep functions small, names descriptive, packages focused.
- Do not add unnecessary comments, docstrings, or type annotations to code you didn't change.
- Avoid over-engineering: no premature abstractions, no feature flags for one-time operations.
- Before writing a helper, grep the package for one that already does it (`deref[T]` in `ptr.go`, `derefStr` in `domains_dns_records.go`, `attr[T]` in `acceptance_test.go`); extend or reuse it instead of adding a sibling. PR #213 grew `derefString`, `quoteAttr`, `intAttr` and `boolAttr` next to those.

## Architecture

### Service pattern

The SDK uses a service-based architecture:

- `Client` is the entry point, created via `NewClient(*ClientOptions)`.
- Three service types embed the unexported `service` struct: `DomainsService`, `DomainsDNSService`, `DomainsNSService`.
- Services are initialized in `NewClient` via type conversion from `client.common`.

### Request/response flow

1. Service methods build a `map[string]string` body with `Command` and parameters.
2. `Client.DoXML()` sends a POST request with URL-encoded body, receives XML response.
3. Responses are decoded via `encoding/xml` into typed structs.
4. API errors (Status="ERROR") are parsed and returned as Go errors.

### Resilience (rate limiting & retries)

`namecheap/transport.go` — concurrent-safe pipeline: a `golang.org/x/time/rate` token-bucket limiter, an optional concurrency semaphore, and a context-aware exponential-backoff-with-jitter retry policy (`Client.do`). Retries on HTTP 405 and `IsRetryable` errors; a terminal failure wraps the cause as `after N attempts: <err>`. Configured via `ClientOptions.RateLimit`/`Retry`. (Replaced the removed `internal/syncretry` global-mutex loop.)

### Pointer-based optional fields

Optional API fields use pointer types. Helper constructors: `String()`, `Bool()`, `Int()`, `UInt8()`.

### Domain parsing

`ParseDomain()` wraps `publicsuffix.Parse` with regex validation. Returns SLD/TLD split needed for API calls.

### File organization

Each API method gets its own file pair: `domains_dns_get_hosts.go` + `domains_dns_get_hosts_test.go`. Service type definitions live in `domains.go`, `domains_dns.go`, `domains_ns.go`.

## Go conventions

### Error handling

- Always check and return errors — never ignore them silently.
- Default to `%w` for wrapping so callers can use `errors.Is`/`errors.As`. Use `%v` only at system boundaries where leaking internal types would be wrong.
- Place error context before `%w`: `fmt.Errorf("parse domain %q: %w", name, err)`.
- Do not log and return the same error — choose one. Logging is the caller's responsibility.

### Naming

- All identifiers use MixedCaps (exported) or mixedCaps (unexported) — never underscores except in test files for generated names.
- Receiver names are 1–2 letter abbreviations derived from the type name and must be consistent across all methods of that type (e.g., `c` for `Client`, `s` for `DomainsService`).
- No `Get` prefix on getters: use `c.Name()` not `c.GetName()`.
- Initialisms keep consistent case: `userID`, `HTTPClient`, `apiURL` — never `userId`, `HttpClient`, `apiUrl`.
- Do not shadow built-ins (`len`, `cap`, `error`, `string`, etc.).

### Documentation

- Every exported top-level name (type, function, method, constant, variable) must have a doc comment.
- Doc comments start with the name of the thing being described: `// Client is the entry point…`, `// NewClient creates…`.
- Full sentences: capitalized, ending with a period.
- Do not add doc comments to unexported symbols unless the logic is non-obvious.

### Style

- Priority order: Clarity > Simplicity > Concision > Maintainability > Consistency.
- No rigid line length, but keep lines readable; break long lines at semantic boundaries (argument lists, binary operators), not arbitrarily.
- Prefer early returns over deep nesting — guard clauses at the top of functions.
- Existing `nolint` directives (`stylecheck`, `revive`) on `ClientOptions` fields are intentional — the API field names match Namecheap's API.
- Do not add new `nolint` directives without justification.

## Testing

- Tests are co-located: `*_test.go` next to source files.
- Use `github.com/stretchr/testify/assert` for assertions (existing pattern — do not switch to `cmp.Diff`).
- Tests use `httptest.NewServer` to mock HTTP responses with fake XML.
- `setupClient()` in `namecheap_test.go` creates a test client with dummy credentials.
- Race detection runs via `make test` (includes `go test -race`).
- Test sub-cases use `t.Run()` for clear naming.
- Prefer table-driven tests when multiple cases share identical logic.

### Test failure messages

Format: `FuncName(%v) = %v, want %v` — print got before want. Example:

```go
t.Errorf("ParseDomain(%q) = %v, want %v", input, got, want)
```

### Test helpers

- Call `t.Helper()` as the first statement in every test helper function so failure lines point to the caller.
- Use `t.Error` for non-fatal failures (test continues); use `t.Fatal` only when continuing is impossible (setup failure, chained assertions that would panic).

## Security

- Never hardcode real API keys, tokens, or credentials in code or tests.
- Tests use dummy values (`"user"`, `"token"`, `"10.10.10.10"`).
- Use `UseSandbox: true` for development/testing against the sandbox API.
- Do not commit `.env`, `.vault-token`, `*.pem`, `*.key`, or credential files.

## Proof of API behaviour

Before stating or encoding what the API returns (doc comments, `docs/namecheap-api-v2.md`, fixtures in `namecheaptest/fixtures/`, PR text), or changing a command that spends funds (`domains_create.go`, `domains_renew.go`, `domains_reactivate.go`, `domains_transfer_create.go`, `ssl_create.go`, `ssl_renew.go`, `ssl_purchase_more_sans.go`), read and follow CONTRIBUTING.md, "Proof of API behaviour". In short: the official docs are not evidence, only a captured response is; with no capture, say so and ask for one instead of guessing.
