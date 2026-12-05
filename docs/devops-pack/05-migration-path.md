# Ch. 5 — The migration path

**Hat: White (facts).**

Sooner or later someone hands you the legacy compliance store: a spreadsheet of
controls, a PDF policy review, notes in Confluence, maybe a Word document.
Extracting that into the machine-readable spine is your job, and it is the part
of the pipeline where a careless move creates load-bearing lies. This chapter
shows you the disciplined path: **extract → normalise → review → hand to the
plan.**

## The discipline in one picture

```mermaid
flowchart TD
    SRC["messy source:<br/>PDF, Excel,<br/>Word,<br/>Confluence"]
    ADAPT["per-format<br/>connector<br/>(xlsx / pdf)"]
    ROWS["uniform<br/>RawRow:<br/>source, system,<br/>control, status,<br/>owner, class,<br/>confidence"]
    NORM["legacy verb:<br/>normalise by<br/>confidence"]
    ACC["accepted rows<br/>-> plan / matrix"]
    Q["review queue:<br/>conflict / low<br/>confidence"]
    HUMAN["owner decides<br/>each queued<br/>row"]
    SRC --> ADAPT
    ADAPT --> ROWS
    ROWS --> NORM
    NORM --> ACC
    NORM --> Q
    Q --> HUMAN
    ACC --> SSP['ssp verb:<br/>build the<br/>plan']
    style ACC fill:#afc,stroke:#0a0
    style Q fill:#ffd,stroke:#aa0
```

Each connector parses the layout of *its* file type into a uniform row. The
`legacy` verb then does the two things that keep the migration honest: it
splits rows into **accepted** vs a **review queue** by a confidence threshold,
and it never silently merges a conflict.

## A migration, for real

The committed adapter rows describe three accepted items and one disputed one:

```bash
oscal-cli legacy --input data/work/adapter_rows.json
```

```text
accepted: 3   review queue: 1 (threshold 0.80)

accepted:
  acc  core-banking  ism-1405  Implemented
  acc  core-banking  ism-1507  Implemented
  acc  core-banking  ism-1508  Implemented

review queue (decide before any of these become load-bearing):
core-banking  ism-1405  Pending  conf=0.70 [CONFLICT]
```

Note what happened. `ism-1405` appears twice: the accepted list has it, and the
review queue has a *different* source (Confluence vs Excel) claiming a *different*
owner at confidence 0.70, flagged `[CONFLICT]`. The tool did not merge them. It
did not pick "the higher-confidence one" silently. It surfaced the disagreement
for a human to decide — because leaving that decision to a machine is how
migration turns claims into lies.

Where do accepted rows go? They become the control inventory the plan reads from:

```bash
oscal-cli legacy --input data/work/adapter_rows.json --format controls
```

```json
[
  {
    "id": "ism-1405",
    "title": "Control: ism-1405",
    "props": [ { "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" } ],
    "parts": null
  },
  {
    "id": "ism-1507",
    "title": "Control: ism-1507",
    "props": [ { "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" } ],
    "parts": null
  },
  {
    "id": "ism-1508",
    "title": "Control: ism-1508",
    "props": [ { "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" } ],
    "parts": null
  }
]
```

## The connectors

The repo ships two reference connectors so you can see the shape and adapt it:
`legacy --connector xlsx` and `legacy --connector pdf`. They read the committed
sample files, so you can run them offline. The PDF one:

```bash
oscal-cli legacy --connector pdf --input data/work/meridian-policy-review.pdf
```

```text
accepted: 8   review queue: 0 (threshold 0.80)

accepted:
  acc  core-banking  ism-0043  Partially
  acc  core-banking  ism-0141  Implemented
  acc  core-banking  ism-1405  Implemented
  acc  core-banking  ism-1507  Implemented
  acc  core-banking  ism-1508  Implemented
  acc  meridian-core ism-1784  Pending
  acc  meridian-core ism-1984  Planned
  acc  meridian-core ism-2000  Implemented
```

Read the honest caveat beside every extraction command: **a connector parses
the layout of its sample file.** When the client's file differs — different
column names, a merged header cell, a report format instead of a table — the
connector must be adjusted to that structure first. Connectors exist to be
adapted, not to be universal parsers. The deterministic normaliser and the
review gate are the portable parts every client shares; the extraction is
per-use-case.

## The two rules that keep migration honest

1. **Accepted rows feed the spine; queued rows do not become load-bearing.**
   The review queue exists so that a low-confidence or conflicting extraction is
   decided by a person before it reaches the plan, the matrix, or a finding.
2. **No silent merge.** A conflict is surfaced, never resolved by the tool.
   Extraction makes claims machine-readable; the review queue keeps them from
   becoming facts.

**Takeaway:** migration is not "import a spreadsheet and hope." It is extract →
normalise → a hard gate (accepted vs review queue) → human decides the queue →
accepted rows become the plan. Skip the gate and the migration stops being
honest. Chapter 8 runs this whole path end to end.

<!-- pack-nav -->
---
**Previous:** [← Ch. 4 — The component register and your infrastructure](04-components-and-iac.md) · **Next:** [Ch. 6 — What feels wrong, and the honest limits →](06-honest-limits.md)
<!-- /pack-nav -->
