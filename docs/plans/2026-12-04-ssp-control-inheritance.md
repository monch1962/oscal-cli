# SSP control inheritance from provider component-definitions

**Status: IMPLEMENTED (2026-12-04) — decisions below were taken as recommended.**
**Decisions:** D1 all covering providers, sorted by component uuid; D3
`inheritance: inherited` as a namespaced prop (`shared` reserved, unused);
D2 (`--exclude-inherited` on findings) **implemented** — it takes
`findings --ssp`, because the SSP is the document that records what is
inherited, and it prints the ids it dropped rather than narrowing scope silently.

**Revised after review (2026-12-04, commit 2b7031a):** the binding's state is
`planned`, not `implemented`. The toolchain records what a provider's catalogue
*claims*; asserting implementation would contradict the boundary every other
document keeps ("describes or records, never certifies"). Inheritance stays
visible through the binding itself and the `au:inheritance` prop.
**Date:** 2026-12-04
**Decision owner:** the repo maintainer.

## The gap

`ssp` binds every implemented-requirement to the system itself. Even when
`--component-def` supplies a provider's definition that records `ism-1405` under
`aws-kms`, the emitted plan lists `aws-kms` as a component and then binds the
requirement to `this-system`, with `implementation-status: planned` and the
description "Recorded against the system; this plan does not characterise how
the control is implemented."

So a customer's plan claims **self-implementation for a control the provider
implements**. Three consequences:

- an assessor re-evidences controls the provider already evidences;
- the customer's actual obligation (configure and consume the service) is
  nowhere in the document;
- the provider catalogues this repo authors and ingests have no effect on the
  one artefact where they should matter.

## What the model allows — measured against OSCAL 1.2.3

- `oscal-ssp:implemented-requirement` requires `uuid` and `control-id`; it
  allows `props`, `set-parameters`, `responsible-roles`, `statements`,
  `by-components`, `remarks` — and **no `description`** (that field belongs to
  the component-definition flavour).
- `oscal-ssp:by-component` requires `component-uuid`, `uuid`, `description`;
  it carries `props` and `implementation-status`.
- `implementation-status.state` enumerates `implemented | partial | planned |
  alternative | not-applicable`. **There is no `inherited` state**, and no
  inheritance construct anywhere in the model. The state type also accepts any
  token, so a custom value is schema-legal — but outside the vocabulary every
  consumer enumerates.

Inheritance therefore has to be expressed as *which component implements the
requirement*, plus a prop that says why. That is the whole design.

## Proposed behaviour (Option A — recommended)

For each control in scope:

1. Look for a supplied component whose component-definition carries an
   `implemented-requirement` for that `control-id`.
2. **Found** → the requirement's `by-component` names the provider component,
   `implementation-status: planned` (see the revision note above), a
   `description` naming the provider artefact and capability, and a prop
   `inheritance: inherited` in the
   `https://github.com/monch1962/oscal-cli/ns/au` namespace.
3. **Not found** → current behaviour: `this-system`, `planned`, no prop.
4. **Several providers cover it** → bind all of them, ordered by component uuid
   so the output stays deterministic.

## Rejected alternatives

- **Emit `implementation-status: inherited`.** Schema-legal as a token, but any
  consumer enumerating the enum sees an unknown state; it buys nothing over a
  prop and costs conformance.
- **Keep the `this-system` binding and only annotate provenance.** The false
  claim ("self-implemented") survives, so the gap is not closed.

## Emitted shape (excerpt)

```json
"implemented-requirements": [{
  "uuid": "…",
  "control-id": "ism-1405",
  "remarks": "Implement access control using cryptography",
  "by-components": [{
    "component-uuid": "<aws-kms component uuid>",
    "uuid": "…",
    "description": "Supported by aws-kms (key-management) per its component-definition, which lists ism-1405; this plan records the catalogue's claim.",
    "implementation-status": { "state": "planned" },
    "props": [{
      "name": "inheritance",
      "ns": "https://github.com/monch1962/oscal-cli/ns/au",
      "value": "inherited"
    }]
  }]
}]
```

The wording is deliberately "implemented by X per its component-definition", not
"satisfied": the customer still owns configuration, and the toolchain still has
no evidence either way.

## Behaviour contract

- **Determinism holds.** The requirement uuid is derived from (system, control);
  the by-component uuid from (system, control, component), so adding a provider
  moves the binding, never the requirement.
- **No component-definition ⇒ byte-identical output** to today. The committed
  demo samples must not move.
- **Honesty preserved.** No new claim of satisfaction; the prop records
  provenance, not assurance.

## TDD plan — failing tests first, in this order

1. A component-definition covering `ism-1405` binds that requirement to the
   provider component with `inheritance: inherited` and state `implemented`.
   *(RED today: the binding is `this-system` and the state is `planned`.)*
2. A component-definition covering nothing leaves the output byte-identical to
   the current golden document.
3. Two covering providers bind both, ordered by component uuid.
4. An unknown `--capability` falls back to `this-system` with no prop.

## Open decisions for the reviewer

- **D1 — all providers or one?** Recommended: bind every covering provider,
  sorted. A shared control genuinely has several implementing components.
- **D2 — findings scope.** Should inherited requirements be excluded from the
  findings scaffold by default, since the customer cannot evidence them?
  Recommended: stay in scope, with an `--exclude-inherited` flag rather than a
  silent change to the workbook.
- **D3 — vocabulary.** `inheritance: inherited` in the `au` namespace, or a
  richer `responsibility: inherited|shared|owned`? Recommended: start with
  `inheritance` (two values), extend only when a shared-responsibility case
  needs the distinction.

## Non-goals

- No assessment-plan authoring, no evidence exchange with the provider, no
  responsibility-matrix rendering.
- No change to `component-def` authoring or to the mapping policy.

## Reopen conditions

- OSCAL gains a first-class inheritance or responsibility construct.
- Provider definitions start carrying objective-level `statements`, which would
  make per-objective inheritance (rather than per-control) the honest unit.
