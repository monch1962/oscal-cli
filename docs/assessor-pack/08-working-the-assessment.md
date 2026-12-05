# Ch. 8 — Working it: how to actually run an OSCAL-driven assessment

**Hat: Green (paths).**

This is the run sheet. Everything below runs **offline, against the committed
Meridian fixtures**, and every output block is the real output of the command
above it. Build the tool once (see the README), run the commands from the repo
root, and you will have exercised the whole assessor flow end to end in about
ten minutes — before the first real client engagement. It maps chapter by
chapter onto the discussion; each step says which chapter explained it.

The flow you are about to run:

```mermaid
flowchart TD
    A["1. validate the<br/>batch<br/>reads scope +<br/>boundary"] --> B["2. read the<br/>catalog<br/>(rules)"]
    B --> C["3. read the SSP<br/>and<br/>components<br/>(boundary, self-<br/>statement)"]
    C --> D["4. check<br/>component drift<br/>(scoping gaps)"]
    D --> E["5. receive the<br/>scaffold<br/>workbook"]
    E["6. fill in your<br/>findings"]
    E --> F["7. findings<br/>ingests it<br/>-> assessment-<br/>results JSON"]
    F --> H["8. prove results<br/>deterministic<br/>(they will be<br/>diffed)"]
    style F fill:#afc,stroke:#0a0
```

---

## Step 1 — Validate the batch you were handed

The client hands you files; you first confirm each is a well-formed document
of the claimed type. Structural conformance, not substance (chapters 1 and 3):

```bash
oscal-cli validate --file testdata/ism-catalog.json
```

```text
ok: testdata/ism-catalog.json is a conformant catalog document
```

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --profile "#ISM_PROTECTED" --format json > /tmp/meridian-ssp.json
oscal-cli validate --file /tmp/meridian-ssp.json
```

```text
ok: /tmp/meridian-ssp.json is a conformant system-security-plan document
```

Both pass: the catalog is a valid `catalog`, the SSP a valid
`system-security-plan`. Note that this says nothing about truth — it says the
shape is right.

## Step 2 — Read the rules (the catalog / scope)

List the controls in scope so you know what a complete assessment would cover.
The Meridian inventory carries 13 controls across the ISM baseline — the
exact set you will assess:

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json
```

```text
| Control | Label | Statement | Implementation | Evidence |
|---|---|---|---|---|
| ism-0009 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0043 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0141 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0718 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1405 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1507 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1508 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1634 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1784 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1984 | — | — | _(to complete)_ | _(to complete)_ |
| ism-2000 | — | — | _(to complete)_ | _(to complete)_ |
| ism-2072 | — | — | _(to complete)_ | _(to complete)_ |
| ism-2091 | — | — | _(to complete)_ | _(to complete)_ |
```

This is the list you will assess — the scope, as data. (The scaffold you fill
in step 5 is generated from exactly these rows; the Statement column is blank
here because the adapted inventory does not carry the ISM's statement prose —
point `--catalog` at the raw resolved baseline and the real ASD statement text
appears.)

## Step 3 — Read the boundary (the SSP + its components)

Confirm which system and which named assets are inside the boundary. The SSP's
`import-profile` says `#ISM_PROTECTED`; `system-components` names the assets a
finding can bind to (chapters 2 and 3):

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" --profile "#ISM_PROTECTED" \
  --components "core-banking-app=00000000-0000-4000-8000-000000000001@terraform-address:aws:ecs:service/core-banking-app,core-banking-db=00000000-0000-4000-8000-000000000002@terraform-address:aws:rds:db/core-banking-db-v2" \
  --format json
```

Read the emitted `system-implementation`: the system comes first (OSCAL requires
a component for every implemented-requirement), then the named assets, each with
a stable uuid and its `terraform-address` prop:

```json
"system-implementation": {
  "remarks": "System security plan for core-banking.",
  "components": [
    {
      "uuid": "…", "type": "this-system", "title": "core-banking",
      "description": "System security plan for core-banking.",
      "status": { "state": "under-development" }
    },
    {
      "uuid": "00000000-0000-4000-8000-000000000001", "type": "component",
      "title": "core-banking-app", "description": "core-banking-app",
      "status": { "state": "under-development" },
      "props": [ { "name": "terraform-address", "value": "aws:ecs:service/core-banking-app" } ]
    },
    {
      "uuid": "00000000-0000-4000-8000-000000000002", "type": "component",
      "title": "core-banking-db", "description": "core-banking-db",
      "status": { "state": "under-development" },
      "props": [ { "name": "terraform-address", "value": "aws:rds:db/core-banking-db-v2" } ]
    }
  ]
}
```

This is the boundary you assess: `core-banking-app` and `core-banking-db`,
each a stable uuid with IaC provenance — the assets a finding can bind to
rather than the whole system.

## Step 4 — Check the component register against IaC (scoping gaps)

Before you commit to a scope, see whether the governed components match what
infrastructure actually declares. A gap here is a scoping question (chapter 3):

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
```

