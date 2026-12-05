# 3. The data formats

**Hat: White (deep dive).**

This is the chapter to return to with a real OSCAL file open on screen. It
walks the models you will actually touch first: Catalog, then Profile, then
System Security Plan, and then the implementation and assessment models that
complete the picture, with a diagram for every one. The aim is not to make
you an OSCAL programmer. The aim is to make you able to read any OSCAL
document and say what each construct is doing, and to make chapter 5 (costs)
and chapter 6 (benefits) concrete rather than rhetorical.

## 3.1 The shared spine: how to read any OSCAL document

Every OSCAL model wraps its content in the same envelope. When you open a
file, the first thing to identify is the root element, which tells you which
model you are looking at:

| Root (JSON) | Model |
|---|---|
| `catalog` | Catalog |
| `profile` | Profile |
| `component-definition` | Component Definition |
| `system-security-plan` | System Security Plan |
| `assessment-plan` | Assessment Plan |
| `assessment-results` | Assessment Results |
| `plan-of-action-and-milestones` | Plan of Action and Milestones |
| `control-mapping` | Control Mapping |

Within any one of these, the broad layout is identical:

```mermaid
flowchart TD
    ROOT["root element<br/>(catalog / profile<br/>/ ssp / ...)"] --> UUID["@uuid<br/>(changes on<br/>every<br/>content change)"]
    ROOT --> META["metadata"]
    META --> TITLE["title, version,<br/>published,<br/>oscal- version"]
    META --> ROLES["roles / parties /<br/>locations"]
    ROOT --> BODY["model-<br/>specific<br/>content"]
    ROOT --> BACK["back matter<br/>(resources,<br/>citations,<br/>embedded<br/>graphics)"]
    style UUID fill:#ffd,stroke:#aa0
    style META fill:#eee
    style BACK fill:#eee
```

Two things flow through the whole of this chapter:

- **The `@uuid` and `last-modified` change on every content change** from
  the OSCAL team's own documentation; tools use these two signals to know a
  document has changed `[verified]`. This is the heartbeat that makes diffing
  possible.
- **The `metadata` block is the same shape everywhere** `[verified]`. Once
  you can read a Catalog's metadata, you can read eight different models'
  metadata. The model-specific work starts at the `body`.

## 3.2 The Catalog model: what the controls are

The Catalog is the definition of the controls themselves. NIST publishes its
reference catalogs (800-53, CSF, AI RMF) as OSCAL catalogs, and the Australian
ISM is an OSCAL catalog too `[verified]`.

```mermaid
flowchart LR
    subgraph CAT["catalog"]
        META["metadata"]
        G1["groups: control<br/>families"]
        G11["groups: sub-<br/>families"]
        C1["controls"]
        P1["parts:<br/>statements"]
        PR1["props"]
        META --> G1
        G1 --> G11
        G11 --> C1
        C1 --> P1
        C1 --> PR1
    end
    style C1 fill:#afc,stroke:#0a0
```

The important structural fact about a Catalog, and the one that has tripped
up more parsers than anything else, is its **nesting** `[verified]`:

- A catalog contains **groups**, which are control families (in 800-53 terms,
  families like Access Control). A group title and class identify it.
- Groups can contain further **groups** (sub-families), then **controls**.
- A **control** has an `id`, a `title`, and a `class`, and carries the actual
  requirement text.
- The requirement text lives in **parts**. A control can be decomposed into
  statements, and a statement can be decomposed into finer statements,
  matching the "control / sub-control" structure that a flat spreadsheet
  flattens away.
- **props** enrich a control with name/value data. This is where the
  Australian ISM carries its `au:classification`, `au:regulator` and similar
  machine tags, and where you hang your own organisation's annotations.

A concrete, miniature Catalog in JSON (illustrative, not a real standard):

```json
{
  "catalog": {
    "@uuid": "catalog-uuid-1",
    "metadata": { "title": "Illustrative catalog", "version": "0.1" },
    "groups": [
      {
        "id": "access-family",
        "title": "Access Control",
        "controls": [
          {
            "id": "ac-1",
            "title": "Access control policy",
            "parts": [
              { "id": "ac-1_stm", "name": "statement",
                "prose": "The organisation develops an access control policy." }
            ],
            "props": [
              { "name": "classification", "value": "OFFICIAL" }
            ]
          }
        ]
      }
    ]
  }
}
```

