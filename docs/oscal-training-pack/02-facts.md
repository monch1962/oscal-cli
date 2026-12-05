# 2. The facts

**Hat: White (neutral, objective facts).**

This chapter lays down what OSCAL is, who made it, where it sits in its
lifecycle, and the shape of its standard, with every claim you can check
marked `[verified]`. It is deliberately dispassionate. The judgement belongs
to later chapters; here the job is to make sure we are all reasoning about
the same thing.

## 2.1 What OSCAL is, precisely

The Open Security Controls Assessment Language (OSCAL) is a set of
machine-readable formats for representing security and privacy control
information, developed by NIST in collaboration with FedRAMP `[verified]`. It
expresses control-related content as structured data rather than prose, so
that the same information can flow between catalogs, baselines, system plans,
assessments and remediation tracking without being re-keyed by a human.

Three properties of that definition matter more than they look:

1. **It is a language, not a tool.** OSCAL provides formats and a data
   model. It does not ship automation, a database, a UI, or a scanner
   `[verified]`. The NIST project makes this boundary explicit, and the
   boundary is the root of most OSCAL disappointment and most marketing
   fog (chapter 1 and chapter 5 both test it).
2. **It is a set of formats, plural.** OSCAL content can be serialised as
   JSON, XML or YAML. All three express the same information model, and you
   can convert between them without loss `[verified]`.
3. **The subject is control information.** OSCAL standardises the data of
   control-based risk management: what the controls are, which baseline you
   select, how you implement it, what you assess, and what you plan to fix.
   It does not standardise the security decisions themselves.

## 2.2 Who made it, and who steers it

