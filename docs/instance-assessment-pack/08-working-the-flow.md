# Ch. 8 — Working the whole instance assessment offline

**Hat: Green (the whole flow, paste-and-run).**

This is the chapter to keep open while you work. Every command runs offline
against fixtures committed to this repo, and every shown output is the real
output of the real binary — verified, not hand-composed. Build once, then run
from the repo root:

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"
```

The demo instance is a fictional cluster assessed against the committed
Kubernetes hardening fixture (`data/work/kubernetes-hardening.component-definition.json`),
a truncated slice of the cloud-services-OSCAL Kubernetes catalogue's shape.

Here is the whole workflow in one picture — the numbers match the steps below:

```mermaid
flowchart LR
    V["1 validate<br/>baseline<br/>conformant"]
    A["2 assess<br/>text scope"]
    X["3 assess<br/>xlsx<br/>scaffold"]
    D["4 components<br/>drift<br/>signal"]
    T["5 you test<br/>the live<br/>system"]
    R["6 commit<br/>the filled<br/>workbook"]
    CD["component-<br/>definition<br/>(fixture)"]
    CD --> V --> A --> X
    A -. "re-scope" .-> D
    D -. "fresh" .-> A
    X --> T --> R
    style T fill:#ffd,stroke:#aa0
    style R fill:#afc,stroke:#0a0
    style CD fill:#afc,stroke:#0a0
```

The green nodes are the toolchain producing baseline, scaffold and record; the
amber node is the one the tools never touch — you testing. The dotted loop in
step 4 keeps the scope honest against the IaC surface before you commit to a
stale boundary.

## 1. Confirm the baseline is the document you think it is

```bash
oscal-cli validate --file data/work/kubernetes-hardening.component-definition.json
```

```text
ok: data/work/kubernetes-hardening.component-definition.json is a conformant component-definition document
```

## 2. See the scope as plain text

```bash
oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json --format text
```

```text
[Admission Controller] cis-1.2.10 (1.2.10) — Ensure that the --enable-admission-plugins parameter is set to a value that does not include AlwaysAdmit
[Admission Controller] cis-1.2.18 (1.2.18) — Ensure that the --insecure-port parameter is not set
[Admission Controller] sh-admission-001 (sh-admission-001) — Lightweight directory access protocol for admission rule review
[Secrets] cis-5.4.1 (5.4.1) — Prefer using Secrets as files over Secrets as environment variables
```

## 3. Render the scaffold for the assessor

```bash
oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json \
  --format xlsx --out /tmp/kubernetes-scaffold.xlsx
```

```text
wrote assessor scaffold workbook to /tmp/kubernetes-scaffold.xlsx (4 controls)
```

Open it: five locked factual columns, four blank editable judgement columns,
`assessor_finding` constrained by drop-down, sheet insert/delete protected.
This is the baseline your assessment tests against.

## 4. Check the living surface before you commit to a stale boundary

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
```

```text
stale: 3, unmapped: 2, changed: 0
  - core-banking-db  (address: aws:rds:db/core-banking-db)  (in register, absent from IaC)
  - fraud-models     (address: aws:sagemaker:endpoint/fraud-models)  (in register, absent from IaC)
  - retired-iam      (in register, absent from IaC)
  + core-banking-db-v2  (address: aws:rds:db/core-banking-db-v2)  (in IaC, not in register)
  + new-risk-engine  (address: aws:lambda:function/new-risk-engine)  (in IaC, not in register)
```

## 5. You test the running system and fill the judgement columns

The step no tool in this repo performs. Inspect your cluster, verify `cis-1.2.10`
etc., and record `implementation`, `evidence`, and an `assessor_finding` from
the drop-down for every row. Nothing in the toolchain will do this for you.

## 6. Commit the assessment record

The populated workbook is data. Commit it beside the baseline and the catalogue
version you assessed against, so next quarter's re-assessment diffs cleanly.

## What this flow does and does not do — the closing honesty check

Everything above ran offline, against committed data, and produced a real,
machine-checkable record of an *assessment boundary* and *your* recorded
judgement. It did **not**:

- connect to any live system or produce a control score;
- declare the **full** 138-control hardening catalogue into
  `assessment-results` (its owning catalog — a cloud-services-OSCAL artefact —
  has not shipped; see chapter 4);
- assert that any control is satisfied.

What it *did* close, offline, with a committed artifact: the fixture baseline
now round-trips into `assessment-results` via `findings --catalog
data/work/kubernetes-hardening.catalog.oscal.json` (chapter 4 proves the full
command and its output). Write the AR beside the assessed project or into its
compliance report — never into this repo, which ships the tooling, not anyone's
assessment results.

If the controls you must report against the ISM, use the ISM-aligned flow
(`matrix --irap` → fill → `findings`) documented in the
[assessor pack](../assessor-pack/04-the-feedback-loop.md) for controls whose
ids match a catalog. The flows share the same principle: the toolchain renders
a scaffold and records a view; the human tests and judges. That is the boundary
this whole pack exists to keep sharp.

<!-- pack-nav -->
---
**Previous:** [← Ch. 7 — What this buys you](07-benefits.md) · **Next:** [Glossary →](appendix-glossary.md)
<!-- /pack-nav -->
