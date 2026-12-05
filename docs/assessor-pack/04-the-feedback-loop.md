# Ch. 4 — The feedback loop: your findings become JSON

**Hat: White (facts).**

This is the chapter the "OSCAL-driven assessment" turns on. It explains the
one genuinely new mechanical step between you and a client running this
toolchain: **you record your findings in an Excel template, and the client's
tooling ingests that workbook back into a new OSCAL JSON payload** — the
`assessment-results` document. You are not asked to write JSON by hand. You
are asked to fill a spreadsheet you are used to filling, in a specific
protected shape, and the conversion to OSCAL happens for you.

## The loop in one picture

```mermaid
flowchart LR
    subgraph C["Client side"]
        SCAFF["matrix -- irap<br/>-- format<br/>xlsx<br/>a protected<br/>scaffold<br/>workbook"]
        GEN["exactly the<br/>control rows<br/>from the<br/>baseline"]
    end
    subgraph YOU["Your<br/>assessment"]
        FILL["you fill<br/>implementation,<br/>evidence,<br/>assessor_<br/>finding"]
        ATTACH["you attach<br/>evidence<br/>per finding"]
    end
    subgraph BACK["Client side, after<br/>you return it"]
        ING["findings --<br/>input wb. xlsx<br/>ingests the<br/>workbook"]
        AR["assessment-<br/>results JSON<br/>your findings,<br/>as data"]
        DIFF["deterministic<br/>uuids:<br/>diffable year<br/>over year"]
    end
    SCAFF --> GEN --> FILL --> ATTACH
    FILL --> YOURETURN["you return the<br/>workbook"]
    YOURETURN --> ING --> AR --> DIFF
    style FILL fill:#ffd,stroke:#aa0
    style AR fill:#afc,stroke:#0a0
```

Two directions matter, and they reuse the same tools:

- **The scaffold** comes *from* the baseline as a protected workbook the client
  generates with `matrix --irap --format xlsx`.
- **The ingestion** reads your filled workbook back into `assessment-results`
  with `findings --input workbook.xlsx`.

## Step 1 — you receive a protected workbook, not a blank sheet

The client generates a protected Excel scaffold — one row per in-scope control,
with the factual columns **locked** so the structure cannot be broken by an
errant keystroke, and the columns you are expected to fill **left editable**:

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json \
  --format xlsx --out meridian-irap-scaffold.xlsx
