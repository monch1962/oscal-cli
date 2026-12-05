# The crosswalk: mapping provider controls to the ISM

Status: **agreed 2026-12-05; slice 1 not started**. Date: 2026-12-05.

## Problem

The join between the two catalogues exists and is fast — `ssp --component-def`
against the real 455-service AWS catalogue produced 456 components in 29 ms —
but it is **structural**. Those components source their requirements to
`aws_security-hub.oscal.json` and `prowler-checks.json`; no file in either
repository maps a provider control to an ISM control. So the tool produces a plan
that looks scoped and isn't, and the scoping is done again by hand on every cloud
engagement.

Measured, 2026-12-05:

| Fact | Value |
|---|---|
| ISM controls (v2026.09.4, resolved PROTECTED profile) | 1,077 |
| ISM framework links already carried as props | `3.0:applicability` ×5,322; `3.0:essential-eight-applicability` ×256 |
| AWS service components | 455 |
| Security Hub controls (vendored catalogue) | 452 |
| Security Hub's published standards per control | CIS AWS, AWS FSBP, NIST 800-53 Rev5, NIST 800-171, PCI DSS, CRI — **no ACSC/ISM** |
| ISM → NIST 800-53 mapping published by ACSC | none found |

There is no free bridge. Security Hub maps to 800-53; the ISM maps to nothing
published; the join must be curated.

## Decision

A crosswalk is a **separate, versioned document** that sits beside the fetched
catalogue, not a rewrite of it, and a `crosswalk` verb reads it to report coverage
and (later) to bind `by-components`.

### Placement

Rejected alternatives, one clause each:

- **Props added to the fetched ISM catalogue** — the fetcher's job is to deliver
  ASD's bytes unchanged; rewriting them forks the source of truth and leaves a
  consumer unable to tell ASD's data from ours.
- **A Rego policy, as `map --policy` does today** — policy is code; a crosswalk
  needs per-row provenance (a source URL, a reviewer, a date), which belongs in
  reviewable data, not in a rule body.
- **A column in the provider catalogue** — the provider side does not know the
  ISM exists; putting ISM ids there inverts the dependency and every provider
  release would carry an ISM version.

So: `data/crosswalk/<provider>-ism.json` in `cloud-services-oscal` (proposed —
it is provider knowledge that moves with provider releases), read by
`oscal-cli crosswalk --mapping FILE`.

### Shape

```json
{
  "crosswalk": {
    "id": "aws-ism",
    "provider": "aws",
    "ism": { "version": "2026.09.4", "catalogue-digest": "sha256:…" },
    "provider-catalogue": {
      "path": "aws/aws-services.component-definition.oscal.json",
      "digest": "sha256:…"
    },
    "curator": "davidm",
    "reviewed": "2026-12-05",
    "entries": [
      {
        "control": "ism-1637",
        "provider-control": "CloudTrail.1",
        "strength": "partial",
        "source": "https://docs.aws.amazon.com/securityhub/latest/userguide/cloudtrail-controls.html",
        "note": "trail existence only; retention controls are not covered"
      }
    ]
  }
}
```

Rules the parser enforces, because each is a claim:

- **A source URL is required.** An entry with no `source` is a parse error, not a
  warning: an unreferenced mapping is an assertion with nothing behind it.
- **`strength` is one of three values**, and the vocabulary is the whole honesty
  mechanism:
  - `direct` — the provider check tests the requirement's substance;
  - `partial` — it tests one clause of the requirement;
  - `compensating` — it addresses the outcome by a different route.
- **Ids must resolve.** Every `control` must exist in the ISM catalogue and every
  `provider-control` in the provider catalogue; a phantom id is an error naming
  it, because a typo that silently maps nothing is worse than a failure.
- **Determinism.** Entries are emitted sorted by `(control, provider-control)`,
  so the file diffs cleanly and two runs are byte-identical.

### Coverage semantics

The only number called coverage is **direct**. Partial and compensating are
reported beside it and never added to it, and the unmapped count is always
printed — the honest answer to "what is left" is the one a client asks for first.

## The verb