OSCAL is run by NIST as an open project, developed with FedRAMP and extended
by a community that includes the OSCAL Foundation and the oscal-compass
project (originally IBM's, now a foundation project) `[verified]`. The
official content is published in the `usnistgov/OSCAL` repository, with the
schema definitions, the models, and the reference documentation. `[verified]`

Two institutional facts shape how you should read the project's pace:

- **The owner is a standards body, not a vendor.** OSCAL does not exist to
  sell a product. That is why it is open, why it tries to be format-neutral
  (JSON/XML/YAML), and why its roadmap reacts to community feedback rather
  than a commercial release calendar `[view]`.
- **The biggest single user, FedRAMP, is also an OSCAL originator.** FedRAMP
  uses OSCAL for its cloud authorisation programme, which means the format is
  shaped by a very concrete, compliance-heavy consumer. When FedRAMP asks, the
  format moves `[verified]`.

## 2.3 Where it sits in its lifecycle

OSCAL has been under active development for a decade and passed through the
major-version milestone in 2025. The current state, at the time of writing, is
captured by three facts:

- The current release line is **OSCAL v1.2.x, with v1.2.3 the latest patch
  release** `[verified]`.
- **OSCAL v2 is being developed** as a series of milestone releases, in
  parallel with continued patch and minor releases on v1 `[verified]`. The
  OSCAL team has stated that v1 will remain stable and supported while v2
  work proceeds `[verified]`.
- NIST treats syntax changes carefully: content produced today is intended
  to be broadly forward-compatible with future releases, and the project
  documents any unavoidable impact `[verified]`.

The practical reading for an architect `[view]`: OSCAL is no longer an
experimental draft. It is a maintained standard with an active v1, a defined
v2 direction, and a large amount of published, validated example content. It
is also a standard whose v2 will eventually change the models, which is why
chapter 5 flags schema churn as a real cost and chapter 7 gives you a
migration-minded adoption path.

## 2.4 The three layers and the eight models

OSCAL is organised into layers, and each layer holds models. There are three
layers and, in the current release, eight models `[verified]`:

```mermaid
flowchart TB
    subgraph CONTROL["Control layer"]
        CAT["Catalog model<br/>(what the<br/>controls are)"]
        PROF["Profile model<br/>(the baseline<br/>you select)"]
        MAP["Control<br/>Mapping model<br/>(how controls<br/>across<br/>catalogs relate)"]
    end
    subgraph IMPL["Implementation<br/>layer"]
        COMP["Component<br/>Definition model<br/>(what a product/<br/>service<br/>supports)"]
        SSP["System Security<br/>Plan model<br/>(how a system<br/>implements<br/>the baseline)"]
    end
    subgraph ASSESS["Assessment<br/>layer"]
        APLAN["Assessment<br/>Plan model<br/>(how you will<br/>assess)"]
        ARES["Assessment<br/>Results model<br/>(what you<br/>found)"]
        POAM["Plan of Action<br/>and<br/>Milestones<br/>(what you will<br/>fix)"]
    end
    CONTROL --> IMPL --> ASSESS
    style CONTROL fill:#fbf
    style IMPL fill:#bfb
    style ASSESS fill:#bbf
```

This is the mental model to keep. The Control layer is about the definitions
(the controls and the baselines you choose). The Implementation layer is
about how a real system realises those controls. The Assessment layer is
about the evidence of how the system is doing, and the plan to fix gaps. One
word for the whole thing: **control information has a lifecycle, and OSCAL
models each stage of it.**

The eight models, with the one-line job of each:

| Model | Layer | One-line job |
|---|---|---|
| Catalog | Control | The definitions of controls and control objectives |
| Profile | Control | A selected baseline, possibly tailored, importing a catalog |
| Control Mapping | Control | How controls from different catalogs relate to each other |
| Component Definition | Implementation | What controls a product, service or policy supports |
| System Security Plan | Implementation | How one system implements the selected baseline |
| Assessment Plan | Assessment | The plan for assessing a system |
| Assessment Results | Assessment | The activities and findings of an actual assessment |
| Plan of Action and Milestones | Assessment | The known risks and the plan to remediate them |

Every one of these can be serialised in JSON, XML or YAML `[verified]`. They
share a common metadata and back-matter structure, which you will see in
chapter 3.

## 2.5 The common anatomy: metadata and back matter

Before descending into the models in chapter 3, it is worth stating the
unifying structure, because it is what makes the eight models feel like one
language rather than eight.

Every OSCAL model carries two shared blocks `[verified]`:

- **Metadata.** Identical and required in all models. It holds the title,
  version, publication date, OSCAL version, and the roles, parties, people
  and locations the document refers to.
- **Back matter.** Identical across models. It holds resources, citations,
  citations-to-resources and embedded content such as graphics.

Everything specific to a model sits between these two. So a Catalog, a
Profile, and an SSP all start with the same metadata envelope, which is what
lets a tool recognise any OSCAL document on sight and check whether it has
changed.

```mermaid
flowchart LR
    subgraph ANY["Any OSCAL<br/>model"]
        M["metadata<br/>(title, version,<br/>parties)"]
        BODY["model-<br/>specific<br/>content"]
        BM["back matter<br/>(resources,<br/>citations)"]
    end
    M --> BODY
    BODY --> BM
    style M fill:#eee
    style BM fill:#eee
```

There is a second shared mechanism worth naming early, because it is the
load-bearing part of the whole standard: **the UUID-and-version discipline.**
Every time a document's content changes, its root `uuid` and its metadata
`last-modified` must change, and the OSCAL team documents this as the two
mechanisms by which tools know a file has changed since they last saw it
`[verified]`. This is what makes diffing possible, and the deterministic,
diffable property is the foundation of chapters 5 and 6.

## 2.6 Serialisation formats and the conversion story

OSCAL is deliberately format-neutral. The same information model is bound to
three concrete serialisations: XML, JSON and YAML `[verified]`. Because the
three formats express the same model, converting between them is lossless,
and the OSCAL project ships converters between XML and JSON as standard
tooling `[verified]`.

```mermaid
flowchart LR
    X["XML"] -- "convert,<br/>lossless" --> J["JSON"]
    J -- "convert,<br/>lossless" --> X
    J -- "YAML is a<br/>superset of<br/>JSON" --> Y["YAML"]
    Y -- "subset" --> J
    subgraph SAME["All express the<br/>same<br/>information<br/>model"]
        X
        J
        Y
    end
    style SAME fill:#eee
```

The JSON is the dominant form in current practice and in this pack's
examples, because it is the most tool-friendly and because much of the
regulator-shipped content (notably the Australian ISM) is published as JSON.
But "the format is JSON" is a category error: OSCAL is the information model,
and JSON is one of its clothes. An OSCAL document is correctly identified by
its root element and schema version, not by file extension.

## 2.7 What data actually flows through it

To make the abstract concrete, here is the shape of content OSCAL carries at
each stage, using a generic example rather than any real organisation:

```mermaid
flowchart LR
    C["Catalog. json<br/>NIST 800- 53 or<br/>ISM<br/>controls"] --> PROF["Profile. json<br/>your baseline:<br/>pick +<br/>tailor"]
    PROF --> SSP["Security- Plan.<br/>json<br/>controls<br/>implemented<br/>+ by which<br/>component"]
    COMP["Component-<br/>Definition. json<br/>product X<br/>supports<br/>controls a, b, c"] --> SSP
    PROF --> APLAN["Assessment-<br/>Plan. json<br/>what you will<br/>test"]
    SSP --> ARES["Assessment-<br/>Results. json<br/>what you found"]
    ARES --> POAM["POAM. json<br/>risks +<br/>remediation"]
    style SSP fill:#9f9,stroke:#0a0
```

Notice the arrows. The Profile imports the Catalog and selects from it. The
SSP imports the Profile (the chosen baseline) and, where available, the
Component Definitions (what the products you use support). The Assessment
Plan references the baseline and the SSP. The Assessment Results record what
happened. The POA&M tracks what must be fixed. Each stage links to the one
before it by reference, which is what turns a pile of documents into a graph.

## 2.8 Regulator-shipped OSCAL content

A decisive practical fact: a large amount of authoritative control content is
now shipped directly in OSCAL, so you are not converting standards into the
format by hand. Examples `[verified]` and `[view]`:

- **NIST SP 800-53** (the reference security control catalog) is published
  by NIST in OSCAL form.
- **The NIST Cybersecurity Framework 2.0** (CSF) is published as an OSCAL
  catalog in the official content repository `[verified]`.
- **The AI Risk Management Framework** (AI RMF 1.0) is published in OSCAL
  form by NIST `[verified]` (chapter 8 treats this in depth).
- **The Australian ISM** is published by ASD in OSCAL, and is the spine used
  in this pack's Australian worked examples `[verified]`.

This matters for adoption cost: the hardest part of any compliance system is
maintaining a faithful copy of the source framework, and with OSCAL the
source framework arrives in the target format. You still choose a baseline,
you still map your environment onto it, and you still own your evidence; but
you do not re-encode the controls.

## 2.9 The honest adoption snapshot

Because a facts chapter would not be honest without it, here is the 
adoption-reality data that will be examined in depth in chapter 5, stated
neutrally:

- FedRAMP processed more than one hundred Rev5 authorizations in 2025
  without a single submission that used OSCAL, and no formal participant in
  the FedRAMP 20x Phase 1 pilot used OSCAL for their structured
  machine-readable materials `[verified]`.
- Industry feedback collected by FedRAMP at an OSCAL Foundation workshop
  lists, on the benefit side: technically viable, flexible, multi-framework
  support, that control overlays matter, and that an open formal standard is
  valued. On the cost side, it names: complexity, that flexibility creates
  ambiguity, difficulty of adoption, the need for an incremental approach,
  and a lack of tools `[verified]`.
- The NIST project page itself frames OSCAL as data-centric, extensible,
  integrated and automated, while repeatedly disclaiming that the formats
  ship no automation `[verified]`.

The facts, then, are: a maintained open standard from a standards body, used
by a major federal programme, with eight models, three serialisations, a
growing body of regulator-shipped content, genuine benefits, and genuine
adoption friction. Every chapter that follows is an unpacking of that last
clause, because the benefits and the friction are both real and both worth
understanding precisely.

<!-- pack-nav -->
---
**Previous:** [← 1. Why OSCAL, why now](01-why-and-frame.md) · **Next:** [3. The data formats →](03-data-formats.md)
<!-- /pack-nav -->