Read it as: a catalog holds families, families hold controls, controls carry
statement parts and props. Everything else (parameters, references, links)
is decoration on that same skeleton.

## 3.3 The Profile model: the baseline you select

The Profile is where you choose what to implement. It imports one or more
catalogs and selects a subset of their controls, possibly tailoring them.
This is the model that makes "baselines" first-class.

```mermaid
flowchart LR
    subgraph PROF["profile"]
        M["metadata"]
        IM["imports: href -><br/>catalog(s)"]
        SEL["select: include /<br/>exclude controls"]
        ALTER["alter: add,<br/>replace, set<br/>params, add<br/>props on<br/>selected<br/>controls"]
        M --> IM --> SEL
        SEL --> ALTER
    end
    IM --> CAT["catalog file(s)"]
    style IM fill:#afc,stroke:#0a0
```

The moves a Profile makes, each a real construct, are:

- **import.** Names the catalog(s) to draw from, by reference (`href`). A
  profile can import more than one.
- **select.** Includes or excludes controls, by id or by class. This is how a
  baseline picks "800-53 moderate" or "ISM PROTECTED" as a list of control
  ids rather than a name.
- **alter.** Modifies selected controls: adds or replaces parts, sets
  parameter values, or adds props. This is where tailoring lives: for
  example, setting a specific value for a control parameter, or annotating a
  control with a local prop.

Why this matters to you: when a regulator ships a **resolved profile**, it is
a profile whose `select` has already been applied, producing a catalog that
contains only the in-scope controls. Choosing the artifact is choosing the
baseline; you do not need to write the selection logic yourself `[view]`.
This is exactly how the Australian ISM ships its per-classification resolved
profiles (PROTECTED, etc.) and its Essential Eight levels.

## 3.4 The System Security Plan model: how you meet it

The SSP is the model describing how one system implements the selected
baseline. It is where the abstract controls become statements about your
actual system. This is the model most architects will spend the most time in.

```mermaid
flowchart LR
    subgraph SSP["system-<br/>security- plan"]
        M["metadata"]
        IMP["import- profile:<br/>href -> the<br/>profile"]
        SYSCHAR["system-<br/>characteristic s:<br/>authorization<br/>boundary,"]
        SYSCHAR2["information<br/>types,<br/>inventory"]
        SYSIMP["system-<br/>implementation:<br/>components,<br/>users,<br/>interconnectio<br/>ns"]
        CTRLIMPL["control-<br/>implementation:<br/>implemented-<br/>requirements"]
        M --> IMP
        M --> SYSCHAR --> SYSCHAR2
        M --> SYSIMP
        M --> CTRLIMPL
    end
    IMP --> PROF["profile file"]
    style IMP fill:#afc,stroke:#0a0
    style CTRLIMPL fill:#ffd,stroke:#aa0
```

The three parts that matter most for a security architect:

- **import-profile.** The SSP names the profile it implements. This is the
  link up to the baseline you selected. In an Australian context, that is
  often a resolved ISM profile for a specific classification.
- **system-implementation.** Carries the components the system uses (and can
  reference component definitions), the users and roles, and the
  interconnections. This is the inventory layer.
- **control-implementation.** Contains `implemented-requirements`: one per
  control in scope, each with a `control-id`, a `description` of how the
  system satisfies it (the "description, never assertion" rule from chapter
  1), and the responsible roles and status. Each implemented requirement
  links to the components that implement it. This is the heart of an SSP.

Miniature implemented-requirement, in the shape the pack itself emits:

```json
{
  "implemented-requirements": [
    {
      "control-id": "ism-1405",
      "uuid": "req-uuid-1",
      "description": "Centralised event logging is provided system-wide.",
      "props": [
        { "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" }
      ],
      "status": "implemented",
      "responsible-roles": [ { "role-id": "system-owner" } ]
    }
  ]
}
```

Note the deliberate vocabulary: the description says what is done; it does
not say "we comply". The assessment boundary (who decides whether the
description is good enough) stays with the assessor and the authorising
officer, exactly as chapter 1 promised.

