# The assessment: plan, results and inheritance

The documents an assessment produces and what each one is allowed to claim.

## The assessment plan (`plan`)

An assessment-results document has to name the plan it responds to. `plan` issues
that plan — the system security plan being assessed and the controls in scope —
before the workbook goes out:

```bash
./bin/oscal-cli plan --controls data/work/meridian-mutual-controls.json \
  --system meridian --ssp ./meridian.ssp.json > meridian.assessment-plan.json

./bin/oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system meridian --input returned.xlsx --plan meridian.assessment-plan.json
```

`findings --plan` sets `import-ap` to the plan (a reference that resolves, not a
URN nobody serves) and refuses a workbook whose rows fall outside the plan's
scope — it fails, naming the control ids. Without `--plan` nothing changes.

The plan deliberately carries scope and nothing else: no tasks, assessment
platforms or evidence expectations, because this toolchain does not hold those
facts. Its remarks say so.

## IRAP round-trip

`matrix --irap --format xlsx` emits a **protected** workbook an IRAP assessor
can fill in without breaking the structure. The factual columns
(`control_id`, `label`, `title`, `statement`, `applicability`,
`essential_eight`) are locked; only `implementation`, `evidence`,
`assessor_finding` and `auditor_notes` are editable. The sheet blocks
insert/delete of rows, columns and sheets, `assessor_finding` carries a
drop-down of the status vocabulary (`Satisfied`, `Not Satisfied`,
`Partially Satisfied`, `Not Assessed`), and an `Instructions` sheet states the
contract. The workbook is a scaffold, never an assessment: it lists the
controls in scope and records the assessor's view, it does not assert
implementation.

```bash
./bin/oscal-cli matrix --irap --catalog testdata/ism-catalog-irap.json \
  --format xlsx --out scaffold.xlsx     # xlsx is a binary ZIP: --out is required
```

Send the workbook to the assessor. When it comes back populated, `findings`
ingests it back into an OSCAL **assessment-results** document you can commit
and preserve:

```bash
./bin/oscal-cli findings --catalog testdata/ism-catalog-irap.json \
  --system core-banking --input scaffold.xlsx --format json
# --format text prints a per-status summary
```

A row the assessor left without a determination produces no finding — OSCAL has only
`satisfied` and `not-satisfied`, and inventing either would assert something they did
not say. The control stays in `reviewed-controls`, and the result remarks record how
many were unassessed.

The AR document is deterministic (same input always produces the same bytes),
so it diffs cleanly across revisions; each finding's uuid is derived from the
system+control+component identity, so editing one cell updates only that
finding. The record carries an honesty note: it is the assessor's recorded
view of each control, not a certification.

Evidence is a label in the workbook. Point `--evidence-dir` at the artefacts and
each label becomes a machine-followable reference: the file whose name matches the
label (lower-cased, non-alphanumerics to dashes) is hashed, and the finding links
to it in `back-matter` with `sha256` and the file's date. The digest is stable
across machines; the date is the file's own modification time, so an evidence
run is reproducible in every field except `recorded-at` — which is a fact about
the file, not about the run. A label with no matching
file stays an *unverified reference* — the document says `assessor-recorded`
rather than inventing proof.

`--poam` turns the same workbook into the document the finding is only half of:
an OSCAL plan of action and milestones, one item per control the assessor did
not find satisfied, each carrying the control id, the assessor's status, their
evidence, and — when the workbook supplies them — the remediation owner and due
date (columns `owner` and `due`; both optional, and an item with neither is
still recorded rather than invented into a complete-looking plan). The findings reader fails closed
if the workbook is not a recognised scaffold, and maps columns by cell
reference so an auditor who leaves a cell blank cannot silently shift the
data.

The POA&M is a tracker, not a to-do list: each item is paired with a `risk`
carrying the model's own `status` (`open`), a `deadline` when the workbook's due
date is an ISO date — and no deadline when it is not, because "next quarter" is
a note, not an instant — and one `remediation` at `lifecycle: planned` naming the
owner. The item points at its risk with `related-risks`, which is what lets a
later response update the risk without touching the assessment it came from.

## Control inheritance

When `ssp --component-def` supplies a provider's definition, a control that
definition records is bound to **that component**, not to the system:

```json
"implemented-requirements": [{
  "control-id": "ism-1637",
  "by-components": [{
    "component-uuid": "<aws-kms uuid>",
    "implementation-status": { "state": "planned" },
    "props": [{ "name": "inheritance", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "inherited" }]
  }]
}]
```

The state stays the same non-assertive `planned` every requirement carries:
the component-definition records the control as *supported*, and this plan
records that claim without verifying it — the binding and the `inheritance`
prop carry the coverage signal, not an implementation assertion.

Everything else keeps the honest self-binding (`this-system`, `planned`) with a
description saying the plan does not characterise the implementation. Several
providers covering one control are all bound, ordered by component uuid, so the
output stays deterministic. The requirement's uuid is derived from (system,
control) and does not move when a provider is added; only the binding does.

The `inheritance` prop is namespaced because a bare prop name is constrained by
the model — the lesson that made every authored document invalid until it was
fixed.

An inherited control is the provider's to evidence, so `findings` can leave those
rows out — but only the SSP knows which they are, and the exclusion is reported
rather than silent:

```bash
./bin/oscal-cli findings --controls … --system meridian --input returned.xlsx \
  --ssp meridian.ssp.json --exclude-inherited
# note: excluded 1 inherited control(s): ism-0009
```

Without `--ssp` the flag is refused: a workbook cannot know what is inherited.

## What a document was computed from

Every `findings` run records its inputs by **digest**, not by path:

```json
"metadata": { "props": [
  { "name": "generator", "ns": "…/ns/au", "value": "oscal-cli dev" },
  { "name": "input-workbook", "ns": "…/ns/au", "value": "9f2c…" },
  { "name": "input-controls", "ns": "…/ns/au", "value": "41ab…" },
  { "name": "input-plan", "ns": "…/ns/au", "value": "7d0e…" }
] }
```

A path says where a file sat on one machine; a digest survives moving it and lets
a reader confirm they are looking at the same catalogue and workbook. Together
with `oscal-cli version` and the evidence digests, an assessment-results document
names its whole provenance chain without asserting anything about reality.

Back to the [README](../../README.md).
