# Ch. 1 — The OSCAL models you will meet

**Hat: White (facts).**

This chapter gives you just enough OSCAL to read the four JSON payload types
you will encounter, and to know which one you are looking at the moment you
open a file. The aim is not to make you an OSCAL programmer; it is to let you
open any file, name its model from its first key, and say what that model is
for. A fuller model-by-model treatment lives in the training pack
(`docs/oscal-training-pack/03-data-formats.md`); here you get the assessor's
cut.

## Every OSCAL document starts with its root

The first JSON key tells you the model. This is the single most useful habit:
**`{"catalog": ...}` is the controls; `{"system-security-plan": ...}` is the
system's statement; `{"assessment-results": ...}` is your findings.** Learn
that and you will never open a file lost again.

| Root JSON key | Model | In one line |
|---|---|---|
| `catalog` | Catalog | The controls themselves |
| `profile` | Profile | The selected baseline |
| `component-definition` | Component Definition | What a product supports |
| `system-security-plan` | System Security Plan | The system's boundary + statement |
| `assessment-plan` | Assessment Plan | What activities were planned |
| `assessment-results` | Assessment Results | What was found |
| `plan-of-action-and-milestones` | POA&M | What will be remediated |
| `control-mapping` | Control Mapping | How frameworks relate to each other |

For an assessment you will read catalogs and profiles (to know the scope),
system-security-plans (to know the boundary you are assessing), and you will
*produce* assessment-results (your findings). Component definitions,
assessment-plans and POA&Ms appear around the edges.

## The model you read to know the rules: Catalog and Profile

The catalog defines the controls. The ISM is published as one, and each
classification keeps a *resolved profile*: a catalog already filtered to that
baseline. Choosing the baseline is then choosing which file the client hands
you, not re-filtering manually.

```mermaid
flowchart LR
    subgraph CAT["catalog"]
        M["metadata"]
        G["groups (control<br/>families)"]
        C["controls"]
        P["parts<br/>(statements)"]
        R["props (au:<br/>classification,<br/>regulator)"]
        M --> G --> C --> P
        C --> R
    end
    subgraph PROF["profile<br/>(resolved)"]
        MP["metadata"]
        IMP["imports: href to<br/>catalog"]
        SEL["select: the in-<br/>scope<br/>controls"]
        MP --> IMP --> SEL
    end
    CAT --> PROF
    style C fill:#afc,stroke:#0a0
    style SEL fill:#ffd,stroke:#aa0
```

The catalogue's "control" is the unit you assess. Read its `id`, `title`, and
the statement prose in `parts`; the Australian `props` (`au:classification`)
tell you which baseline it belongs to.

## The model you read to know the boundary: System Security Plan (SSP)

The SSP is the system describing itself: which controls apply, what it says
about each, and which named components are inside the boundary.

```mermaid
flowchart LR
    subgraph SSP["system-<br/>security- plan"]
        M["metadata"]
        IMP["import- profile:<br/>href to baseline"]
        SI["system-<br/>implementation:<br/>components,<br/>users,<br/>interconnectio<br/>ns"]
        CI["control-<br/>implementation:<br/>implemented-<br/>requirements"]
        M --> IMP
        M --> SI
        M --> CI
    end
    IMP --> PROF["profile"]
    style CI fill:#ffd,stroke:#aa0
```

Two details matter for your assessment:

- **`system-implementation` may carry `system-components`** — the named assets
  inside the boundary, each with a stable uuid, a name, and (optionally) raw
  IaC provenance as `props` (for example a `terraform-address`). This is how
  a finding can later bind to one asset rather than the whole system.
- **`implemented-requirements` is a *statement*, not proof.** Each requirement
  says "this control is in scope and here is the description." It does not
  certify satisfaction. That gap is your job.

## The model you produce: Assessment Results (AR)

The model that ends the loop is `assessment-results`. It records what an
assessment found, with findings that carry the control touched, the
implementation statement, the evidence, and a status from a controlled
vocabulary. It is the *data* form of your judgement.

```mermaid
flowchart LR
    subgraph AR["assessment-<br/>results"]
        M["metadata"]
        R["results"]
        F["findings"]
        O["observations"]
        F --> R
        O --> R
    end
    F --> RB["bound to control<br/>+<br/>component"]
    style F fill:#afc,stroke:#0a0
```

## One spine, four models, all linked

What makes OSCAL a *language* and not four formats is that these documents
reference each other by identifier, forming one traversable graph rather than
a pile of files.

```mermaid
flowchart TB
    PROF["Profile<br/>(baseline)"] --> CAT["Catalog<br/>(controls)"]
    SSP["System Security<br/>Plan<br/>(boundary)"] --> PROF
    SSP --> CD["Component<br/>Definitions<br/>(assets)"]
    APLAN["Assessment<br/>Plan (planned)"] --> SSP
    APLAN --> PROF
    ARES["Assessment<br/>Results (found)"] --> APLAN
    ARES --> SSP
    POAM["POA&M<br/>(remediate)"] --> SSP
    POAM --> ARES
    style ARES fill:#afc,stroke:#0a0
```

Your place in the graph is the assessment-results node. Everything downstream
of it — the POA&M, the reports, next quarter's re-assessment — reads your
findings as data and diff them against the previous round.

## What you actually remember from this chapter

1. **Read the root key** — it names the model and its purpose.
2. **Catalog/profile = the rules you assess against.**
3. **SSP = the boundary and the system's own statement.**
4. **Assessment-results = what you produce.**
5. **They all link by identifier** — one graph, not a pile.

<!-- pack-nav -->
---
**Previous:** [← Ch. 0 — What OSCAL is for a security assessor](00-framing.md) · **Next:** [Ch. 2 — Who produces each JSON →](02-ownership.md)
<!-- /pack-nav -->
