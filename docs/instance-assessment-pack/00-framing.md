# Ch. 0 — What this pack is for, and what it must never claim

**Hat: Blue (framing).**

You have two OSCAL tools that work well together and a job to do: assess the
security of a *specific* cloud or Kubernetes deployment — your account, your
cluster, a client's estate — and end up with findings you can defend and
re-issue later. This pack is the walkthrough for that job.

It is written for someone who has both repositories available:

- **cloud-services-OSCAL** — the machine-readable catalogues: per-service
  component definitions for AWS, Azure and GCP, plus a Kubernetes hardening
  component definition built from the CIS Kubernetes Benchmark v2.0, the
  kubernetes.io Security Checklist and NSA/CISA Kubernetes Hardening Guidance.
- **OSCAL-cli** — the toolchain that turns those catalogues into assessor
  workbooks, feeds them into system security plans, and records drift between a
  governed component register and your infrastructure-as-code.

The job is **instance-level**: you are not asked to review the catalogue. You
are asked to test *a running thing* — a real cluster, a real account, a real
workload — and record what you found. The catalogue is your *baseline* (what
controls are in scope and that each component can support). You are the judge
of whether the live instance meets them.

## The one rule this pack is built around

> The catalogues **describe what a component can support**. Nothing in either
> repository, and nothing in this pack, asserts that any live system *satisfies*
> a control. The only thing that can say a control is satisfied is a person who
> tested the running system and recorded the finding. The tools record and
> relate; you judge.

That sentence is not a disclaimer at the back. It is the operating model of the
whole workflow in this pack. Every command that follows produces:
a baseline, a scaffold, or a recorded finding. None of them ever produces a
green stamp.

## What you can do with just these two tools

The honest shape of instance-level assessment with the catalogue + toolchain is:

1. **Scope** — pick the catalogue slice that covers the systems you are
   assessing (a Kubernetes hardening baseline, or the cloud service components
   in scope).
2. **Render a scaffold** — `assess` turns the component-definition's
   implemented-requirements into a locked workbook whose factual columns
   (domain, control-id, source, description) are fixed and whose judgement
   columns (implementation, evidence, assessor_finding, auditor_notes) are
   blank and editable, with the assessor_finding status constrained to a
   closed vocabulary.
3. **Test the instance** — you, the assessor, examine the live system against
   each control in scope and fill the workbook. This is the part no tool in
   this repo does, and no tool in this repo claims to do.
4. **Record and re-run** — the populated workbook, and the OSCAL
   assessment-results documents derived from the mapped ISM flow, become data
   you can commit, diff next quarter, and defend.

## What this pack is NOT

- **Not a claims pack.** It does not say "run this and your cloud is secure."
  It says "run this and you have a defensible, machine-checkable scaffold of
  what you assessed and what you found."
- **Not a replacement for the other packs.** It cross-references the assessor
  pack (records against IRAP scaffolds) and the devops pack (operates the
  toolchain). This pack is the glue for the *instance* — where the catalogue
  meets a real deployment.
- **Not a full list of every catalogue component.** The cloud-service
  catalogues carry hundreds of components; demonstrating all of them here would
  be noise. The pack uses the committed Kubernetes hardening fixture so every
  command runs offline and its output is the real output.

## How to read this pack

The chapter order is the workflow order:

| # | Hat | Chapter | What you get |
|---|---|---|---|
| 0 | Blue | This framing | The boundary and the method in one picture |
| 1 | White | [The OSCAL documents you will meet](01-oscal-documents.md) | The four document types and how a component-definition differs from a catalog |
| 2 | White | [The instance vs the catalogue](02-the-instance-boundary.md) | Exactly where a running system stops being the catalogue |
| 3 | White | [The baseline and the scaffold](03-baseline-and-scaffold.md) | `component-def` → `assess`; the workbook's locked/editable split |
| 4 | White | [Recording a finding, and the round-trip](04-recording-assessment.md) | Filling the scaffold; what feeds back into assessment-results and what does not |
| 5 | White | [The living surface: drift against IaC](05-components-drift.md) | The `components` register-vs-IaC signal on your instance |
| 6 | Red + Black | [The honest limits](06-honest-limits.md) | What the tools cannot do, separated from how they feel |
| 7 | Yellow | [What this buys you](07-benefits.md) | The mechanism-backed gains |
| 8 | Green | [Working the whole instance assessment offline](08-working-the-flow.md) | A paste-and-run end-to-end session |

A one-page glossary of the terms used throughout sits at
[`appendix-glossary.md`](appendix-glossary.md).

## The boundary, restated before you read on

A command that prints `assessor_finding: Not Satisfied` is echoing a value a
person recorded. Nothing in this pack, or in either repository, replaced that
person. The tools made it cheaper, clearer and more auditable to have a human
assessment — they did not automate the judgement.

```mermaid
flowchart LR
    subgraph BASE["Baseline from<br/>the catalogue"]
        CD["component-<br/>definition"]
    end
    subgraph WORK["Your instance<br/>assessment"]
        R["assess makes<br/>the locked<br/>scaffold"]
        T["you test the<br/>running<br/>system"]
        F["you record<br/>impl +<br/>evidence"]
    end
    subgraph REC["The record"]
        AR["committed<br/>workbook"]
        N["next quarter<br/>diffs cleanly"]
    end
    CD --> R --> T --> F --> AR --> N
    style T fill:#ffd,stroke:#aa0
```

<!-- pack-nav -->
---
**Next:** [Ch. 1 — The OSCAL documents you will meet →](01-oscal-documents.md)
<!-- /pack-nav -->
