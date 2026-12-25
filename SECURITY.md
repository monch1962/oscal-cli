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
`127.0.0.1`. The server therefore refuses any request whose `Origin` is not a
loopback origin (the web UI this server serves is the only browser client
expected), and — while bound to loopback — any request whose `Host` is not a
loopback name or address. Reads are bounded by a header timeout and a
whole-request timeout, a response must drain within two minutes, an idle
keep-alive is closed after a minute, and at most 8 requests run at once; beyond
that it answers `503` with `Retry-After` instead of queueing another 64 MB body.

Three request fields are deliberately **not** request fields, because each
aimed a server-held secret or a write at a place the caller chose:

- **The Confluence base URL** is `CONFLUENCE_BASE` in the server's environment.
  A `base` in the publish body used to be the target of the network call, and
  every call carries the API token in a Basic-auth header — so one request
  could post the publish credential to any host. A body `base` is now only a
  claim: a confirm without `CONFLUENCE_BASE` is a 403, a body value that does
  not match the configured base is a 403, and the configured base must be
  `https` (plain `http` only to loopback, for a local stand-in).
- **The publish record path** is derived under the server's cache directory.
  A `state` field used to be read and written as a path, so a caller could make
  the server write attacker-influenced JSON anywhere and read the same path back
  as a record. The record is keyed by the *exact* title (a sanitised name plus a
  digest of the title), not by a lossy sanitisation: two titles that sanitise
  identically used to share one record, so the second published answered
  "unchanged" for a page it never created. A record written by an earlier
  release under the old name is still adopted when it names the same title.
- **The dry-run arming table** is bounded (256 entries, 15-minute expiry), so
  rehearsals cannot grow the process without limit; when it is full a new
  dry-run is a `429` rather than an eviction of one the operator may still
  confirm.
- **The publish title** is capped at 250 characters. It is a Confluence page
  title and part of the record filename, so an over-long one used to be
  accepted by the dry-run and then fail at the record write — an opaque `502`
  for a publish that had already been planned as valid.

`POST /demo` runs a repository script through `bash`. It is the one place the
server spawns a shell, so the child is given a filtered environment: variable
names that look like credentials (`*TOKEN*`, `*SECRET*`, `*PASSWORD*`,
`*API_KEY*`, `SSH_AUTH_SOCK`, …) are removed before the script starts. The
script's output is returned to the caller, so inheriting `CONFLUENCE_TOKEN`
would have printed it to whoever asked.

`POST /map` compiles the request's `policy` field as Rego and evaluates it. A
policy is code, so it is evaluated with a restricted builtin set: `http.send`
and `net.lookup_ip_addr` (outbound requests and DNS), `opa.runtime` (the process
environment) and `time.now_ns` / `rand.intn` / `uuid.rfc4122` (non-deterministic)
are not registered. Without that, a policy could call `http.send`, reach a host
the server can reach, and return the response body as a framework tag — SSRF
with the reply as the exfiltration channel. What remains is everything local
and deterministic: strings, numbers, regex, aggregates, `walk`, CIDR and time
arithmetic, crypto.

CSV exports (`/map`, `/matrix`, `/matrix/irap`, `/rollup`, `pack`, and the same
verbs over the CLI) neutralise spreadsheet formula triggers: a cell beginning
with `=`, `+`, `-`, `@`, TAB or CR is prefixed with an apostrophe, the
conventional "this is text" marker. Those cells are control titles, statements
and document names written by other people; Excel and LibreOffice evaluate such
a field as a formula (`HYPERLINK`, DDE, external data) when the assessor opens
the file. XLSX output is unaffected: cells are written as shared strings, never
as formulas.

Workbook input (`/findings`, `/remediate`, `/legacy`, and the CLI verbs that
read an `.xlsx`) is bounded twice. The reader caps one zip part at 64 MiB and
now also caps the *total* declared decompressed size of the parts it reads at
64 MiB: the per-part cap alone let a 79 KB upload declaring 24 worksheets of
3 MiB each inflate to ~336 MiB of allocated strings. A cell reference's column
letters must name a column Excel has (`XFD`, index 16,383 or below); a
reference past it used to size a slice allocation — `ZZZZZZZZZZ1` is ~1.4e14
columns and panicked the request with `makeslice: len out of range`. Such a
workbook is now a 400 naming the bound.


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
hardened network component, or an assessment-automation product. It is not a
multi-tenant service and has no user accounts, audit log or per-client identity;
a hosted deployment with hostile clients is out of scope. The single-process
`serve` verb does hold credentials and make outbound calls, so requests that
make it leak a credential, write outside its own cache, or stay reachable past
its bounds *are* in scope — see `## The serve verb` above.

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