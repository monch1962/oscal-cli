# 8. OSCAL and AI security

**Hat: all (an application chapter).**

AI security is not a footnote to the OSCAL story. It is one of the strongest
arguments for adopting a machine-readable control spine, and it is the area
where the OSCAL models pay for themselves sooner than in conventional
compliance. This chapter shows how the standard absorbs an emerging
AI-specific framework, how you model an AI system inside OSCAL, and what
that buys you that the spreadsheet-and-Word approach cannot. It is written
with the diagrams in chapter 3 fresh in mind, so if you have skipped the
data-format chapter, return to it first.

## 8.1 Why AI is a natural fit for OSCAL

AI systems sit at an awkward place in most compliance programs. They are
simultaneously a set of assets to secure, a set of controls to operate, and a
set of risks to govern. An organisation's AI governance team writes a policy,
the security team secures the model serving stack, and the risk team
maintains a register, and the three rarely share a common language. That
fragmentation is the exact problem OSCAL was built to solve, not for AI, but
for control-based risk management generally.

Two facts make AI the cleanest possible demonstration of the OSCAL value
proposition:

- **A machine-readable AI framework now exists, from the same institution
  that made OSCAL.** NIST ships the AI Risk Management Framework (AI RMF
  1.0) in OSCAL form, at `nist.gov/AI100-1/v1.0` in the official
  `usnistgov/oscal-content` repository, in the 1.1.0 minor release
  `[verified]`. You no longer have to hand-build an AI control catalog; you
  import one that is already in the format.
- **The AI RMF structure maps onto the OSCAL catalog model almost
  one-for-one.** The framework's four functions, nineteen categories and
  seventy-two subcategories drop into the same `groups`/`controls`/`parts`
  construct you learned in chapter 3. The fit is so direct that the OSCAL
  team began this conversion in early 2025, and a community catalog effort
  plus the official NIST artifact now both exist `[verified]` `[view]`.

The practical consequence: if your organisation has an AI governance
obligation, OSCAL gives you a single spine on which to hang the AI RMF, the
ISM's AI controls, and any sector-specific AI regulation at once. That is the
"one spine, many overlays" model from chapter 6, applied to the fastest-moving
framework in the building.

## 8.2 The AI RMF inside the OSCAL catalog

The AI RMF Core is organised as four functions which break down into
categories and subcategories. In OSCAL this becomes, without any forcing:

```mermaid
flowchart TD
    subgraph CATALOG["OSCAL<br/>Catalog: AI<br/>RMF 1. 0"]
        G["GROUPS: AI<br/>RMF functions"]
        SUB["groups:<br/>categories"]
        C["controls:<br/>subcategories"]
        PART["parts: statement<br/>+<br/>guidance"]
        G --> SUB --> C --> PART
    end
    subgraph FRAMEWORK["AI RMF 1. 0<br/>core"]
        F1["GOVERN (19<br/>subcats)"]
        F2["MAP (18)"]
        F3["MEASURE (22)"]
        F4["MANAGE (13)"]
        F1 --> CAT
        F2 --> CAT
        F3 --> CAT
        F4 --> CAT
    end
    CAT["Total: 19<br/>categories,<br/>72<br/>subcategories"]
    style F1 fill:#bbf,stroke:#339
    style F4 fill:#bbf,stroke:#339
```

Every subcategory becomes a `control` carrying typed `parts`: the normative
`statement` text and implementation guidance. Community catalogs go further
and attach suggested actions, documentation questions and cross-reference
links, but the base model is the same standard catalog you would use for any
framework `[verified]`.

The immediate benefit is that the AI RMF stops being a 140-page PDF a
governance officer reads, and becomes a typed, queryable, versioned set of
controls that your tooling can walk. When AI RMF 1.1 ships, you diff the two
catalogs the same way you diff an ISM release in chapter 5, and you see
exactly which of your mapped controls changed.

## 8.3 Modelling an AI system as an OSCAL component

The cleaner win is describing your AI system itself. OSCAL has a model for
"a thing that implements controls", the Component Definition (you met it in
chapter 3). An AI model, a model-serving gateway, a guardrails service, a
data pipeline, or the policy that governs them are all components. The OSCAL
team's own description is that a component documents "the controls that are
supported in a given implementation of a hardware, software, service, policy,
process, procedure" `[verified]` — and an AI workload is precisely such an
implementation.

