# Decision: cloud-service security controls as OSCAL component definitions (not catalogs)

> **For Hermes:** when the cloud-service security controls for individual service
> instances are assembled, recall this decision before encoding them. It is the
> record of a six-thinking-hats analysis (Dec 2026) on whether per-service-type
> controls belong in an OSCAL catalog. The verdict is *no — use component
> definitions* (Path A). See the "When the controls arrive" section for what to do.

**Status:** decided; implementation planned. The Path A tooling (a `component-def`
authoring verb + an `ssp --component-def` ingest + `validate` recognition) is
specced in
`docs/plans/2026-12-01-component-definition-authoring-and-ingest.md` — not yet
implemented.

---

## The question

We have security controls defined for individual cloud service instances — one
set of controls for each service type. The primary use case is a security
architect reviewing solutions at a **cloud service instance level**.

**Would turning these service-specific security controls into an OSCAL catalog
be in line with the spirit and intent of OSCAL?**

## The verdict (six thinking hats)

**Encoding per-service-type security controls as an OSCAL *catalog* is NOT in
line with the spirit and intent of OSCAL — but the underlying goal is, if you
pick the right model: encode them as OSCAL component definitions (Path A), and
let the architect review live in the SSP composition.**

### Why (White: what the OSCAL models are for)

From NIST's own docs:

- **Catalog** — a comprehensive collection of *controls from which an
  organization creates a baseline*. The canonical examples are SP 800-53, the
  ISM, FedRAMP baselines. A catalog is a **source control set** that other
  models reference. Controls "must first be defined" here to be used anywhere.
- **Profile** — a *selection/tailoring* of controls from a catalog (a baseline
  or overlay) for a purpose or classification.
- **Component Definition** — "a description of the controls that are **supported
  in a given implementation of a hardware, software, service, policy, process,
  procedure**". Vendors/publishers author these so an SSP author can import
  them. Supports capabilities (grouping components) and `control-implementation`
  at control- or statement-level. **This is the model built for "what this asset
  type carries".**
- **SSP** — describes *a system* and its controls. NIST explicitly says the SSP
  "allows control implementations to be described **at the system service
  level**" — i.e. instance/service-level review is a first-class, designed-for
  OSCAL use, not an edge case.

**The decisive phrase:** NIST's component-definition page describes exactly our
artefact — "one set of controls for each service type, describing what a given
service offering supports." By NIST's own definition that is a **component
definition** (a service, with the controls it supports, importable into an SSP),
not a **catalog**. And the review-at-instance use case maps to the SSP's
system-service-level control implementation.

### Why not a catalog (Black: risks/stress-test)

1. **Distorts the catalog's meaning.** A catalog is a *source control baseline*
   (like ISM). Putting a specific cloud service's controls in the catalog makes
   another baseline/profile import it *as a control source* — implying the
   service is a framework you select against. That is a category error and
   silently breaks the established "one spine / N overlays" model (ISM is the
   spine; a service type is not).
2. **Unit mismatch with the use case.** The catalog is abstract; reviewing a
   *specific solution built from specific service instances* is concrete asset
   review — SSP/component territory, not a control baseline.
3. **Cardinality / proliferation.** "One catalog per service type" × many types
   = catalog proliferation, each needing its own profile chain, UUIDs, versioning.
   Same anti-pattern as building a separate control model per framework.
4. **Lost reuse.** Encoding capability as a catalog loses the component
   behaviour actually wanted: which controls a service satisfies, at statement
   level, parameterised per configuration, importable into an SSP.
5. **Assessment/audit fit.** The assessment layer binds findings to a
   *component/subject*. A catalog has no place to bind an instance; a component
   does.

### Why it's still attractive (Yellow: genuine benefits)

- If the held "controls" are the *service's own published security baseline*
  (its internal requirements set), that abstract set *is* a legitimate catalog
  source — just like FedRAMP publishing a baseline. The intent question hinges
  on what the controls really are: a **source control set** (catalog) vs an
  **asset's implementation capability** (component).
- The core OSCAL win (one machine-readable set, versioned, diffable,
  tool-importable) accrues regardless of the container.
- The architect-review workflow is *better served* by composition: a profile
  (the solution's required baseline) + component definitions (per service type)
  imported into an SSP = "does this solution, built from these instances,
  satisfy the required controls?"
- The existing `oscal-cli` already ingests component definitions and SSPs
  (`components`, `ssp`, `matrix --irap`) — the plumbing is built for the
  component path.

### The creative resolution (Green: paths forward)

- **Path A (chosen): Component definitions, one per service type, grouped into
  a capability, imported into SSPs.** Each service type = a component; the
  "one set of controls" it supports = `control-implementation` mapped to the
  ISM/baseline it helps satisfy. Architect review = an SSP whose components are
  the chosen service instances, evaluated with `matrix --irap`. Textbook OSCAL.
- **Path B (only if the controls are genuinely the service's *own requirements
  source*, not a mapping onto ISM): a single "cloud service baseline" catalog +
  profiles per service type.** ONE catalog (no proliferation), and only when the
  data is truly source controls.
- **Path C (both, cleanly separated):** catalog = source control families kept;
  component definition = how each service instance supports them; SSP = the
  review assembly. Catalog never holds per-instance capability.
- **Path D (fallback if remaining as per-service files):** make each a *profile*
  referencing one shared source catalog, NOT N standalone catalogs.

### Red hat (gut)

Do not call it a catalog — reach for the component definition. "Controls in a
file" reads like a catalog, but an architect's instinct (an asset's capability
reviewed at instance level) points at component/SSP. The pull toward catalog is
familiarity — the exact trap.

### Synthesis / what would change this

Chosen: **Path A — component definitions**, reserved catalog only for genuine
source-baseline controls.

**What would make this wrong:** if the "controls" are actually the *service's
own published security baseline* (not a mapping of capabilities onto a shared
spine like ISM), then a single catalog-plus-profiles (Path B) is right; and if
there were no shared spine and no SSP composition planned, standalone per-service
catalogs would at least work though out of ideal intent. The next step is to
confirm what the controls really are before modelling.

---

## When the controls arrive — how to recall and act on this

1. **Re-read this file**, then do the half-hour check from the synthesis: are
   these per-service-type controls the service's *own baseline requirements*
   (→ single catalog + profiles) or how each service instance *helps satisfy* a
   shared baseline such as ISM (→ component definitions, Path A)? The
   likelihood is Path A.
2. **Prefer Path A:** model each service type as an `oscal-cli` component
   definition (controls supported, at statement level, parameterised per
   configuration option where useful), group them into a capability where they
   combine, then review a solution by composing the chosen instances into an
   SSP and running `matrix --irap`.
3. **Never** author one standalone OSCAL catalog per service type under normal
   circumstances — that is the anti-pattern this decision rejects.
4. State plainly in any deliverable that the component says a capability is
   *supported*; it never asserts the *solution* satisfies a control (the same
   honesty boundary carried everywhere else: the assessment layer records the
   assessor's view, it does not certify).
5. Re-examine this decision only if the controls turn out to be the service's
   own published baseline, or if the shared-spine assumption stops holding.