# Security

## Scope

`oscal-cli` reads and transforms ISM OSCAL catalogues and evaluates a Rego
overlay policy. It is a **demonstration-grade reference tool**, not a network
service and not a production compliance system. The threat surface is therefore
small: its inputs (catalog JSON, policy files) and the trust you place in its
output.

## What we take seriously here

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