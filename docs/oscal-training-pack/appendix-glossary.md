# Appendix: Glossary and sources

**Hat: reference.**

Every term the pack uses, in one place, with a one-line definition, plus the
primary sources the verified claims rest on. Terms specific to AI security
(from chapter 8) are collected in appendix section A.4.

## A.1 The OSCAL standard

- **OSCAL.** The Open Security Controls Assessment Language. A set of
  machine-readable formats for security and privacy control information,
  developed by NIST with FedRAMP.
- **Information model vs serialisation.** OSCAL defines one information model
  per model; the same model is bound to XML, JSON and YAML. The formats are
  clothes over one data model, not three formats.
- **Layer.** A grouping of OSCAL models by stage of the control lifecycle:
  Control, Implementation, Assessment.
- **Model.** One of the eight formal OSCAL structures (Catalog, Profile,
  Control Mapping, Component Definition, System Security Plan, Assessment
  Plan, Assessment Results, Plan of Action and Milestones).
- **Metaschema.** The schema language OSCAL's own schemas are defined in;
  from it the XML, JSON and YAML schemas are generated.
- **Metadata.** The required block in every OSCAL model holding title,
  version, publication date, OSCAL version, roles, parties, locations.
- **Back matter.** The shared block holding resources, citations and embedded
  graphics.
- **UUID / last-modified.** The two values that must change on every content
  change; tools use them to detect whether a document has changed.

## A.2 The eight models

- **Catalog.** The definitions of controls, arranged in nested groups, each
  control carrying statement parts and props.
- **Profile.** A selected, tailored baseline; imports catalogs and selects /
  alters controls.
- **Resolved profile.** A profile with its selection already applied, shipped
  as a catalog containing only in-scope controls. Choosing the artifact is
  choosing the baseline.
- **Control Mapping model.** The model expressing typed relationships
  (equivalent-to, equal-to, subset-of, superset-of, intersects-with,
  no-relationship) between controls across catalogs; the mechanism behind
  "one spine, many overlays".
- **Component Definition.** A declaration of which controls a hardware,
  software, service, policy or process supports, and how; reusable across
  system plans.
- **Capability.** A grouping of components that together satisfy controls no
  single component satisfies alone.
- **System Security Plan (SSP).** The description of how one system
  implements a selected baseline: imports a profile, describes system
  characteristics and implementation, and carries implemented-requirements.
- **implemented-requirements.** The SSP's per-control records, each with a
  control-id, a description of how the system satisfies it, responsible
  roles and status. Describes; never asserts satisfaction.
- **Assessment Plan.** The plan for assessing a system; references the SSP
  and the activities to be undertaken.
- **Assessment Results.** The record of activities, observations, findings
  and risks from an actual assessment.
- **Plan of Action and Milestones (POA&M).** The record of known risks and
  the plan to remediate them; always tied to a system.
- **prop / part.** The two enrichment primitives in every model: props are
  name/value data (where the ISM carries classification and regulator tags);
  parts carry partitioned prose (where statement text lives).

## A.3 Concepts that recur

- **One spine, many overlays.** A single OSCAL Catalog (the ISM) carrying
  multiple frameworks as overlays expressed against it, so one control
  satisfies obligations under several frameworks at once and the traceability
  matrix is computed, not re-authored.
- **Diff.** Comparing two versions of an OSCAL artifact; the uuid/last-modified
  discipline makes the diff meaningful.
- **Cross-walk / control mapping.** The analyst-maintained, versioned map
  between controls of different frameworks; real on-going work with a named
  owner, not something OSCAL automates.
- **`contributes-to` / `overlaps` / `satisfies`.** Relationship semantics the
  pack recommends for mappings, deliberately refusing to claim "satisfies"
  where a control merely overlaps or contributes.
- **Resolved profile for a classification.** The ISM's pre-filtered catalog
  per classification (e.g. PROTECTED) or Essential Eight level; choosing it
  is choosing the baseline.
- **IRAP.** The Australian Information Security Registered Assessors Program.
  An assessment, not an OSCAL certificate; reports remain DOCX/XLSX and the
  authorising officer decides.
