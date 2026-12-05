# Ch. 7 — What this buys you

**Hat: Yellow (benefits).**

Benefits only count when they are tied to a mechanism that actually delivers
them. Each one below names what changes in your world and the specific part of
the toolchain that makes it true. Nothing here claims OSCAL is a magic solution;
it claims specific wins for a platform/DevOps engineer.

## The record becomes a thing you can diff

**Benefit:** change detection on the security record, not an eyeballed guess
between two documents.

**Mechanism:** byte-determinism. Identical input → identical bytes, which is
worth repeating because it is the load-bearing fact. Because `ssp`, `legacy`,
`components`, and `findings` are all deterministic, running a command twice and
`cmp`-ing the output tells you *exactly* whether anything changed. When the ISM
releases quarterly, `diff` names the control-level change set; when your
register or plan changes, the same bytes-differ check tells your team what
moved. You already diff code; now you diff compliance.

## Drift in infrastructure is surfaced before it becomes evidence

**Benefit:** the "asset nobody adopted" and "asset that no longer exists"
questions stop being a surprise discovered mid-audit.

**Mechanism:** the `components` verb diffs your governed register against your
IaC snapshot and reports `stale` / `unmapped` / `changed` with addresses. A
nightly run of that verb turns "did the infrastructure drift from the record?"
into a deterministic, parseable answer you can gate on. The adoption decision
stays human (chapter 4), but the flag is machine-raised — which is the entire
point of automation: surfaces the question, does not steal the judgement.

## Provenance rides on every value

**Benefit:** a claim in the record can be traced to where it came from.

**Mechanism:** OSCAL `props` — the sanctioned extension surface. A component
carries a `terraform-address`; a migrated row carries its `source` (Excel,
PDF, Confluence); an assessor finding carries its `evidence`. When the
authorising officer asks "where does this actually live?" the answer is in the
data, not in a separate spreadsheet you hope is current. For you specifically:
a `terraform-address` prop is the stable cross-reference between the compliance
record and your IaC — the thing a future adapter keys on.

## The migration leaves a review queue, not a silent merge

**Benefit:** you inherit the messy store without inheriting its errors.

**Mechanism:** `legacy` routes each extracted row into accepted vs a review
queue by confidence, and flags conflicts instead of merging them. A disputed
control (two sources, two owners) sits in the queue until a human decides — so
the migration cannot quietly turn a contradictory spreadsheet into a load-
bearing fact. The gate is the mechanism.

## One pipe, one source of truth

**Benefit:** the whole path from messy store to conformant plan is a pipeline
you can run in CI.

**Mechanism:** every verb accepts `-` for stdin and emits JSON, so the migration
closes as `legacy --format controls | ssp --controls - | validate --file -`.
There is one adapted inventory feeding the scaffold, the matrix, and the plan —
no re-keying the same facts into four places. What the spreadsheets did by
hand, the pipe does by construction.

## Cross-framework traceability without a separate matrix

**Benefit:** one ISM control satisfying several frameworks (ISM, Essential
Eight, APRA CPS 234, SOCI) is shown in one matrix, computed — not re-authored.

**Mechanism:** `map --policy` evaluates the Rego overlay over the inventory, so
the matrix reflects the mapping rules rather than a hand-maintained table. When
the ISM shifts a control, the mapping is analyst-owned and regenerated, not
re-keyed.

## What this does NOT buy you (the honesty list)

The skill to triage the review queue, the staff time to keep the register
adopted, the judgement to run an assessment, and the authorising officer's
decision. OSCAL and this toolchain make those acts *cheaper and more
traceable*; they do not perform them. Claiming otherwise is how new-format
hype corrodes trust, and the whole spine rests on trust.

**Takeaway:** the wins you get are the ones a platform engineer can actually
feel: byte-diffable records, machine-raised drift with provenance, a migration
that leaves a review queue, and one pipe from legacy to plan. Each one is
mechanism-backed, not a slogan — and the honest list at the end is the other
half of why to trust the toolchain at all.

<!-- pack-nav -->
---
**Previous:** [← Ch. 6 — What feels wrong, and the honest limits](06-honest-limits.md) · **Next:** [Ch. 8 — Working it: the whole flow offline →](08-working-the-flow.md)
<!-- /pack-nav -->
