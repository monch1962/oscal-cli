# Phase 0 — AESCSF V2 Full Framework Core Source Verification (2026-12-16)

Status: **GATE PASSED — source confirmed to exist and to encode MIL + SP per practice.**

## Decision

A′ proceeds: ingest the full AESCSF V2 Framework Core as a second pinned source.

## What was verified

1. **The full V2 Core workbook exists and is authoritative-refereed as AEMO-published.**
   AEMO's own 2023 Overview and 2025 Overview reference the "AESCSF Framework Core
   (2023)" and state: *"Each Practice and Anti-Pattern has a corresponding Maturity
   Indicator Level (MIL) and Security Profile (SP)."* SP totals published by AEMO:
   SP-1 = 123, SP-2 = 275, SP-3 = 354. AEMO publishes the criteria "as an Excel
   workbook" (not OSCAL).

2. **Independently corroborated count and structure** via `badenh/aescsf-oscal`
   (community, unofficial, an openly published OSCAL derivation *of the AEMO v2 Core
   workbook*). Verified by direct inspection this session:
   - 354 controls across 11 domains, 43 objectives (Domain > Objective > Practice).
   - 312 Practices + 42 Anti-Patterns (anti-patterns tagged `practice-type:
     anti-pattern`).
   - **Every practice carries `mil` and `security-profile` props** (354/354), plus a
     granular `mil-level` / `security-profile-level`. Reproduces AEMO's SP totals
     exactly (123 / 275 / 354 cumulative).
   - Also exposed: cross-framework reference maps — `isa-62443-2-1-2009`,
     `isa-62443-3-3-2013`, `nist-csc-v7-1`, `nist-csc-v7-1`, `nist-sp-800-53-r5`,
     `iso-iec-27001-2013`, `cobit-5`, `ism-security-control`, `essential-eight-strategy`.
     (Relevant to the IEC 62443 evidence chain.)

3. **Fetch access caveat (environment, not the source).** AEMO's site is behind
   Cloudflare; HTTP requests from this environment return 403 and a browser
   challenge is not passing programmatically. The exact canonical AEMO deep-link
   (media URL) for the V2 Core workbook has **not** been confirmed by direct fetch
   this session. The existing `fetch --aescsf` Lite pin worked when the image
   already existed in `build/` (cached), not from a live pull.

## Consequences and decisions

- **Task 1.1 must not depend on the exact AEMO URL being reachable in CI.** The
  extractor test can run against a **local fixture** of the workbook (copy placed
  under `testdata/`), so extraction logic is exercised deterministically without
  network. The network fetch path is a separate concern.
- **The provenance boundary stays.** The community OSCAL is a *derivation* of the
  AEMO workbook, not AEMO's file, and carries AEMO copyright. It is usable as an
  independent validation oracle and structural reference, **not** as the committed
  catalogue (licence — same boundary as the existing Lite approach in
  `data/aescsf/README.md`).
- **source.lock pinning requires the canonical AEMO deep-link.** Priorities, in
  order:
  1. Recover the exact media URL (e.g. from a human on the AEMO resources page, or
     from the `aescsf-oscal-builder` source when contactable).
  2. Human fetch: request the workbook from a browser where Cloudflare passes, copy
     into the repo's gitignored `build/aescsf-core/`, and record URL + sha256 in a
     `source.lock` for `--aescsf-core`.
  3. If the full V2 Core is only issued to registered participants, degrade to
     Lite-only SP-1 and report (the plan's stated hard-gate fallback).

## Fixture note for Task 1.1
A 5-practice subset fixture exists for Lite at `testdata/aescsf-fixture.json`
(labelled, not the catalogue). The same pattern is required for Core (e.g.
`testdata/aescsf-core-fixture.json` — a small hand-written subset carrying
`aescsf:mil` and `aescsf:sp-membership`) so the extractor and `self-assess`
tests run without a network.

## Open items to carry into Phase 1
- [ ] Recover the canonical AEMO V2 Core deep-link (URL) for `source.lock`.
- [ ] Obtain a local copy of the V2 Core workbook into `build/aescsf-core/` (human
      browser fetch if AEMO stays Cloudflare-bound) so the extractor can be
      exercised for real.
- [ ] Write `testdata/aescsf-core-fixture.json` (labelled fixture) before Task 1.1.