**Names assets, keeps their provenance.** `system-implementation` can also
carry the system's named components — `system-components`, each with a uuid,
name, and optional `props` — so a finding or a control-implementation can bind
to an individual asset instead of the plan as a whole. The `props` are the
place raw IaC provenance (a Terraform address, an ARN) rides as an OSCAL ext
`prop` without polluting the core component fields, and a component list
without props serialises byte-identical to one without the feature. The
`oscal-cli ssp --components name=uuid@prop:value` flag populates this directly;
the `oscal-cli components` verb (chapter 9 walkthrough) keeps the governed
register those components come from honest against infrastructure-as-code.

## 3.5 The Component Definition model: what a product supports

Before assembling an SSP, you will often want a **component definition**: a
declaration, by the maker or maintainer of a hardware, software, service, or
policy, of which controls that thing supports. Its purpose is reuse: instead
of each system plan re-deriving how a product satisfies controls, the product
defines itself once `[verified]`.

```mermaid
flowchart LR
    subgraph CD["component-<br/>definition"]
        M["metadata"]
        IMP["import: other<br/>component<br/>definitions"]
        COMP1["component:<br/>name, type,<br/>controls<br/>supported +<br/>how"]
        COMP2["component:<br/>another product<br/>/ policy"]
        CAP["capability:<br/>group<br/>of components"]
        M --> IMP
        M --> COMP1
        M --> COMP2
        M --> CAP
        COMP1 --> CAP
        COMP2 --> CAP
    end
    style COMP1 fill:#afc,stroke:#0a0
    style CAP fill:#ffd,stroke:#aa0
```

The two constructs that make this model powerful:

- **component.** Each describes one thing and its supported controls, the
  configuration options that change its posture, and optional assessment
  tests. A model vendor can ship a component definition for their model,
  stating which controls it supports and how (see chapter 8).
- **capability.** Groups several components and documents how the combination
  satisfies controls that no single component satisfies alone. An AI agent
  spanning model, tools, memory and orchestration is naturally modelled as a
  capability over components, as chapter 8 explains.

When you build an SSP, you import component definitions and reference them
from the SSP's `implemented-requirements`. The product describes itself once;
your system plan points at it.

## 3.6 The Assessment layer: plan, results, and the plan to fix

The three assessment models close the lifecycle: how you will assess, what
you found, and what you will remediate. They are the difference between OSCAL
and a glorified control spreadsheet. This is where evidence becomes data.

```mermaid
flowchart LR
    subgraph AP["assessment-<br/>plan"]
        M["metadata"]
        IMP["import- ap: the<br/>SSP +<br/>baseline"]
        ACT["review / assess:<br/>activities<br/>planned"]
        M --> IMP --> ACT
    end
    subgraph AR["assessment-<br/>results"]
        M2["metadata"]
        IMPORT["import: SSP,<br/>plan"]
        RESULTS["results:<br/>observations,<br/>findings, risks,<br/>attached<br/>activities"]
        M2 --> IMPORT --> RESULTS
    end
    subgraph PO["plan- of-<br/>action-<br/>and-<br/>milestones"]
        M3["metadata"]
        IMPORT3["import: SSP"]
        RISKS["risks:<br/>weakness,<br/>statement, plan<br/>to<br/>remediate"]
        POAM["poam- items:<br/>each item +<br/>disposition/<br/>status"]
        M3 --> IMPORT3 --> RISKS --> POAM
    end
    AP --> AR
    AR --> PO
    style RESULTS fill:#afc,stroke:#0a0
    style POAM fill:#ffd,stroke:#aa0
```

Key facts about each:

- **Assessment Plan.** References the SSP (and its profile) and the
  activities to be undertaken: the control tests and checks planned.
  `[verified]`
- **Assessment Results.** Records the actual activities, the observations,
  the findings, and any risks identified. Its design deliberately shares
  syntax with the POA&M so a risk found in assessment results can be carried
  into the POA&M without re-expression `[verified]`.
- **POA&M.** Tracks known risks and the plan for remediation. It is always
  tied to a system, and can either import the associated SSP or identify the
  system by id when delivered without one `[verified]`. Each POA&M item
  carries the risk, the weakness description, the plan, and the disposition
  or status.

The elegance here is that a finding is never orphaned. An assessment result
carries a finding that references observations and the control it concerns;
a remediation item in the POA&M references the finding. When the ISM changes a
control, you can diff the results and see exactly which findings and
remediation items are now out of date. That is the "incident as a query"
property that chapter 6 turns into a benefit.

