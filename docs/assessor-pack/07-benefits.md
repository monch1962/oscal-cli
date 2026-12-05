# Ch. 7 — What this buys you

**Hat: Yellow (benefits, tied to mechanism).**

The previous chapter cleared the ground; now the benefits, each grounded in a
mechanism this repo actually runs (not a slogan). These are the reasons the
format earns its place in your workflow, and they are all consequences of the
same pivot: **your findings stop being a static memo and start being data that
the software derives everything from.**

## Your results become a diffable, auditable record

Because each finding's uuid is derived deterministically from the system +
control (+ component) identity, re-ingesting an unchanged workbook yields
identical bytes, and editing one cell changes only that finding. The
consequence, mechanism-grounded: **next quarter's assessment can be diffed
against this one line-by-line.** Where the old world placed two spreadsheets
side by side and eyeballed the differences, you now get a machine-named change
set. The audit answer to "what did the assessor change since last time?" is a
commandeable, deterministic diff — not a human recollection.

```mermaid
flowchart LR
    PREV["previous<br/>assessment-<br/>results"] --> DM["oscal-cli diff"]
    CURR["this<br/>assessment-<br/>results"] --> DM
    DM --> NAMED["exactly which<br/>findings<br/>changed"]
    style NAMED fill:#afc,stroke:#0a0
```

## Your findings propagate instead of being re-keyed

Chapter 5's one-data-many-tellings is the benefit you feel most directly.
Your filled workbook becomes `assessment-results`, and the same renderer that
made the scaffold creates the completed matrix, the board summary, the GRC
CSV, and the POA&M inputs — all from your single structured output. The
consequence: **you are the propagation point, not the re-keying point.** In the
old world, three people re-typed your report into three systems with three
chances to diverge. Now they all read the same data. Your words do not
silently mutate between audiences.

## The scope is machine-verifiable before you start

The component drift signal (chapter 3) is a concrete scoping aid: it names
candidate assets (`new-risk-engine`) that sit outside the governed register,
so "which system am I assessing?" can be answered by a command rather than a
meeting. You can go into scoping with a machine-generated list of the boundary
discrepancies worth questioning, instead of discovering them mid-assessment.

## Evidence and attribution stop being a puzzle

Every row, finding, and payload carries a **source** — the file, the workbook,
the system, the team that produced it. When you need to defend a finding
("where did this come from?"), the attribution is encoded in the data, not
reconstructed from email threads. The audit trail is a property of the format,
not a discipline you must sustain alongside it.

## The honest boundary is enforced, so your integrity is not the only guard

The tooling carries the honesty rules *for* you: the AR document explicitly
notes it records the assessor's view and does not assert certification; an
unknown status is preserved or backed off to `Not Assessed`, never invented;
a blank cell never silently becomes a lie. These are not just the client's
assurance — they are **structural properties of the output**. When you record
"Not Assessed", the file does not let a downstream report present it as
anything else, because it propagates your exact value.

## Over-continuous and re-usable

The same data that produced this assessment produces the next one. A new ISM
release, a boundary change, your latest results — each is a re-render or a
diff against the unified spine. Your work is not a one-off deliverable; it is
a layer in a versioned, evolving evidence store that the client keeps, and
that you can return to next quarter already oriented. The benefit is
compounding, not one-time.

## Benefits that are NOT yours to claim

To keep this honest, the limits from chapter 6 in their positive register:

- **It does not make your assessment faster to *do*.** Testing the control
  still takes the same judgement and time. OSCAL speeds the *after*: the
  recording, the diffing, the propagation.
- **It does not remove your responsibility for judgement.** It removes the
  re-keying and the divergence, never the deciding.
- **It does not certify** — the authorising officer, informed by your results,
  still decides. OSCAL makes your results more auditable for that decision; it
  does not replace the person making it.

## What you actually remember from this chapter

1. **Deterministic uuids → your results diff cleanly year over year.**
2. **Your findings propagate** to every stakeholder artefact without re-keying.
3. **Scoping gaps are machine-verifiable up front** (the drift signal).
4. **Sources are encoded in the data** — attribution stops being a puzzle.
5. **The honesty rules are structural, not just your discipline.**
6. **It makes the after faster, never the judging lighter** — and it never certifies.

<!-- pack-nav -->
---
**Previous:** [← Ch. 6 — What feels wrong, and the honest limits](06-honest-limits.md) · **Next:** [Ch. 8 — Working it: how to actually run an OSCAL-driven assessment →](08-working-the-assessment.md)
<!-- /pack-nav -->