```mermaid
flowchart LR
    MDL["Component:<br/>LLM model v2.<br/>3"]
    GWY["Component:<br/>serving gateway"]
    GDL["Component:<br/>guardrails<br/>service"]
    DAT["Component:<br/>training-<br/>data pipeline"]
    POL["Component: AI<br/>use policy"]
    MDL --> CAP1["Capability:<br/>inference<br/>runtime"]
    GWY --> CAP1
    GDL --> CAP2["Capability:<br/>content safety"]
    DAT --> CAP2
    POL --> CAP3["Capability:<br/>governance"]
    CAP1 --> SSP["System Security<br/>Plan<br/>(one AI<br/>workload<br/>in the system)"]
    CAP2 --> SSP
    CAP3 --> SSP
    style SSP fill:#9f9,stroke:#0a0
```

Why this matters professionally: when a security architect uses a vendor's
model, the vendor can ship a component definition stating which controls that
model supports and how to configure for compliance. Your SSP then imports
that component instead of you re-writing, by hand, how every model you touch
handles content filtering, prompt injection and resource limits. This is the
same reuse story that FIPS-140-validated crypto components already tell; AI
workloads benefit from it several times over, because they vary so much by
deployment.

### What an AI component actually carries

For an AI model or service, the component definition is where you record the
things assessors keep asking for. The parts and props are the standard OSCAL
ones from chapter 3; what changes is the content:

- the version and lineage of the model, in the component's characteristics;
- the controls it satisfies, each with a link to the catalog control and a
  description of how;
- configuration options that change its security posture, such as the
  guardrails that must be on for content in scope;
- assessment tests, so the same checks run against every deployment of the
  component.

A useful discipline the pack recommends `[view]`: record model-card style
metadata (training provenance, intended uses, known limitations) as OSCAL
`props` and `part`s on the component. It keeps model cards and security
posture in the same graph, so an assessor can move from "which model" to
"which controls it satisfies" to "what evidence exists" without changing
datasets.

## 8.4 The Control Mapping model is the AI crosswalk

The most distinctive contribution OSCAL makes to AI security is not the
catalog or the component. It is the **Control Mapping** model, which exists
to express, in a computable way, how controls from different catalogs relate.
The model supports many-to-many relationships between controls drawn from
multiple catalogs and profiles simultaneously, with explicit relationship
types: `equivalent-to`, `equal-to`, `subset-of`, `superset-of`,
`intersects-with`, and `no-relationship` `[verified]`.

```mermaid
flowchart LR
    AI["AI RMF<br/>subcategory<br/>(e. g.<br/>MEASURE:<br/>testing metrics)"]
    ISM["ISM AI control<br/>(e. g. model<br/>resource<br/>limits)"]
    NIST["NIST 800- 53<br/>control"]
    AI == "subset-of" ==> NIST
    ISM == "superset-of" ==> AI
    NIST == "intersects- with" ==> ISM
    AI --> M1["AI RMF catalog"]
    ISM --> M2["ISM catalog"]
    NIST --> M3["800-53 catalog"]
    style M1 fill:#bbf
    style M2 fill:#bbf
    style M3 fill:#bbf
```

This is the machinery that lets an organisation answer questions like "which
of our AI RMF obligations are already covered by an ISM control we operate?"
and "when the ISM AI controls change, which of our AI subcategories are
affected?" — with the mapping being analyst judgement recorded as data
(`[view]` for the relationships here; they are illustrative, not
regulator-verified). The same anti-fabrication discipline from chapter 7
applies: the mapping is a human-maintained, versioned artefact, and the
relationship types keep it honest about whether one control *subsumes*,
*partially overlaps* or merely *mentions* another.

## 8.5 What the fed does, and the Australian angle

Because the pack is used in Australian contexts, this section names the
specifics that matter there.

The ISM now carries AI-specific controls. Two that were confirmed against
the current catalogue at the time of writing are that AI models are stored
in a non-executable file format (ISM-2072) and that resource limits are
enforced for AI models so they cannot consume unbounded compute (ISM-2091)
`[verified]`. ASD also publishes the advisory "Engaging with artificial
intelligence", which is aimed at using AI systems securely rather than
building them, and which sits alongside the ISM as the practical guidance
`[verified]`.