```
oscal-cli crosswalk --ism CATALOG --mapping FILE [--provider-catalogue FILE]
                    [--format text|json] [--verify]
```

- `text`: one line per ISM control with its mapped provider controls and
  strength; then a summary — `direct 42  partial 61  compensating 8  unmapped 966`.
- `json`: the same facts, plus the digests, so a report can cite what it read.
- `--verify`: recompute both digests and the id sets; **exit 1** naming what
  moved and which entries need re-review; exit 0 when clean.
- Without `--verify` a digest mismatch is a warning on stderr and the command
  still runs — an assessor mid-engagement must not be blocked by a stale pin, but
  they must see it.

## The gate

The failure this is designed against is a mapping that was right in March and is
silently wrong in September. Three checks, in order of cheapness:

1. **Fixture gate (CI, always):** the mapping parses, every id resolves, every
   entry has a source, strengths are in the vocabulary.
2. **Pin gate (CI on the committed mapping):** `--verify` against the committed
   ISM catalogue and provider catalogue digests. A new ISM minor version or a new
   provider catalogue fails the build until the mapping records the new pin —
   which is the moment a human decides whether the mapping still holds.
3. **Review gate (process, not code):** `reviewed` and `curator` are required
   fields; `--verify` reports entries older than a configurable window
   (`--max-age`, default 180 days) as `review-due`, and fails only if
   `--strict` is set.

What the gate cannot do is tell you the mapping is *right*. A gate can prove a
source was cited and that the pin moved; only a reviewer can say the provider
check still tests the same thing. The design note that will accompany the mapping
should say so in the same words.

## What it does not claim

- The mapping says a provider check **addresses the intent of** an ISM control.
  It never says the control is satisfied; that is the assessment's job and it
  rests on evidence, not on a JSON file.
- A `direct` mapping is not inheritance. Inheriting a control still requires the
  SSP to bind the component and the assessor to agree — the existing
  `au:inheritance` prop and `--exclude-inherited` path are unchanged.
- An unmapped control is not a failing control. It is a control the team assesses
  by hand, which is what happens today for all 1,077.

## Decisions (settled 2026-12-05)

- **D1 — placement:** the mapping lives in `cloud-services-oscal/data/crosswalk/`,
  read by `oscal-cli` by path or URL. Rejected: `mappings/` in this repo, because
  the file moves when the provider moves and the two would drift in separate PRs.
- **D2 — curation:** one named curator plus a required review date. A separate
  reviewer role is deferred until a second assessor is doing OT work, because a
  role nobody fills is a field that reads as assurance and isn't.
- **D3 — `partial` in client-facing numbers:** shown and labelled beside coverage,
  never summed with `direct`. Rejected: half weight (invents a coefficient
  nobody can defend) and exclusion (hides the work that has been done).
- **D4 — first slice of curation:** the 20 services that appear in most
  engagements — roughly 150 ISM controls, 15–25 hours [ASSUMED, 6–10 min per
  decision]. Rejected: one complete provider, which is 100–180 hours before the
  first engagement benefits, and per-engagement mapping, which reproduces the
  manual exercise the crosswalk exists to remove.

## Slices

1. Shape, parser, id and source checks, `crosswalk` summary text and json. Two
   fixtures: one clean, one with a phantom id and a missing source (each must
   fail by name). The first mapping file covers the 20 services of D4, not a
   synthetic sample, so slice 1 lands with something true in it.
2. `--verify` with both digests, `--max-age`, and the CI pin gate.
3. `ssp --crosswalk` binds components for `direct` entries only, carrying
   `au:strength`, so a spawned SSP records why a component was bound.
4. A coverage table in the report model, so the client-facing deliverable states
   what was mapped, at what strength, and what was left.

## Reopen conditions

- Security Hub ships an ACSC/ISM framework: prefer the vendor mapping and curate
  only the delta.
- ACSC publishes an official ISM↔800-53 table: the join becomes two published
  mappings plus a thin reconciliation, which is cheaper and auditable.
- The team adopts a second provider whose control library is not published
  per-control: the mapping then needs a different unit (service, not check) and
  this note's shape stops fitting.
