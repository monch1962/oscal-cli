# Ch. 7 — What this buys you

**Hat: Yellow (the concrete, mechanism-backed gains).**

The limits in the last chapter are real, so here are the gains that are equally
real and traceable to how the tool actually works. Each one is tied to a
mechanism you saw in chapters 3-5, not to a slogan.

## 1. A diff, not a re-read

Because the SSP and the assessment results are deterministic — same inputs,
byte-identical outputs — the difference between "last quarter's submission" and
"this quarter's submission" is a clean, computable diff. For you as the review
decision-maker, that is the difference between skimming two reports looking for
what changed and being handed the one-line list: *ism-0043 moved from Satisfied
to Not Satisfied; two controls were added to scope.* You can verify the
determinism yourself in chapter 8 by ingesting the same workbook twice and
diffing the bytes.

```mermaid
flowchart LR
    A["Round 1<br/>record"] --> D{Diff}
    B["Round 2<br/>record"] --> D
    D --> DELTA["Clean change<br/>set, not a<br/>re-read"]
    style DELTA fill:#afc,stroke:#0a0
```

## 2. The claim and the finding live together

The SSP states the claim; the AR records what the assessor observed. Because
both are structured, you can pair them control by control and see where they
align and where they do not. The central check of any review — "does the
assessor's finding actually test the system's claim?" — becomes a mechanical
first pass rather than a page-turning exercise.

## 3. The reach of a failure is visible

The cross-walk makes the consequence of a finding legible. When a control is
Not Satisfied, the matrix shows you every framework obligation it touches
(CPS 234, PSPF, SOCI, Essential Eight), so a single finding's regulatory weight
is on the table in seconds instead of requiring someone to recall the map. That
is what lets you judge residual risk across regulators, not just within one
framework.

## 4. "Which baseline" is checked first, cheaply

You read `import-profile` before anything else. If the baseline the system was
assessed against is the wrong one, nothing downstream is reliable — and the
SSP's `href` tells you that in one line. The tool makes the baseline a
first-class, checkable fact instead of a buried assumption.

## 5. The boundary is described in a way that can be tested

Because the SSP names components and controls as data, the question "does what
is described match reality" can be asked against infrastructure records (the
`components` drift signal the devops pack covers). The boundary you approve is a
boundary that can be checked, not just narrated.

## 6. The honest limit travels with every artefact

Every assessment-results document carries the note that it records the
assessor's view and "does not assert implementation or certification." The
boundary is embedded in the record, so it is not lost when a report is rendered
or forwarded. That protects you twice: it keeps your reviewers honest, and it
gives you a sentence to point at when someone over-reads a Satisfied box.

## 7. Your judgement becomes an asset with history

Each review round produces a diffable change set, so the reasoning behind past
decisions is recoverable. When a control owner challenges "why did you impose
that condition last round," the record — the finding, the matrix reach, the
baseline — is versioned and pointable-to. The decision you make is no longer a
recollection; it is an artifact you can revisit and defend.

## The one sentence to hold onto

The tooling gives you a **deterministic, diffable, paired set of records** — the
claim (SSP), the recorded finding (AR), and the consequence (matrix) — that
makes your review faster, more auditable, and better grounded in which baseline
and which obligations are really at stake. What it does not give you is the
decision itself; that stays yours, and now it has better evidence to rest on.

<!-- pack-nav -->
---
**Previous:** [← Ch. 6 — What feels wrong, and the honest limits](06-honest-limits.md) · **Next:** [Ch. 8 — Working it: from artefacts to a decision →](08-working-the-decision.md)
<!-- /pack-nav -->
