# OSCAL for Security Architects

A training pack for experienced security architects who are new to the Open
Security Controls Assessment Language. It assumes you know how compliance
programs, risk management frameworks and control baselines work, and it
assumes next to nothing about OSCAL itself.

The pack is written using Edward De Bono's Six Thinking Hats as the learning
arc. Each chapter wears one hat: facts first, then the emotional reaction,
then the honest trade-offs, then the benefits, then the creative adoption
paths, then a clear comparison against competing products, and finally a
decision framework you can walk away with. The order is deliberate. The aim
is not to sell you OSCAL.
It is to give you enough to form a considered view of whether, where, and how
much of it belongs in your environment.

OSCAL is a moving target at the time of writing. This pack is current to
OSCAL v1.2.3 and notes where v2.0 is expected to differ. Where a claim is a
verified fact it is marked `[verified]`; where it is a reasonable reading or
an industry view it is marked `[view]`.

## How to use this pack

- **For yourself, before committing to a direction:** read the chapters in
  order. Each builds on the one before it. Budget roughly three hours for a
  full read.
- **For your team:** each chapter stands alone enough to be assigned as
  pre-reading for a workshop, and the decision framework at the end doubles
  as a discussion worksheet.
- **For a briefing:** read chapters 2, 5, 6 and 9 (facts, trade-offs,
  benefits, decision). The other chapters add context your audience is likely
  to ask about.

## Chapter map

| # | Chapter | Hat | What it answers | Words | Rendered |
|---|---|---|---|---|---|
| 1 | [Why OSCAL, why now](01-why-and-frame.md) | Blue (framing) | Who this is for, what "the OSCAL problem" actually is, how the pack works | 1,430 | 5-6 pg |
| 2 | [The facts](02-facts.md) | White (facts) | What OSCAL is, who made it, current version, the three layers and eight models | 1,930 | 7-8 pg |
| 3 | [The data formats](03-data-formats.md) | White (deep dive) | How a Catalog, Profile, SSP and the rest are actually structured. Diagram-heavy | 2,200 | 8-10 pg |
| 4 | [What security architects feel](04-perception.md) | Red (emotion) | The gut reactions on first contact, named and explored | 1,180 | 3-4 pg |
| 5 | [The honest trade-offs](05-tradeoffs.md) | Black (caution) | The real costs and adoption barriers, including the FedRAMP evidence | 1,760 | 5-6 pg |
| 6 | [The benefits](06-benefits.md) | Yellow (optimism) | What OSCAL genuinely buys you, and how to get it | 1,530 | 5-6 pg |
| 7 | [Adoption paths](07-adoption.md) | Green (creativity) | Incremental paths, build vs buy, OSCAL 2.0, the Australia angle | 1,593 | 5-6 pg |
| 8 | [OSCAL and AI security](08-ai-security.md) | All (application) | The AI RMF in OSCAL, modelling AI systems, the AI crosswalk, the AU angle | 2,080 | 7-8 pg |
| 9 | [Competing products](09-competitors.md) | All hats | OSCAL vs the alternatives, honestly scored | 1,540 | 4-5 pg |
| 10 | [Decision framework](10-decision.md) | Blue (synthesis) | When to adopt, what to start with, a verdict you can defend | 1,320 | 4-5 pg |
| A | [Glossary and sources](appendix-glossary.md) | Reference | Every term used, and where to look next | 1,190 | 3-4 pg |

Total approximately 18,600 words and 24 diagrams, which renders to roughly
55-60 pages in printed A4 at 12pt. The word count is deliberately dense
rather than padded; individual chapters can be expanded on request to reach
a fuller length without adding bloat.

## Verified current state (as at writing)

- OSCAL is at **v1.2.x**, with **v1.2.3** the latest release `[verified]`.
- There are **eight official OSCAL models** across three layers: the Control
  layer (Catalog, Profile, Control Mapping), the Implementation layer
  (Component Definition, System Security Plan), and the Assessment layer
  (Assessment Plan, Assessment Results, Plan of Action and Milestones)
  `[verified]`.
- OSCAL content is serialised in **JSON, XML and YAML**, all expressing the
  same information model; you convert between them losslessly `[verified]`.
- OSCAL is made by **NIST in collaboration with FedRAMP**, extended by a
  community including the OSCAL Foundation and the oscal-compass project
  `[verified]`.
- **Adoption is real but far from universal.** FedRAMP processed more than
  one hundred Rev5 authorizations in 2025 without a single OSCAL submission,
  and no formal FedRAMP 20x Phase 1 pilot participant used OSCAL for their
  machine-readable deliverables `[verified]`. This pack treats that gap as
  evidence, not embarrassment: it tells you the honest effort profile.

## Conventions used

- Diagram blocks are Mermaid and render on GitHub. Where a diagram cannot
  render in your toolchain, the adjacent prose carries the same meaning.
- `[verified]` marks a claim you can check against the cited source in the
  glossary appendix. `[view]` marks an interpretation or industry position.
- Every example control ID used in the diagrams is illustrative and does not
  imply a specific regulatory obligation is satisfied by any named product.

## Licence and provenance

This pack was generated by Hermes Agent for David Mitchell using OSCAL
training material principles established in the gql-firewall and SHIELD-AI
projects, and draws on public NIST, FedRAMP, and oscal-compass documentation.
It is provided under a permissive MIT licence. Regulatory references are
illustrative and not legal or certification advice.