# Ch. 5 — Artefact generation: one set of JSONs, many tellings

**Hat: White (facts).**

Nobody reads raw OSCAL JSON except the tooling that ingests it. The people who
need the results — the board, the CISO, the system owners, the remediation
team — read human-facing documents: matrices, summaries, tables. The essential
idea of this pack is that **all of those documents are generated, not written**:
a set of OSCAL JSON payloads is fed through templated renderers, and each
stakeholder gets the slice they need, derived from the same underlying data.
Write the fact once; tell it many times without re-keying.

## The one-data-many-tellings principle

```mermaid
flowchart LR
    subgraph DATA["The OSCAL<br/>JSON spine"]
        CAT["catalog + profile"]
        SSP["system-<br/>security- plan<br/>(+ components)"]
        AR["assessment-<br/>results<br/>(your findings)"]
    end
    subgraph RND["Templated<br/>renderers<br/>(oscal- cli)"]
        M["matrix -- irap<br/>control- matrix<br/>scaffold"]
        T["text / csv / json /<br/>xlsx<br/>per format"]
    end
    subgraph AUD["Stakeholder<br/>artefacts"]
        OWN["system owner<br/>matrix<br/>(what to fix)"]
        BRD["board / CISO<br/>summary<br/>(the posture at<br/>a glance)"]
        GRC["CSV for GRC /<br/>reporting<br/>tools"]
        NEXT["next- quarter<br/>re- assess<br/>(diff vs last<br/>results)"]
    end
    CAT --> RND
    SSP --> RND
    AR --> RND
    RND --> OWN
    RND --> BRD
    RND --> GRC
    RND --> NEXT
    style RND fill:#afc,stroke:#0a0
```

The renderers in this toolchain are each a small template over the JSON — the
same control inventory produces a markdown table for the owner, a CSV for a
GRC import, a protected workbook for the assessor, and a diff against last
quarter's results for the re-assessment. You already met two of them in
chapter 4 (the workbook scaffold and the AR emit); the rest are the same
mechanism pointed at different audiences.

## The artefact generator in this repo

The `matrix` verb renders the control inventory in several formats. You will
recognise it from chapter 4 in its `xlsx` form; the same data becomes a
human-readable scaffold:

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json
```

```text
| Control | Label | Statement | Implementation | Evidence |
|---|---|---|---|---|
| ism-0009 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0043 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0141 | — | — | _(to complete)_ | _(to complete)_ |
...
```

And the machine form, ready for a GRC tool or a query:

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json --format csv
```

```csv
control_id,label,title,statement,applicability,essential_eight,implementation,evidence,assessor_finding
ism-0009,,Supplementary security controls are identified for each system,,PROTECTED,ML2,,,
ism-0043,,Systems have a cyber security incident response plan,,PROTECTED,,,,
ism-0141,,Service providers report cyber security incidents to a designated point of contact,,PROTECTED,,,,
```

### The same scaffold from a component-definition

The `matrix --irap` scaffold is built from a control inventory. When the
controls you are assessing come from an OSCAL **component-definition** — for
example a hardening catalogue for Kubernetes security domains, or a cloud
service catalogue — the `assess` verb harvests them into the same kind of
protected, assessor-fillable workbook:

```bash
oscal-cli assess --component-def kubernetes/kubernetes.component-definition.oscal.json \
  --format xlsx --out /tmp/kubernetes-assess.xlsx
```

Factual columns (`domain`, `control_id`, `source_id`, `source`,
`control_description`) are locked; the judgement columns (`implementation`,
`evidence`, `assessor_finding`, `auditor_notes`) are editable and
`assessor_finding` carries the same closed status vocabulary as the IRAP
scaffold. Each row records what the catalogue says the security domain
*supports* — it does not assert implementation or certification, and neither
does the workbook.

Notice what is being shown and what is not: the factual columns
(`control_id`, `title`, `applicability`) come straight from the catalog; the
judgement columns (`implementation`, `evidence`, `assessor_finding`) are blank
in the scaffold because *you have not assessed yet*. Once you fill the
workbook and it returns as `assessment-results`, the same renderer can emit a
**completed** matrix — the judgement cells now carrying your findings. One
template, two states, zero re-keying.

```mermaid
flowchart LR
    subgraph BEF["Before your<br/>assessment"]
        ARP1["catalog + SSP<br/>JSON"] --> R1["matrix takes the<br/>data"]
        R1 --> EMPTY["scaffold:<br/>judgement cells<br/>blank _(to<br/>complete)_"]
    end
    subgraph AFT["After your<br/>assessment"]
        ARP2["catalog + SSP +<br/>assessment-<br/>results"] --> R2["same matrix<br/>renderer"]
        R2 --> FULL["completed:<br/>judgement cells<br/>carry your<br/>findings"]
    end
    EMPTY --> AFT
    style FULL fill:#afc,stroke:#0a0
```

## What triggers a new artefact

Generation is cheap and on-demand. Any of these is a plain command, not a
document-writing exercise:

- **A new ISM release** → re-render the scaffold against the new resolved
  profile; `diff` names the controls that changed.
- **A boundary change** → re-emit the SSP; the new JSON renders all matrix
  artefacts automatically.
- **Your assessment completes** → the returned workbook ingests and the
  downstream artefacts (completed matrix, board summary, GRC CSV, POA&M
  inputs) all derive from the now-unified `assessment-results`.

Because every artefact is a deterministic function of the JSON, "regenerate the
report pack" is a build step, not a writing task. The same facts cannot wander
out of alignment between the board deck and the GRC import, because both came
from the same data by the same renderer.

## Why this matters to you as an assessor

Two reasons.

**First: your findings are the load-bearing input to many artefacts.** When you
fill the workbook, you are not just writing a report for the client's current
need — you are populating the data that every downstream document draws from.
That raises the stakes on accuracy, and it is why the honest-boundary rules in
this pack (status vocabulary, never fabricating, preserving the not-assessed)
are not fussiness: an error here propagates into every rendering.

**Second: the "templated approach" protects you from being the re-keying
point.** In the old world, your findings were re-typed into the board deck, the
GRC system, and the POA&M tracker by three different people — with three
chances for divergence. Here, your single structured output drives all of
them. Your assessment is *propagated*, not transcribed.

## What you actually remember from this chapter

1. **One set of JSONs, many tellings** — artefacts are generated, not written.
2. **Templates are format switches over the same data** (markdown / csv / xlsx).
3. **The scaffold and the completed matrix are the same renderer, two states** —
   the difference is whether your findings are in.
4. **Any change (ISM release, boundary, assessment) is a re-render, not a rewrite.**
5. **Your findings are the load-bearing input** — accuracy and the honesty
   rules matter because they propagate everywhere.
6. **You are the propagation point, not the re-keying point.**

<!-- pack-nav -->
---
**Previous:** [← Ch. 4 — The feedback loop: your findings become JSON](04-the-feedback-loop.md) · **Next:** [Ch. 6 — What feels wrong, and the honest limits →](06-honest-limits.md)
<!-- /pack-nav -->