```text
stale: 3, unmapped: 2, changed: 0
  - core-banking-db   (address: aws:rds:db/core-banking-db)   (in register, absent from IaC)
  - fraud-models      (address: aws:sagemaker:endpoint/fraud-models)  (in register, absent from IaC)
  - retired-iam       (in register, absent from IaC)
  + core-banking-db-v2  (address: aws:rds:db/core-banking-db-v2)  (in IaC, not in register)
  + new-risk-engine     (address: aws:lambda:function/new-risk-engine)  (in IaC, not in register)
```

The signal names `new-risk-engine` as infrastructure-as-code reporting an
asset the governing register has not adopted. Ask the client: "Is
`new-risk-engine` in scope?" — a machine-backed scoping question you would
otherwise have had to discover mid-assessment.

## Step 5 — Generate the scaffold workbook you will fill

The client generates the protected workbook from the baseline (chapter 4). As
the assessor you receive it; as an exercise, generate it yourself:

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json \
  --format xlsx --out /tmp/assessor-scaffold.xlsx
```

```text
wrote IRAP scaffold workbook to /tmp/assessor-scaffold.xlsx
```

The workbook: locked factual cells, editable `implementation`, `evidence`,
`assessor_finding`, `auditor_notes`, and a status drop-down. This is the
interface you fill. (For this exercise the committed filled copy at
`data/work/meridian-irap-scaffold-filled.xlsx` stands in for what you produce.)

## Step 6 — Record your findings

You test each control and record the outcome: `implementation` (what the
system says it does), `evidence` (what you accepted), `assessor_finding` (one
of the four statuses from the drop-down). The committed filled workbook shows
the shape an assessor's completed file takes — four assessed controls, the
rest left `Not Assessed`. It records, for example: ism-0009 `Satisfied` with
evidence "Board minutes 2026-Q3", ism-0043 `Not Satisfied` with the gap on
cloud provider reporting timings, ism-1405 `Partially Satisfied` on SIEM
coverage, and ism-2072 `Not Assessed` (AI model store not yet
non-executable). A blank status stays `Not Assessed` — never fabricated.

## Step 7 — Your findings return as OSCAL JSON

Return the workbook; the client ingests it into `assessment-results`:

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

The machine form is the durable record — your findings as an OSCAL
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
          { "include-controls": [ { "control-id": "ism-0009" }, { "control-id": "ism-0043" }, "..." ] } ] },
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
          // findings 2-13 elided: ism-0043 through ism-2091, same shape
        ]
      }
    ]
  }
}
```

This is what your judgement becomes: structured, linked to the control, and
carrying the honesty note that it is your recorded view, not a certification.

## Step 8 — Prove your results are deterministic (they will be diffed)

The property that makes your findings long-term evidence is **determinism**:
ingesting the same workbook twice yields byte-identical JSON. Test it — run
the ingestion twice and compare:

```bash
oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx \
  --format json > /tmp/ar-a.json
oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx \
  --format json > /tmp/ar-b.json
cmp /tmp/ar-a.json /tmp/ar-b.json && echo "IDENTICAL: results are deterministic"
```

```text
IDENTICAL: results are deterministic
```

This is what makes the results *diffable*: because unchanged input gives
unchanged bytes, next quarter's assessment can be compared against this one
with a machine-named change set (`oscal-cli diff`), not an eyeballed
eye-strain. One honest caveat about scope: the `validate` verb in this
toolchain checks the two document types the pipeline fully reads — `catalog`
and `system-security-plan`. It does not (yet) recognise `assessment-results`;
determinism above is the check that matters for your results, and the AR's
structure is pinned by the deterministic writer that emits it.

The completed ecosystem now holds catalog + profile + SSP + assessment-results
— the spine is closed, and every artefact in chapter 5 derives from it. A
future quarter's assessment diff is a command away.

---

## The ten-minute rehearsal, at a glance