- **ISM.** The Information Security Manual, ASD's security framework,
  shipped by ASD in OSCAL including AI controls.
- **essential eight.** ASD's prioritised baseline of eight mitigation
  strategies, in the ISM's resolved-profile form.

## A.4 AI security terms (chapter 8)

- **AI RMF.** The NIST Artificial Intelligence Risk Management Framework
  (AI 100-1), four functions GOVERN / MAP / MEASURE / MANAGE, in OSCAL form.
- **AI RMF function / category / subcategory.** The framework's structure
  (4 functions -> 19 categories -> 72 subcategories) which maps onto the
  OSCAL catalog `groups`/`groups`/`controls` shape.
- **Model card.** Structured metadata about an AI model (provenance, intended
  uses, limitations); the pack recommends carrying it as OSCAL props/parts on
  a component so it shares a graph with the security posture.
- **Component (for an AI system).** An OSCAL Component Definition describing
  an AI model, serving gateway, guardrails service, data pipeline, or policy,
  and the controls each supports.
- **Capability (for an agent).** The OSCAL construct for modelling an
  autonomous agent that spans multiple components (model, tools, memory,
  orchestration) as one capability.
- **no-direct-anchor.** A pack convention for an AI-specific requirement
  (e.g. self-replication barrier) that has no single ISM control; recorded
  honestly rather than force-mapping to a nearest-guess control.

## A.5 Sources

The `[verified]` claims in this pack rest on these primary sources,
retrievable at the time of writing:

1. NIST OSCAL project page (pages.nist.gov/OSCAL) for the definition of
   OSCAL as a language/format, the no-tool boundary, layers and models, and
   the download/versioning policy.
2. NIST CSRC "Open Security Controls Assessment Language" project page, for
   the eight models, the layer organisation, and release state.
3. NIST OSCAL model reference pages (pages.nist.gov/OSCAL-Reference and the
   per-model concept pages), for SSP organisation, catalog
   groups/controls/parts, component-definition key concepts and the
   uuid/last-modified rule.
4. NIST OSCAL development roadmap (pages.nist.gov/OSCAL/contribute/roadmap),
   for v1.2.x current state, v2 milestone plan, and forward-compatibility
   statement.
5. usnistgov/OSCAL releases and usnistgov/oscal-content, for the latest
   patch release (v1.2.3 at time of writing) and the AI RMF catalog
   (nist.gov/AI100-1/v1.0).
6. OScal-compass / compliance-trestle GitHub and docs, for Trestle as the
   OSCAL tooling layer (object management, validation, XCCDF/Tanium to
   results) and its OSCAL-complying posture.
7. OpenControl FAQ (open-control.org/faq), for the quote on the SCAP gap
   (results still required manual entry) and the complementary framing.
8. FedRAMP / NIST workshop material indexing OSCAL Foundation community
   feedback, for the listed pros (flexible, multi-framework, open) and cons
   (complex, ambiguous, hard to adopt, no tools), and the FedRAMP adoption
   and tooling-stance notes.
9. ASD "Engaging with artificial intelligence" and the ISM OSCAL catalogue;
   for the AI controls (model stored non-executable; resource limits
   enforced) and the ISM's native OSCAL delivery.
10. NIST AI RMF (NIST AI 100-1) and its OSCAL representation, for the AI
   RMF structure (4 functions / 19 categories / 72 subcategories) and the
   community/official catalog state.

**Verified-vs-view note (ethics of citation).** A `[verified]` marker means
the claim can be checked in one of the above. A `[view]` marker means an
interpretation, industry position, or this pack's own judgement. The pack's
specific recommendations (the AU adoption path in 7.6, the competition
scores in 9.3, the decision verdict in 10.6) are views and should be tested,
not cited. Nothing in this pack is legal or certification advice, and the
standard's own boundaries (chapter 1.3) mean no OSCAL document asserts
compliance or safety on its own.

<!-- pack-nav -->
---
**Previous:** [← 10. Decision framework](10-decision.md)
<!-- /pack-nav -->
