# Ch. 1 — The documents you are handed

**Hat: White (facts).**

This chapter gives you just enough OSCAL to look at the artefacts you will
receive and know what each one is, and what it can and cannot tell you. The aim
is not to make you an OSCAL programmer; it is to let you open any file, name it
from its first key, and say what it is for. A fuller treatment lives in the
training pack (`docs/oscal-training-pack/03-data-formats.md`); here you get the
authorising officer's cut.

## Every OSCAL document starts with its root

The first JSON key tells you the document type. This is the single most useful
habit: **`"catalog"` is the controls; `"system-security-plan"` is the system's
own statement; `"assessment-results"` is the assessor's recorded view.** Learn
that and you will never open a file lost again.

| Root JSON key | Document | In one line | Who is speaking |
|---|---|---|---|
| `catalog` | Catalog | The controls themselves | The rule-setter (ASD) |
| `profile` | Profile | The selected baseline | The baseline owner |
| `system-security-plan` | System Security Plan | The boundary, described | The system owner |
| `assessment-results` | Assessment Results | What an assessor found | The assessor |
| `component-definition` | Component Definition | What a product supports | A vendor / provider |
| `assessment-plan` | Assessment Plan | What activities were planned | The assessor |
| `plan-of-action-and-milestones` | POA&M | What will be remediated | The system owner |
| `control-mapping` | Control Mapping | How frameworks relate | The framework analyst |

For your decision you will read the system-security-plan (to know the boundary
and what the system claims), the assessment-results (to know what was found),
and the traceability matrix / cross-walk (to know which obligations are at
stake). A POA&M may accompany the results to show the remediation plan.

## The three artefacts you actually read

```mermaid
flowchart LR
    subgraph READ["You read these"]
      SSP["system-<br/>security-plan<br/>(boundary,<br/>described)"]
      AR["assessment-<br/>results (what<br/>was found)"]
      XW["cross-walk +<br/>matrix: which<br/>framework each<br/>control serves"]
    end
    READ --> DEC[Your decision]
    style SSP fill:#ffd,stroke:#aa0
    style AR fill:#ffd,stroke:#aa0
    style XW fill:#ffd,stroke:#aa0
    style DEC fill:#afc,stroke:#0a0
```

Each of the next four chapters takes one of these apart. Here is the
one-line map so you can already see the shape of the whole pack:

- **System Security Plan** (ch. 3) — the system describing itself: which
  controls apply, what it says about each, and which named components sit inside
  the boundary. It is a *claim*, not proof.
- **Assessment Results** (ch. 4) — what the assessor recorded against each
  control: implementation notes, evidence, and a status from a controlled
  vocabulary (Satisfied / Not Satisfied / Partially Satisfied / Not Assessed).
  It is the assessor's *recorded view*, not a verdict.
- **Traceability matrix** (ch. 5) — the cross-framework view showing that one
  ISM control can satisfy several obligations at once. It is the "one spine,
  many overlays" claim made visible.
- **The cross-walk** (ch. 5) — the analyst judgement that *maps* a control to
  a framework. It links and records; it does not certify.

## Why they are handed to you as a set

These documents are not four unrelated downloads. They reference each other by
identifier and form one traversable graph — which is exactly what makes your
review able to move between "what does this control require" and "what did the
assessor record for it" in a single step rather than across four separated
spreadsheets.

```mermaid
flowchart TB
    PROF["Profile<br/>(baseline)"] --> CAT["Catalog<br/>(controls)"]
    SSP["System Security<br/>Plan (boundary)"] --> PROF
    ARES["Assessment<br/>Results (found)"] --> SSP
    XW["Cross-walk<br/>(framework<br/>map)"] --> CAT
    MTX["Traceability<br/>matrix"] --> ARES
    MTX --> XW
    POAM["POA&M<br/>(remediate)"] --> ARES
    style ARES fill:#ffd,stroke:#aa0
    style SSP fill:#ffd,stroke:#aa0
```

You are the reader of the amber nodes. Everything the teams produced points at
the records you weigh.

## The one sentence to remember

When you open a document, read its root key first: **`system-security-plan`**
means the system is describing itself, **`assessment-results`** means an
assessor recorded what they found, and **`catalog`/`profile`** mean you are
looking at the rules. Names the document, names who is speaking, names how much
to trust it — all from one line.

<!-- pack-nav -->
---
**Previous:** [← Ch. 0 — What OSCAL is for an authorising officer](00-framing.md) · **Next:** [Ch. 2 — Who produced what →](02-who-produced-what.md)
<!-- /pack-nav -->
