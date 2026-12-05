# 5. Ownership and cadence: the review loop

**Hat:** White (the facts — who the owner is, and how often the record must be read).

This chapter is the operational companion to the governance draft in the
architect pack
(`docs/architect-pack/07-crosswalk-ownership.md`). That page proposes *who* the
owner should be and challenges the architect on the model. This page is the
*run-book*: what the owner actually does on each cadence, with the tool
commands that make it mechanical.

## The ownership model, stated plainly

The cross-walk has **one accountable owner**, plus one named deputy with
access. Only the two of them edit it. That is not ceremony; it keeps the file a
single source of truth instead of a shared spreadsheet everyone improves and
nobody owns.

The owner's three jobs:

1. Read the map **before and after** each ISM release lands.
2. Decide, with the relevant control owner, whether a changed ISM control still
   maps to the same framework obligations.
3. Record the decision and move the release marker, so the next diff knows where
   the process stopped.

## Two cadences, and they are different

### Cadence 1: quarterly, tied to the ISM release

This one is partly mechanical. When the ISM ships, the release is diffed
against the last-reviewed anchor, and the affected controls are handed to you as
a bounded list.

```mermaid
flowchart LR
    R[ISM<br/>release] --> D1{Diff vs<br/>anchor}
    D1 -->|none| P1[Baseline<br/>current<br/>no action]
    D1 -->|changes| L1[Read changed<br/>controls]
    L1 --> D2{Mapping<br/>still holds?}
    D2 -->|yes| N1[Note + move<br/>anchor]
    D2 -->|no| E1[Re-category<br/>with control<br/>owner]
```

The diff-impact gate is what forces this cadence: it compares latest to
last-read, and fails the build until an owner has reviewed the affected rows.
The gate does not make the judgement; it stops the process silently going stale.

### Cadence 2: annually, or on framework change

This one nothing automates, because the ISM did not change. A new PSPF, a
revised CPS 234, or a CIRMP amendment rewrites what the framework obligations
mean, and your cross-walk rules may no longer match that framework's intent.

The owner schedules **one pass a year**, or on announcement of a framework
change, to re-read the mapping rules and re-check each maps-to-basis against the
framework's current obligations. This is the pass that needs a calendar entry,
not a hope.

```mermaid
flowchart LR
    FW[Framework<br/>change] --> Go{Does it alter<br/>obligations?}
    Go -->|yes| R1[Re-read<br/>the rules]
    R1 --> R2[Check each<br/>basis<br/>still holds]
    Go -->|no| K1[Record + next]
```

## The versioning rule that makes it attestable

The key property you need to be able to point an auditor at is a **state**: the
release the map was validated against. Two rules keep that state honest:

- A mapping is only "reviewed" after an owner has read it. A release the diff
  produced but no one has read does **not** move the marker.
- The marker moves only in a defined event, the release review — **never as a
  side effect of running a report.**

This is the difference between a record an auditor can trust and a log that just
looks maintained.

## What moves the marker

The reviewed marker (which ISM release the map is current against) is the anchor
for the next diff. Because the tool derives SSP UUIDs and change lists
deterministically and a change reaches you only through a real review decision,
the marker only advances when you have actually done the work:

```mermaid
flowchart LR
    A[Anchor:<br/>validated<br/>release] --> D[Diff to latest]
    D --> E{Affected<br/>controls?}
    E -->|no| S[Stays: current]
    E -->|yes| V[Owner review]
    V --> M[Advance anchor]
```

## Where regulator feedback goes

ASD runs a feedback process on the ISM. When a control owner disagrees with a
mapping, or an ASD clarification changes how a control should be read, that goes
back into the ISM feedback form and onto the next review round. Keep a line in
the cross-walk notes saying which comment fed which row, so a future reader can
trace a mapping from the row back to the regulator exchange that informed it.

## The one sentence to hold onto

One named owner, two cadences (the quarterly ISM release, mechanical and gated;
the annual framework pass, judged and calendar-driven), and an advance-the-
marker rule that only moves on a real review — that is the whole governance.
What has been missing in most shops is the named owner and the calendar, not
the software.

<!-- pack-nav -->
---
**Previous:** [← 4. The quarterly diff: when the ISM changes](04-the-quarterly-diff.md) · **Next:** [6. What feels wrong, and the honest limits →](06-honest-limits.md)
<!-- /pack-nav -->
