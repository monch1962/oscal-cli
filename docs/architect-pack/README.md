# OSCAL-for-Australia, architect feedback pack

This is the pack to take to a group of security architects for structured
feedback. The tool is a working seed (`oscal-cli`), and these documents frame what
it is, what it deliberately is not, the decision it encodes, and the questions we
want tested.

### Contents

1. [01 · Reference architecture](01-reference-architecture.md): one OSCAL
   spine, N Australian overlays.
2. [02 · What OSCAL does and does not do](02-what-oscal-does-and-does-not-do.md):
   pre-empts the "OSCAL can't automate the assessment" pushback.
3. [03 · Architecture decision record](03-architecture-decision-record.md): the
   spine + overlays decision, its status, and its open questions.
4. [04 · Narrative: the Australian compliance spine](04-narrative-australian-compliance-spine.md):
   external-facing story in plain voice.
5. [05 · Questions for the architect review](05-architect-questions.md): the
   points we want challenged, not agreed with.
6. [06 · Worked example: Meridian Mutual Bank](06-worked-example-meridian-mutual.md):
   a concrete ADI, PROTECTED data, E8 ML2, under ISM + CPS 234 + SOCI + PSPF,
   rendered as a live traceability matrix. Assumes a substantial and growing
   AI presence that is included in Meridian's OSCAL documentation (AI
   workloads as components, ISM AI controls in scope, agentic concepts with
   no ISM anchor recorded honestly).
7. [07 · Who owns the cross-walk](07-crosswalk-ownership.md): the governance
   answer to the gap the ADR flagged, a named owner + versioned review cadence.
   The end-to-end engagement plan is `docs/implementation-plan.md` (a working
   team follows `01`–`07` to run the migration); the legacy data move uses the
   `legacy` verb + schema in `docs/legacy-extraction-schema.md`, and the
   reference XLSX connector plus the adaptation paths for any other format
   live in [`docs/connectors-guide.md`](../connectors-guide.md).
8. [08 · Architect session brief](08-architect-session-brief.md): the
   facilitator's run-book that turns the pack into one structured 90 minute
   review. A live demo, the Meridian worked example, the six challenge
   questions, and a decision capture.
9. [09 · Worked walkthrough: Meridian Mutual's first OSCAL year](09-walkthrough-meridian-year.md):
   runs the whole toolchain end to end against committed fixtures: legacy
   data to review queue to SSP to cross-framework map to quarterly diff to
   the IRAP control-matrix scaffold. Paste and run, no network required.
10. [10 · Where do the OSCAL files live?](10-oscal-git-directory-structure.md):
   choosing a git directory structure for OSCAL JSON: flat, per-system,
   layered shared-content, and the eight-question framework for picking
   between them (30 Nov 2026).

## Run the demo first (2 minutes)

```bash
go build -o bin/oscal-cli ./cmd/oscal-cli

# 1. Pull the real ISM baseline from ASD's mirror
./bin/oscal-cli fetch --classification PROTECTED

# 2. List the controls a PROTECTED workload must implement (1078, pre-filtered by ASD)
./bin/oscal-cli apply --mirror --classification PROTECTED

# 3. Show that one ISM control satisfies several frameworks at once (Rego overlay)
./bin/oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego

# 4. Track the quarterly ISM change without re-keying
./bin/oscal-cli fetch --classification PROTECTED --version v2026.06.18
./bin/oscal-cli diff --old build/ism/v2026.06.18/ISM_PROTECTED-baseline-resolved-profile_catalog.json \
  --new build/ism/ISM_PROTECTED-baseline-resolved-profile_catalog.json
```

## Contents

- `01-reference-architecture.md`: the one-spine / N-overlays model.
- `02-what-oscal-does-and-does-not-do.md`: the one-pager that pre-empts the biggest pushback.
- `03-architecture-decision-record.md`: ADR, why OSCAL-backbone + AU overlays.
- `04-narrative-australian-compliance-spine.md`: the external-facing story.
- `05-architect-questions.md`: the specific things we want the room to challenge.

## Status

Demo-grade by design. The overlay map in `data/au_mapping.rego` is illustrative,
not regulator-verified. The genuine ongoing cost is maintaining the
ISM <-> PSPF/APRA/SOCI cross-walk; the tool makes that discipline visible and
versioned, it does not write the mapping for you.