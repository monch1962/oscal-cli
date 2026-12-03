# OSCAL for instance-level cloud and Kubernetes assessment

A walkthrough pack for anyone who uses **OSCAL-cli** and **cloud-services-OSCAL**
together to assess the security of a *specific* cloud or Kubernetes deployment —
your account, your cluster, a client's estate — at the instance level.

It is written for a security assessor or engineer who wants to turn the hardening
catalogues into a defensible, machine-checkable assessment record: baseline
(scoped controls with provenance) → scaffold (locked workbook) → your judgement
(recorded against the live system) → a committed, diffable record. It assumes
you can operate the two repositories and know how to test a running system; it
does not assume you know OSCAL.

## The one rule

The catalogues **describe what a component can support**. Nothing in either
repository, and nothing in this pack, asserts that any live system satisfies
a control. The tools record and relate; **you judge**. A scaffold, a workbook,
and a recorded finding are all data — none of them is a certification. If a chapter
ever reads as if the toolchain assessed your deployment, read it again: that is
the human's job and the tools say so out loud.

## The pack as a flow

```mermaid
flowchart LR
    B["0 framing<br/>the boundary"]
    M["1-2 models +<br/>boundary in<br/>the instance"]
    S["3-4 baseline,<br/>scaffold,<br/>record"]
    L["5-6 drift +<br/>honest limits"]
    Y["7 benefits"]
    W["8 whole flow,<br/>paste-and-run"]
    B --> M --> S --> L --> Y --> W
    style W fill:#afc,stroke:#0a0
```

Chapters 0–5 are the facts and the boundary; 6 and 7 are the limits and the
concrete gains; 8 is the one to keep open while you actually work.

## How to use this pack

- **Building and running offline:** everything runs against fixtures committed
  to this repo, no network needed. Build once, then run the commands from the
  repo root:

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"        # so the docs' `oscal-cli` commands resolve
```

- **First pass:** read the chapters in order on a single sitting, roughly an
  hour. Chapters 0–5 are the facts; 6 is the honest limits; 7 the benefits;
  8 the whole flow to keep open while you work.
- **Alongside the other packs:** this pack is the glue for the *instance*.
  The [assessor pack](../assessor-pack/README.md) covers the IRAP / ISM
  round-trip in depth; the [devops pack](../devops-pack/README.md) operates the
  toolchain. Cross-reference where each chapter points.

## The chapters

| # | Hat | Chapter | You will be able to |
|---|---|---|---|
| 0 | Blue | [What this pack is for, and what it must never claim](00-framing.md) | See the boundary and the method in one picture |
| 1 | White | [The OSCAL documents you will meet](01-oscal-documents.md) | Name the four document types and how a component-definition differs from a catalog |
| 2 | White | [The instance vs the catalogue](02-the-instance-boundary.md) | Say exactly where a running system stops being the catalogue |
| 3 | White | [The baseline and the scaffold](03-baseline-and-scaffold.md) | Render `component-def` → `assess` and read the locked/editable split |
| 4 | White | [Recording a finding, and the round-trip](04-recording-assessment.md) | Fill the scaffold honestly, and know what does and does not flow into `assessment-results` |
| 5 | White | [The living surface: drift against IaC](05-components-drift.md) | Read the `components` register-vs-IaC signal on your instance |
| 6 | Red + Black | [What feels wrong, and the honest limits](06-honest-limits.md) | Separate real limits from new-tool discomfort |
| 7 | Yellow | [What this buys you](07-benefits.md) | Name the concrete, mechanism-backed gains |
| 8 | Green | [Working the whole instance assessment offline](08-working-the-flow.md) | Run baseline, scaffold, drift, record end to end |

A one-page glossary of the terms used throughout sits at
[`appendix-glossary.md`](appendix-glossary.md).

## The catalogue side

The working baseline for the cloud service and Kubernetes catalogues lives in
[`cloud-services-OSCAL`](https://github.com/monch1962/cloud-services-oscal):
AWS, Azure and GCP component definitions plus a Kubernetes hardening
component-definition built from the CIS Kubernetes Benchmark v2.0, the
kubernetes.io Security Checklist, NSA/CISA Kubernetes Hardening Guidance, and
OWASP. This pack uses a committed fixture with the same shape so every command
runs offline; swap the fixture path for the full catalogue file to assess the
real thing.