The 2025 use of AI-specific controls is a live area. One industry reading is
that the ISM added AI controls but kept much of the AI guidance advisory
rather than mandatory in the early 2025 update `[view]`. If you are standing
up an AI security baseline, treat the OSCAL mechanism here as your spine, and
expect the ISM's AI control set to keep growing on the quarterly cadence
described in chapter 5.

### The agentic blind spot

The pack's own experience mapping AI-agent concepts onto the ISM turned up a
genuine gap, worth repeating here because it is where OSCAL's honesty
mechanism helps rather than hurts. Some agentic-AI security concepts carry
no direct ISM control at all. A self-replication barrier, deployment-context
obfuscation, or in-process code-execution sandbox sufficiency do not map to a
single numbered ISM control `[verified]` from the pack's project work.

The OSCAL way to handle this is not to force a weak link. You record those
requirements with an explicit `no-direct-anchor` note and an empty ISM id,
alongside the AI RMF and component controls that do anchor. An honest
"this AI-specific requirement has no single ISM control" is defensible in an
assessment; a forced link to the nearest-guess control is not. This is the
same rule the pack states for the crosswalk generally, and AI amplifies it,
because the framework and the controls are both moving quickly.

## 8.6 What OSCAL buys you for AI specifically

Against the quieter alternative of adding AI categories to your existing
spreadsheet, an OSCAL spine changes the shape of the job:

- **Import, don't author.** The AI RMF catalog and the ISM AI controls both
  exist as data; you select a baseline rather than maintain the framework by
  hand.
- **The diff is the notification.** When AI RMF or the ISM updates, a diff of
  two OSCAL documents tells you which controls you mapped changed, in
  minutes rather than re-reading the framework.
- **Components encode vendor claims.** A model vendor's component definition
  is checked and reused, instead of each architect re-interpreting a vendor
  PDF.
- **The mapping is machine-checkable.** `subset-of` and `intersects-with` are
  not prose; a tool can walk them and surface an obligation you believed was
  covered but is only partially met.
- **Evidence attaches to control.** Assessment results in the Assessment
  layer tie to the specific control and component, so an AI red-team finding
  lands against the exact subcategory and model it concerns, and flows to a
  POA&M item for remediation.

None of these happen by turning OSCAL on. They need the tooling discipline of
chapter 7, and they cost what chapter 5 says adoption costs. But of every
domain this pack has examined, AI is where the return shows up fastest,
because the target moves fastest and the stakeholders (governance, security,
risk) are the most disconnected.

## 8.7 Pitfalls that are specific to AI

The pack adds three cautions beyond the general ones in chapter 5.

- **A catalog is not a policy decision.** Importing the AI RMF catalog and
  selecting a profile tells you which subcategories are in scope; it does not
  tell you which AI uses are permitted. That remains a governance decision
  you encode separately, e.g. as a policy component or in the profile's
  annotations.
- **Model cards and control posture are not the same test.** Documenting a
  model's intended uses is not the same as testing it. Keep model-card
  metadata as data, and keep the control satisfaction and assessment tests
  distinct, so an assessor can see both without conflating them.
- **Agentic behaviour breaks naive component boundaries.** An autonomous
  agent spans model, tools, memory and orchestration. Do not model it as one
  monolithic component; model it as a capability over several components, so
  a change in one (a new tool, a new memory store) is a diff you can see
  rather than a re-authoring of the whole agent.

## 8.8 Where this leaves you

On AI security, the honest summary is that OSCAL is not the answer to "is our
AI safe" — nothing in this pack, or the standard, makes that claim. OSCAL is
the mechanism by which your AI governance and its security controls stop
being a wall of PDFs and spreadsheets and become a typed graph you can select
from, diff against releases, validate, and attach evidence to. Because the AI
RMF is now shipped in OSCAL and the ISM keeps adding AI controls, the 
foundation for that graph already exists. The work left, as with every
chapter of this pack, is the mapping and the discipline, not the format.

<!-- pack-nav -->
---
**Previous:** [← 7. Adoption paths](07-adoption.md) · **Next:** [9. Competing products →](09-competitors.md)
<!-- /pack-nav -->
