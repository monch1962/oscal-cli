# 3. The cross-walk: one spine, many frameworks

**Hat:** White (the facts — what the mapping is, and how it is decided).

This is the chapter that describes the artefact that is distinctively yours: the
**cross-walk**. It is the thing that survives or dies on first contact, because
it is a judgement, not a formula. OSCAL does not write it; it makes it visible,
versioned, and reviewable.

## The core idea: one spine, many overlays

The whole model rests on a single claim: **one ISM control can satisfy an
obligation under several frameworks at once.** A control that says
"outsourced cloud service providers undergo an IRAP assessment" is relevant to
APRA CPS 234 (information security), to PSPF (protective security), and to SOCI
CIRMP (critical-infrastructure risk management) — all at the same time. The
alternative is to maintain a separate control model per framework, which is
exactly what everyone is trying to escape.

```mermaid
flowchart LR
    C1[ISM<br/>control] -->|one spine| P1[PSPF]
    C1 --> P2[APRA CPS 234]
    C1 --> P3[SOCI CIRMP]
    C1 --> P4[Essential<br/>Eight]
```

The `map` verb is how you evaluate that claim against a real control:

```text
$ oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego
| Control | Title | ... | Mapped frameworks |
|---|---|---|---|---|
| ism-1570 | Outsourced cloud service providers undergo an IRAP assessment... | ... | apra-cps234, essential-eight, pspf, soci-cirmp |
| ism-1637 | An outsourced cloud service register is developed... | ... | apra-cps234, pspf |
| ism-2112 | Disable direct external data access for AI applications... | ... | pspf, soci-cirmp |
```

One control, several frameworks. That is the spine in action.

## What the cross-walk actually is here

In this repo the cross-walk lives as a **Rego policy** (`data/au_mapping.rego`).
Each rule states: *a control maps to framework X when its props satisfy this
condition.* For example, a control maps to **APRA CPS 234** when its
`au:regulator` prop includes `apra`; it maps to **SOCI CIRMP** when its
`au:sector` prop names a critical sector, or when it is tagged
`cirmp:applicable: enhanced`.

```mermaid
flowchart LR
    prop[Control props] --> R1{regulator<br/>has apra?}
    prop --> R2{sector<br/>finance?}
    R1 -->|yes| APRA[APRA CPS 234]
    R2 -->|yes| SOCI[SOCI CIRMP]
```

The framing rule from the ISM boundary analysis line you up for the honest
version: a control *contributes to* or *overlaps with* a framework obligation.
The cross-walk must never claim a control *satisfies* a framework by itself —
that is the assessor's and authorising officer's call, with evidence. The map
links; it does not certify.

## Why it is versioned, not buried

Because the cross-walk is a judgment that two things drift — the ISM (which
ships new releases) and the frameworks (PSPF/APRA/SOCI change on their own) —
the cross-walk must be a **standalone, versioned, diffable file**, not a note
buried inside control definitions. When either side moves, you revisit the map
and record the new basis. This is the on-going work that OSCAL makes visible.

## A worked truth: the mapping is analyst judgement

The rule `maps contains "apra-cps234" if { values("au:regulator")["apra"] }`
is a *hypothesis*: "any ISM control an APRA-regulated entity must evidence maps
to CPS 234." A real cross-walk record carries more than the rule — it carries a
**basis note** alongside each link, so a future reader knows why the link exists
and can challenge it. The fallback positions are the safe ones: a control with
**no** honest ISM anchor is recorded as *no direct anchor*, never linked to a
nearest-guess ISM control. A weak mapping is worse in an assessment than an
honest absence.

## The one sentence to hold onto

The cross-walk is a **versioned judgement** that says which ISM controls
*contribute to* which framework obligations, tagged over the control's props
and anchored to the release it was validated against. OSCAL and this
toolchain make that judgement visible and diffable; they do not decide it, and
nobody should believe they do.

<!-- pack-nav -->
---
**Previous:** [← 2. The JSON you own](02-the-json-you-own.md) · **Next:** [4. The quarterly diff: when the ISM changes →](04-the-quarterly-diff.md)
<!-- /pack-nav -->