**The round-trip is a tool capability, not a footnote.** An Assessment Results
document is exactly what the `oscal-cli findings` verb emits when a populated
IRAP scaffold workbook comes back from an assessor: the `implementation`,
`evidence` and `assessor_finding` columns map onto the finding, and the status
vocabulary maps onto a controlled value. Each finding's uuid is derived from
the system + control identity, so re-ingesting an unchanged workbook is
byte-identical and editing one cell changes only that finding — the results
become a diffable, long-term evidence record rather than a pile of emails. In
the other direction, the SSP's `system-implementation` carries the system's
named components, each able to hold raw IaC provenance as a `prop` (see 3.4);
the `oscal-cli components` verb keeps the governed register that feeds those
components in step with infrastructure-as-code. The Meridian walkthrough
(architect pack, chapter 9) runs both end to end against the committed
fixtures.

## 3.7 The Control Mapping model: how everything relates

The model that deserves special attention in a multi-framework world is the
**Control Mapping** model. It exists to express, computably, how controls
from different catalogs relate, using explicit relationship types and
many-to-many mappings across multiple catalogs and profiles at once
`[verified]`.

```mermaid
flowchart LR
    subgraph CM["control-<br/>mapping"]
        M["metadata"]
        PROV["provenance:<br/>source<br/>resource"]
        MAPPING["mapping:<br/>source -> target<br/>controls"]
        M --> PROV
        M --> MAPPING
    end
    MAPPING --> SRC["source catalog<br/>control"]
    MAPPING --> TGT["target catalog<br/>control"]
    TGT -- "equivalent- to /<br/>equal- to" --> SRC
    SRC -- "subset- of /<br/>superset- of" --> TGT
    SRC -- "intersects- with /<br/>no- relationship" --> TGT
    style MAPPING fill:#afc,stroke:#0a0
```

The relationship types are set-theoretic and precise: `equivalent-to`,
`equal-to`, `subset-of`, `superset-of`, `intersects-with`, and
`no-relationship`, and the model captures whether the similarity is
syntactic, semantic, or functional `[verified]`. This is the mechanism behind
the Australian "one ISM spine, many overlays" model used across this pack:
APRA CPS 234, SOCI and the Essential Eight map onto ISM controls as typed
relationships, and the mapping is data a tool can walk rather than prose an
assessor re-reads.

A crucial guardrail, from this pack's own project discipline: mechanism does
not make a map true. The relationship type keeps the mapping honest (one
control *subsumes* another, or only *intersects* it, or has *no
relationship*), but the analyst who wrote the map owns its correctness, and
the map must be versioned and reviewed when either side changes. Chapter 7
and 9 make this an explicit work item, because it is the part OSCAL cannot
automate and the part that most often rots.

## 3.8 Reading across models: the graph, not the pile

Pull everything in this chapter together and you have one linked graph,
which is the real OSCAL. A system has an SSP that imports a profile and
component definitions; the profile selects from a catalog; the assessment
plan references the SSP and profile; the assessment results record what
happened; the POA&M tracks what to fix; and the control mapping model relates
controls across the whole thing to other frameworks.

```mermaid
flowchart TB
    PROF["Profile"] --> CAT["Catalog"]
    SSP["System Security<br/>Plan"] --> PROF
    SSP --> CD["Component<br/>Definitions"]
    APLAN["Assessment<br/>Plan"] --> SSP
    APLAN --> PROF
    ARES["Assessment<br/>Results"] --> APLAN
    ARES --> SSP
    POAM["POA&M"] --> SSP
    POAM --> ARES
    MAP["Control<br/>Mapping"] -.-> CAT
    MAP -.-> PROF
    style SSP fill:#9f9,stroke:#0a0
```

Every arrow is a typed reference. Every reference is a link a tool can
walk. The value proposition of the whole standard, in one sentence, is that
your compliance posture stops being a pile of documents and becomes this
graph, where "what changed" and "what links to it" are traversable in
milliseconds rather than weeks. The cost of standing it up is chapter 5; the
payoff is chapter 6; and the decision is chapter 10.

<!-- pack-nav -->
---
**Previous:** [← 2. The facts](02-facts.md) · **Next:** [4. What security architects feel →](04-perception.md)
<!-- /pack-nav -->
