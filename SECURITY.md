# Security

## Scope

`oscal-cli` reads and transforms ISM OSCAL catalogues and evaluates a Rego
overlay policy. It is a **demonstration-grade reference tool**, not a network
service and not a production compliance system. The one exception is the
`serve` verb (below). The threat surface is therefore
small: its inputs (catalog JSON, policy files) and the trust you place in its
output.

## The `serve` verb

`oscal-cli serve` exposes every verb over HTTP. It binds to the loopback
interface by default. Binding it beyond loopback (`-addr 0.0.0.0:...`) **requires
`--token`** and refuses to start without one: beyond loopback, the bearer token
is the only access control the API has (there are no user accounts), and a
missing one is a configuration error rather than a warning. The token is compared
in constant time. With a token set, loopback requests need it too.

The API is still not a hardened service: there is one shared token, no per-client
identity, no audit log and no rate limit beyond the concurrency cap. Treat it as
an interface for a trusted pipeline on a trusted network.

Loopback is not the same as unreachable: any page the user visits can issue a
cross-origin `GET` without a preflight, and a hostile DNS name can rebind to
`127.0.0.1`. The server therefore refuses any request carrying an `Origin`
header (no browser client is expected), and — while bound to loopback — any
request whose `Host` is not a loopback name or address. Reads are bounded by a
header timeout and a whole-request timeout, an idle keep-alive is closed after a
minute, and at most 8 requests run at once; beyond that it answers `503` with
`Retry-After` instead of queueing another 64 MB body.

## What we take seriously here

- **Cached baselines.** A downloaded artifact is stored with a `sha256` digest
  beside it, and a cached copy is only reused when the file still matches. This
  is integrity at rest: it proves the cache holds the bytes that were
  downloaded, not that the mirror served the right thing. A mismatch is an error,
  not a silent refetch — a baseline that changed under the cache is worth seeing.

- **Error bodies.** A 5xx response carries a stable message and the detail goes
  to the server's stderr; a 4xx quotes the caller's own error. Internal paths,
  cache locations and upstream URLs are not reflected to a client.

- **Input parsing.** A catalog or policy is untrusted input. A hang, crash, or
  unbounded resource use when parsing a malformed catalogue or policy is a
  vulnerability, because the whole point of this tool is to ingest data that
  arrives from other systems in other formats. Report these with a repro.
- **The policy boundary.** `data/au_mapping.rego` is illustrative and not
  regulator-verified. Do not rely on it as a compliance attestation in any
  jurisdiction. If you use the tool in a real assessment, maintain your own
  cross-walk with an owner and a review cadence (see CONTRIBUTING.md).

## What is out of scope

This project does not seek to be (and explicitly is not) a GRC platform, a
hardened network component, or an assessment-automation product. Issues that
presume a production/server threat model (TLS posture, authn of a listening
service, SSRF from a fetch endpoint) are not applicable here at the moment and
may not be treated as such.

## Reporting

Do not open a public issue for a suspected security problem. Email the
maintainer directly (see the repository for the contact) and include: the Go
version, a minimal repro (verb + flags + the offending input file or policy),
the `go test` / `go vet` state, and why you think it is a security issue rather
than a functional bug. Plain-text repros preferred; a small catalog or policy
that triggers the issue is best.

You will get an acknowledgement within a reasonable window and, once triaged, a
fixed version and a security note. Do not expect a bug bounty; this is a small
reference project.

## Safe-by-default

Run the tool against catalogues and policies you already trust. Do not point it
at live assessment output you have not reviewed, and never present its overlay
output as a certified compliance position.