```bash
# 1-3. read the batch
go build -o bin/oscal-cli ./cmd/oscal-cli && export PATH="$PWD/bin:$PATH"
oscal-cli validate --file testdata/ism-catalog.json
# 4. scoping gap
oscal-cli components --register data/work/meridian-components.json --state data/work/meridian-iac-state.json
# 5-7. the round-trip
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json --format xlsx --out /tmp/scaffold.xlsx
oscal-cli findings --controls data/work/meridian-mutual-controls.json --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx --format text
oscal-cli findings --controls data/work/meridian-mutual-controls.json --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx --format json
# 8. determinism (results will be diffed)
oscal-cli findings --controls data/work/meridian-mutual-controls.json --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx --format json > /tmp/ar-a.json
oscal-cli findings --controls data/work/meridian-mutual-controls.json --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx --format json > /tmp/ar-b.json
cmp /tmp/ar-a.json /tmp/ar-b.json && echo "IDENTICAL: results are deterministic"
```

Run that once against the fixtures and you have internalised the full loop:
read the rules and boundary, spot the scoping gaps, generate and receive the
scaffold, fill it, watch it become `assessment-results`, and prove the results
are deterministic so they can be diffed next quarter. Nothing in the list is
new-fangled labour — it is the same assessment, with the recording and the
propagation handled as data around you.

## Getting the report out

The assessment-results document is the record; the client gets a report. One
verb produces it from the same model, so the summary, the exceptions table and
the appendix cannot disagree:

```bash
oscal-cli report --ar meridian.assessment-results.json \
  --client "Example Client Pty Ltd" --marking PROTECTED --format docx \
  --brand report/brand/standard/brand.json --out meridian-report.docx
oscal-cli report --ar meridian.assessment-results.json --format pdf \
  --brand report/brand/standard/brand.json --out meridian-report.pdf
```

Branding is a pack of three files in the repo (`report/brand/<pack>/`): the
reference `.docx` carries styles and the firm's or client's logo, and the layout
template carries structure. A client pack is a copy of the directory, so a new
client's colours and logo do not need a code change. `report --doctor` says
whether the machine can render PDF (LibreOffice for exact DOCX fidelity, a
Chromium browser otherwise).

Two rules worth knowing in front of a client: **undetermined is not a failure** —
it is scope the assessor did not reach, counted and listed in the appendix — and
the report carries a fixed notice instead of an opinion. If a client asks "does
this say we comply?", the answer is that the report records what was observed.

### Optional columns the tool reads

Beyond the assessor's finding, the workbook may carry remediation and risk
columns. They are optional — a workbook without them reads exactly as before —
and when present they travel into the assessment-results document as namespaced
props (`au:owner`, `au:due`, `au:severity`, `au:likelihood`, `au:impact`), so the
document a client receives names who owns the fix, by when, and how bad it is:

| Column (any of these spellings) | Prop |
|---|---|
| `owner`, `remediation owner`, `action owner` | `au:owner` |
| `due`, `due date`, `target date` | `au:due` |
| `severity`, `risk rating`, `rating` | `au:severity` |
| `likelihood`, `probability` | `au:likelihood` |
| `impact`, `consequence` | `au:impact` |

The report shows them in the exceptions table. If a workbook records none, the
column is empty rather than filled with a default: the tool does not invent a
severity, because a rating nobody made is worse than a blank.

## What is overdue, and who owns it

The POA&M carries the deadline and the owner, so the short list is one command:

```bash
oscal-cli overdue --poam meridian.poam.json --as-of 2026-06-30
```

It prints the risks past their deadline, most late first, with owner, severity
and days late. It exits 1 when anything is late, so a weekly job can fail on it.
`--as-of` defaults to today (or to `SOURCE_DATE_EPOCH` when set), and the date
used is printed — a report that does not say what it judged against is a guess.

## A previous assessor's documents

If the client already has an assessment in Word, Excel, PDF or Markdown, the
extraction prompt in [`docs/prompts/legacy-extraction.v1.md`](../prompts/legacy-extraction.v1.md)
recovers the control-level facts into JSON: one row per claim, each with a
verbatim quote and a location. It runs on a local model, and every row is
reviewed before it becomes part of the record — the model finds the sentence,
the assessor decides what it means.

<!-- pack-nav -->
---
**Previous:** [← Ch. 7 — What this buys you](07-benefits.md) · **Next:** [Appendix — Glossary for the assessor →](appendix-glossary.md)
<!-- /pack-nav -->
