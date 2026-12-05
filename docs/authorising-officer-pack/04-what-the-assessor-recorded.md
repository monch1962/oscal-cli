# Ch. 4 — What the assessor recorded

**Hat: White (facts).**

The Assessment Results (AR) document is where the assessor's professional view
becomes data. For you it is the artefact that answers "what did an assessor
actually observe about each control in scope?" It is the *recorded view*, not a
verdict — no finding in it decides anything; it feeds your decision.

## The AR in one diagram

```mermaid
flowchart TB
    subgraph AR["The AR"]
      M["metadata<br/>(title, version)"]
      NOTE["note: it records<br/>the assessor's<br/>view; it does<br/>not assert<br/>implementation"]
      R["results"]
      F["findings:<br/>one per control:<br/>control-id<br/>+ status"]
      U["uuid (stable)"]
    end
    M --> R --> F
    NOTE --- R
    U --- M
    style F fill:#ffd,stroke:#aa0
    style NOTE fill:#dff,stroke:#0aa
```

The generated AR carries a **note** that states the honesty boundary in the
artefact itself — that is deliberate, so the limit travels with the record and
cannot be lost in the rendering. The findings are the payload you care about.

## What a finding looks like

Each finding binds to one control and carries the assessor's implementation
notes, their evidence reference, and a status from a controlled vocabulary. Here
is a real, non-satisfied finding from the committed fixture, as the
`assessment-results` document carries it:

```json
{
  "uuid": "4327920c-204a-4dfc-88b2-696029a764f3",
  "title": "Finding for ism-0043",
  "description": "Not Satisfied",
  "props": [
    { "name": "implementation", "value": "Incident response plan exercised; gap on cloud provider reporting timings." },
    { "name": "evidence", "value": "Exercise report, plan v3" },
    { "name": "assessor-status", "value": "Not Satisfied" },
    { "name": "assessor-finding", "value": "Not Satisfied" }
  ],
  "target": { "type": "objective-id", "target-id": "ism-0043", "status": { "state": "not-satisfied" } }
}
```

The workbook row the assessor returned carries the same values as flat fields —
`control-id`, `implementation`, `evidence`, `assessor-status`,
`assessor-finding` — and that is exactly what the `findings` verb reads. OSCAL
has nowhere to put them as fields, so they become props, and the two-value
`satisfied` / `not-satisfied` state lives in `target.status`.

Read it like this:

- **`target.target-id`** — which control this finding is about.
- **`props[implementation]`** — what the assessor found the system actually does
  (here: a plan was exercised, but there is a gap).
- **`props[evidence]`** — the artefact the finding is based on (here: an
  exercise report and the plan version).
- **`props[assessor-status]` / `props[assessor-finding]`** — the status from the
  controlled vocabulary, kept in its original wording. What matters is that it
  is the assessor's *recording* of what they saw, not a machine judgement; the
  four-word vocabulary collapses to OSCAL's two states, and the four words
  survive beside it.

## The status vocabulary

The assessor-status field uses a controlled set — the same vocabulary the IRAP
scaffold offered the assessor as a drop-down:

| Status | What the assessor is saying |
|---|---|
| Satisfied | The control is met, based on the evidence |
| Not Satisfied | The control is not met |
| Partially Satisfied | Some of it is met, some is not |
| Not Assessed | Not tested in this round |

This is the vocabulary at the heart of your review, because a "Not Assessed"
on a control you consider critical is itself a finding.

## Why determinism matters to you

The AR is deterministic: the same workbook ingested twice produces
byte-identical JSON. You can verify this yourself in chapter 8. Its practical
value for your review is that when a follow-up round changes an assessor's
finding on a control, the change is a clean one-line diff you can see and point
at — "ism-0043 moved from Satisfied to Not Satisfied between rounds" — rather
than a page of edits across a prose report.

```mermaid
flowchart LR
    A["Round 1 AR"] --> D{Diff}
    B["Round 2 AR"] --> D
    D --> CH["ism-0043:<br/>Satisfied -><br/>Not Satisfied"]
    style CH fill:#ffd,stroke:#aa0
```

## The claim-to-finding check

Bringing chapters 3 and 4 together: the SSP states a claim per control, and the
AR records what an assessor observed about that same control. Your first pass
through any submission is to walk the controls and check the two line up — every
control the SSP claims is in scope should have a corresponding finding in the
AR, and every finding should answer the claim. Gaps in either direction are what
you take back to the team before deciding.

```mermaid
flowchart LR
    SSP["SSP:<br/>13 controls<br/>in scope"] --> MATCH{Pair up}
    AR["AR:<br/>13 findings"] --> MATCH
    MATCH -->|all covered| OK["Review the<br/>findings"]
    MATCH -->|a control<br/>with no finding| GAP["Untested<br/>claim"]
    style GAP fill:#fdd,stroke:#a00
```

This pairing is the skeleton of your decision. The cross-walk in the next
chapter adds the third dimension: which obligations each control serves, so you
can judge what is really at stake when a control is not satisfied.

<!-- pack-nav -->
---
**Previous:** [← Ch. 3 — The boundary, described](03-the-boundary-described.md) · **Next:** [Ch. 5 — The cross-walk and the traceability matrix →](05-the-cross-walk-and-matrix.md)
<!-- /pack-nav -->