```

```text
wrote IRAP scaffold workbook to meridian-irap-scaffold.xlsx
```

What the workbook contains:

- **Locked (you read, may not change):** `control_id`, `label`, `title`,
  `statement`, `applicability`, `essential_eight`.
- **Editable (you fill):** `implementation`, `evidence`, `assessor_finding`,
  and `auditor_notes`.
- **A drop-down on `assessor_finding`** constrained to the four statuses the
  ingestion understands: `Satisfied`, `Not Satisfied`, `Partially Satisfied`,
  `Not Assessed`.
- An `Instructions` sheet stating the contract, including the boundary that
  "this records the assessor's view; it does not assert implementation or
  certification."

Here is the layout at a glance, drawn the way the workbook actually looks — the
field names across the top, two sample rows of assessment beneath. The green
panel is the six locked facts you read; the amber panel is the four columns
that are yours to fill:

```mermaid
flowchart LR
  HA["control_id"] --- HB["label"] --- HC["title"] --- HD["statement"] --- HE["applicability"] --- HF["essential_<br/>eight"] --- HG["implementation"] --- HH["evidence"] --- HI["assessor_<br/>finding"] --- HJ["auditor_notes"]
  A1["ism-0009"] --- B1["SR-09"] --- C1["Supplementary<br/>security<br/>controls"] --- D1["identifies<br/>supplementary<br/>controls"] --- E1["PROTECTED"] --- F1["ML2"] --- G1["Board<br/>confirms<br/>controls"] --- H1["Board<br/>minutes<br/>2026-Q3"] --- I1["Satisfied"] --- J1["·"]
  A2["ism-0043"] --- B2["SR-43"] --- C2["Incident<br/>response<br/>plan"] --- D2["describes<br/>the incident<br/>response"] --- E2["PROTECTED"] --- F2["ML2"] --- G2["Controller<br/>procedures<br/>not verified"] --- H2["·"] --- I2["Not<br/>Satisfied"] --- J2["Follow up<br/>on<br/>evidence"]
  linkStyle default stroke:none
  style HA fill:#dee,stroke:#395
  style HB fill:#dee,stroke:#395
  style HC fill:#dee,stroke:#395
  style HD fill:#dee,stroke:#395
  style HE fill:#dee,stroke:#395
  style HF fill:#dee,stroke:#395
  style HG fill:#ffd,stroke:#a80
  style HH fill:#ffd,stroke:#a80
  style HI fill:#ffd,stroke:#a80
  style HJ fill:#ffd,stroke:#a80
  style A1 fill:#dee,stroke:#395
  style B1 fill:#dee,stroke:#395
  style C1 fill:#dee,stroke:#395
  style D1 fill:#dee,stroke:#395
  style E1 fill:#dee,stroke:#395
  style F1 fill:#dee,stroke:#395
  style G1 fill:#ffd,stroke:#a80
  style H1 fill:#ffd,stroke:#a80
  style I1 fill:#ffd,stroke:#a80
  style J1 fill:#ffd,stroke:#a80
  style A2 fill:#dee,stroke:#395
  style B2 fill:#dee,stroke:#395
  style C2 fill:#dee,stroke:#395
  style D2 fill:#dee,stroke:#395
  style E2 fill:#dee,stroke:#395
  style F2 fill:#dee,stroke:#395
  style G2 fill:#ffd,stroke:#a80
  style H2 fill:#ffd,stroke:#a80
  style I2 fill:#ffd,stroke:#a80
  style J2 fill:#ffd,stroke:#a80
```

The green cells are locked (read only); the amber cells are where your
assessment is recorded. The `·` marks cells the sample rows leave blank — a
blank `evidence` or `assessor_finding` is a legitimate state, not an error.
Above the scaffold sit two more sheets: `Instructions` is locked (it states
exactly which cells you may edit and the boundary), and `Notes` is free-form
for your working notes.

Why lock it? Because the ingestion parses the workbook **by column reference**.
If the assessor could insert a row or delete a column, every cell below the
edit would silently shift onto the wrong control and the finding would be
misattributed. The protection — which Excel honours, though it is a UI
convention, not cryptography — keeps the columns where the ingester expects
them, and the ingester additionally fails *closed* if the header row is not
recognised.

```mermaid
flowchart LR
    WC["Workbook rows,<br/>one per control"] --> MAP["columns<br/>mapped<br/>by cell<br/>reference"]
    MAP --> BLANK{"a cell blank?"}
    BLANK -- "no" --> COR["row read as-is"]
    BLANK -- "yes" --> SKIP["that cell stays<br/>absent,<br/>row survives"]
    MAP -. "header row<br/>missing /<br/>control id out of<br/>scope" .-> FAIL["error: fail closed"]
    style FAIL stroke:#c33,stroke-width:2px
```

## Step 2 — you record what you found

You assess exactly as you always have — test the control, weigh the evidence,
judge the status — and you put the outcome into the workbook:

- `implementation` — what the system told you it does for this control;
- `evidence` — what you accepted as evidence;
- `assessor_finding` — your chosen status from the drop-down;
- `auditor_notes` — your working notes, which the ingester ignores.

Did you not assess a control? Leave `assessor_finding` blank — it ingests as
`Not Assessed`, never as a fabricated pass or fail. The ingester is
deliberately conservative: an unknown status value is preserved verbatim or
backed off to `Not Assessed`; it is never rewritten into a lie.

## Step 3 — the workbook comes back as JSON

Hand the filled workbook back; the client ingests it:

```bash
oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx \
  --format text
