# Ch. 3 — The baseline and the scaffold

**Hat: White (facts).**

This chapter is the first half of the workflow's machinery: taking the
catalogue's component-definition and turning it into the workbook you will
actually assess against. No testing has happened yet — that comes in the next
chapter. Here we make the baseline concrete and machine-checkable.

## Where the baseline lives

The baseline is the component-definition itself. `cloud-services-OSCAL` ships
one per surface:

- `kubernetes/kubernetes.component-definition.oscal.json` — 11 security
  domains, 138 hardening controls (126 CIS + 12 NSA/OWASP supplements);
- `aws/`, `azure/`, `gcp/` — the cloud service component definitions (hundreds
  of components each).

This pack demonstrates with the committed Kubernetes fixture
(`data/work/kubernetes-hardening.component-definition.json`) so every command
runs offline. Every command here behaves identically against the full catalogue
file — only the row count changes.

`validate` is the first gate: a conformant component-definition is one the
toolchain will render. It is also the moment you confirm the document is the
kind you think it is:

```bash
oscal-cli validate --file data/work/kubernetes-hardening.component-definition.json
```

```text
ok: data/work/kubernetes-hardening.component-definition.json is a conformant component-definition document
```

## `assess` renders the baseline as a scaffold

`assess` harvests every `implemented-requirements` entry into a row of a
workbook. Text form is your quick sanity check of scope — exactly how many
controls, in which domains, with which provenance:

```bash
oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json \
  --format text
```

```text
[Admission Controller] cis-1.2.10 (1.2.10) — Ensure that the --enable-admission-plugins parameter is set to a value that does not include AlwaysAdmit
[Admission Controller] cis-1.2.18 (1.2.18) — Ensure that the --insecure-port parameter is not set
[Admission Controller] sh-admission-001 (sh-admission-001) — Lightweight directory access protocol for admission rule review
[Secrets] cis-5.4.1 (5.4.1) — Prefer using Secrets as files over Secrets as environment variables
```

The xlsx form asks for an output path (a workbook is a binary; it cannot go to
a pipe):

```bash
oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json \
  --format xlsx --out /tmp/kubernetes-scaffold.xlsx
```

```text
wrote assessor scaffold workbook to /tmp/kubernetes-scaffold.xlsx (4 controls)
```

## The locked / editable split

Open the workbook and the first sheet's header row is:

```text
domain | control_id | source_id | source | control_description | implementation | evidence | assessor_finding | auditor_notes
```

- **Locked (catalogue facts, five columns):** `domain`, `control_id`,
  `source_id`, `source`, `control_description`. These come straight from the
  component-definition and are protected — you cannot accidentally edit the
  baseline while you record.
- **Editable (your judgement, four columns):** `implementation`, `evidence`,
  `assessor_finding`, `auditor_notes`. These start blank.
- **Constrained:** `assessor_finding` carries a drop-down of the closed status
  vocabulary (`Satisfied`, `Not Satisfied`, `Partially Satisfied`,
  `Not Assessed`), an error box if you type something else, and the sheet has
  row/column insert/delete protected.

That split is the honesty contract in worksheet form: the catalogue's facts are
fixed, the assessor's judgement is open, and the two can never silently
collide because the boundary between them is structural, not a convention.

## The scope you have actually created

After this chapter, you have a defensible, machine-checkable statement of
*what you plan to assess*: 4 controls across 2 domains, each with source
provenance, in a locked worksheet. You do **not** yet have any finding. The
next chapter is where that changes — when you test the running system and fill
in the judgement columns.

```mermaid
flowchart LR
    CD["component-<br/>definition<br/>(catalogue)"]
    V["validate<br/>conformant"]
    A["assess<br/>scaffold"]
    W["locked facts<br/>+ blank<br/>judgement"]
    CD --> V --> A --> W
```

<!-- pack-nav -->
---
**Previous:** [← Ch. 2 — The instance vs the catalogue](02-the-instance-boundary.md) · **Next:** [Ch. 4 — Recording a finding, and the round-trip →](04-recording-assessment.md)
<!-- /pack-nav -->
