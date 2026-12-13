module github.com/namecheap/go-namecheap-sdk/v2

// The floor every consumer must meet. 1.26.12 is the first Go 1.26 patch that
// carries the standard-library fixes for advisories govulncheck finds
// reachable from this SDK's own call paths -- encoding/xml from decodeBody,
// encoding/asn1, net/http from doXMLWithCommand (most recently GO-2026-7049
// and GO-2026-7051). A library cannot fix those
// for its consumers: standard-library fixes ship in the toolchain that
// compiles the final binary, so the only lever that reaches a consumer's build
// is this line. See SECURITY.md.
//
// Raising it is consumer-visible. A consumer on an older patch gets
// "requires go >= 1.26.12" from `go build` until they re-run `go get` /
// `go mod tidy` (which switches toolchain and rewrites their own `go` line),
// and one running GOTOOLCHAIN=local must install a newer Go by hand. Raise it
// only for a reachable advisory, and only in its own release.
go 1.26.12

// No `toolchain` line while the floor above is the newest Go 1.26 patch:
// `go mod tidy` drops it when it equals `go`, and CI then builds with the
// floor. When a newer patch ships before the floor needs to move, add
// `toolchain goX` here for this repository's own builds and CI. It applies
// only while this module is the main module, so it imposes nothing on
// consumers, and actions/setup-go reads it in preference to `go`.

require (
	github.com/hashicorp/go-cleanhttp v0.5.2
	github.com/stretchr/testify v1.12.1
	github.com/weppos/publicsuffix-go v0.50.4
	golang.org/x/time v0.16.0
)

require (
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)