```

```text
total findings: 13
assessor status counts:
  Satisfied: 1
  Partially Satisfied: 1
  Not Satisfied: 1
  Not Assessed: 10
```

The machine-readable form is the durable record — an OSCAL
`assessment-results` document:

```bash
oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx \
  --format json
```

```json
{
  "assessment-results": {
    "uuid": "e5829d16-8bef-46a6-aa60-4670c656e5da",
    "metadata": { "title": "Assessment results", "last-modified": "1970-01-01T00:00:00Z", "version": "1", "oscal-version": "1.2.3" },
    "import-ap": { "href": "urn:oscal-cli:assessment-instrument" },
    "results": [
      {
        "uuid": "c0d72e5d-0f7b-42b2-87fc-00f281c67b85",
        "title": "Assessment results",
        "description": "Assessment results recorded for meridian.",
        "start": "1970-01-01T00:00:00Z",
        "reviewed-controls": { "control-selections": [
          { "include-controls": [ { "control-id": "ism-0009" } ] } ] },
        "remarks": "Records the assessor's recorded view of each control; it does not assert implementation or certification.",
        "findings": [
          {
            "uuid": "e5f142cd-09b1-4824-8f5c-d7a8d84a7deb",
            "title": "Finding for ism-0009",
            "description": "Board confirms supplementary controls for each system's PII interfaces.",
            "props": [
              { "name": "evidence", "value": "Board minutes 2026-Q3" },
              { "name": "assessor-status", "value": "Satisfied" }
            ],
            "target": { "type": "objective-id", "target-id": "ism-0009",
                       "status": { "state": "satisfied" } }
          }
        ]
      }
    ]
  }
}
```

A committed, filled copy of the workbook lives at
`data/work/meridian-irap-scaffold-filled.xlsx` so every command in this chapter
runs offline as written.

## Why the AR document is worth more than your marked-up workbook

Three properties turn your findings from a document into *data*:

- **Each finding's uuid is deterministic** — derived from the system + control
  (and, where you bind one, the component) identity. Re-ingesting an unchanged
  workbook yields identical bytes; editing one cell changes only that finding.
  Next quarter's re-assessment can be **diffed** against this one line-by-line,
  instead of two spreadsheets eyeballed side by side.
- **The boundary holds inside the round-trip.** The AR carries an explicit note
  that it records the assessor's view and does not assert implementation or
  certification. Your chosen status is preserved verbatim; nothing re-derives
  a pass/fail from it.
- **It feeds everything downstream.** Chapter 5 shows how your AR JSON, with
  the other teams' JSON, drives the reports stakeholders read — with no one
  re-keying what you wrote.

## The honest framing you should keep

You never touch OSCAL JSON directly in this loop. You fill the same kind of
spreadsheet you have always filled; the conversion to structured data happens
around you. What you gain is not a new filing chore — it is that your
judgement stops being a static memo and starts being a linked, diffable,
re-usable record that *the same software* turns into whatever the next
audience needs. The Excel template is the interface; OSCAL JSON is the
underlying truth; and your role — the human judgement — has not moved an inch.

## What you actually remember from this chapter

1. **Scaffold in, filled workbook back, `assessment-results` JSON out.**
2. **You fill `implementation`, `evidence`, `assessor_finding`; the rest is locked.**
3. **Blank `assessor_finding` becomes `Not Assessed`, never a lie.**
4. **Deterministic uuids make your results diffable year over year.**
5. **The workbook is the interface; you never hand-write OSCAL JSON.**
6. **It records your view; it does not certify.**

<!-- pack-nav -->
---
**Previous:** [← Ch. 3 — The JSON you are given](03-the-json-you-receive.md) · **Next:** [Ch. 5 — Artefact generation: one set of JSONs, many tellings →](05-artefact-generation.md)
<!-- /pack-nav -->
