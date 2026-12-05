# Ch. 7 — What this buys you

**Hat: Yellow (the concrete, mechanism-backed gains).**

The honest limits in the previous chapter are the price of a toolchain that
never overclaims. Here is what you actually get for that price — each gain tied
to a mechanism, not a slogan.

## A baseline that cannot silently drift

The catalogue's component-definition is deterministically regenerated from
committed source maps and gated in CI (freshness, official-schema validity,
unique titles/uuids/uids, pinned OSCAL version). The `assess` scaffold locks the
factual cells. So the *scope of your assessment* is re-rendered the same way
every time, and an accidental edit to the baseline is prevented structurally, not
by care. Re-running `assess` against a refreshed catalogue is a one-line command,
and where the catalogue itself changed, the control uuids are stable under
wording edits — so an assessor's findings stay attached to the same controls
when only prose changed.

## A record that survives you

The populated workbook is data: commit it, and next quarter's re-assessment
diffs against it cleanly. No spreadsheet archaeology, no "which version of the
matrix is current." The locked baseline + your judgement cells means a re-check
is "what changed in the catalogue and what changed in the instance," read off
two diffs instead of two human memories.

## Provenance on every control

Each implemented-requirement names its source and source-id (CIS Kubernetes
Benchmark v2.0, kubernetes.io Security Checklist, NSA/CISA guidance, OWASP).
When a finding is questioned — "why is this in scope?" — the answer is a
prop in the document, not a recollected source. That is a defence you can
write into the assessment record.

## A closed vocabulary that keeps the record consistent

`assessor_finding` is constrained to Satisfied / Not Satisfied / Partially
Satisfied / Not Assessed, enforced by a data-validation drop-down with an error
box. Your deliverable is a workbook that cannot silently contain "pretty much
ok" or "yellow" next to a row — the vocabulary is structural, so aggregation
across controls and across quarters is honest and comparable.

## A drift signal that tells you when to re-scope

`components` compares your governed register against the IaC state. It is the
one verb that notices your assessment boundary has gone stale before you
re-assess against it. New workloads surface as `+` unmapped lines, retired ones
as `-` stale lines — a cheap, offline, repeatable prompt that the next
assessment should cover something your last one did not.

## One toolchain, two honest flows

You have both the hardening-catalogue surface (baseline → scaffold → committed
workbook) and the ISM-aligned surface (matrix → fill → assessment-results).
Both render from data, both record a human view, and neither ever fabricates a
result. Choosing between them is a catalog-alignment decision you can make
explicitly and document — which is the right way for an assessment to be built.

**The whole gain, in one line:** these tools turn "assess my cloud/Kubernetes
deployment" from a document-writing exercise into a set of small, offline,
diffable, gated steps where *your* judgement is the only thing that ever
certifies — and everything the tools do is structured, recorded, and
repeatable.

<!-- pack-nav -->
---
**Previous:** [← Ch. 6 — What feels wrong, and the honest limits](06-honest-limits.md) · **Next:** [Ch. 8 — Working the whole instance assessment offline →](08-working-the-flow.md)
<!-- /pack-nav -->
