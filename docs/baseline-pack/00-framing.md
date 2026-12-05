# 0. What OSCAL is for a baseline and cross-walk owner

**Hat:** Blue (framing the whole arc).

You are not suddenly an engineer. You are a compliance analyst who is handed
control of the most load-bearing record the organisation keeps: the choice of
which security controls it builds to, and the claim that those controls satisfy
the frameworks regulators care about. OSCAL simply changes *how that record is
kept* — from prose and spreadsheets that re-key the same facts in four places,
to versioned JSON files produced once and rendered many ways.

This chapter frames the arc the rest of the pack walks. It is deliberately
short: it tells you where you fit, what that means, and exactly what each later
chapter is for.

## Where you fit in the OSCAL model

OSCAL is four machine-readable document types. Your role touches two of them
directly and depends on a third:

```mermaid
flowchart LR
    A[Catalog] --> B[Profile]
    B --> C[SSP]
    C --> D[Assessment<br/>Results]
```

- **Catalog** — the full set of controls (the ISM). This is the source.
- **Profile** — a selection from the catalog (a baseline). This is what a system
  is built to.
- **SSP** — a system's plan, built against a profile.
- **Assessment results** — what an assessor recorded.

Your ownership: the **catalog** (as the org's copy of the ISM, versioned), the
**profile** (the baseline you select), and the **cross-walk** — a fifth artefact
that is not one of OSCAL's four models but rides alongside: the link from ISM
controls to PSPF, APRA and SOCI obligations.

```mermaid
flowchart LR
    subgraph Yours
        C[Catalog]
        P[Profile<br/>baseline]
        X[Cross-walk]
    end
    P -.built to.-> S[SSP]
    X -.evidence.-> A[Assessment]
```

The implementers build to the profile; the assessors record against the
baseline; you keep the profile and the cross-walk true. If your record is
wrong, everything upstream is wrong — quietly.

## What this pack will not do

- It will not teach you the ISM, Essential Eight, PSPF, APRA CPS 234 or SOCI.
  You already know those.
- It will not certify anything. Nothing in OSCAL certifies.
- It will not make you a programmer. The commands are a handful of verbs with
  flags; you paste them, read the output, decide.

## The arc, chapter by chapter

1. **The documents you own** — name the catalog, profile, and cross-walk.
2. **The JSON you own** — read a resolved-profile catalog.
3. **The cross-walk** — how one ISM control satisfies several frameworks.
4. **The quarterly diff** — what happens when the ISM ships a new release.
5. **Ownership and cadence** — the review loop that keeps the map honest.
6. **The honest limits** — what this does not fix.
7. **The benefits** — what you gain, tied to how it works.
8. **Working it** — the whole flow, paste-and-run, offline.

## The one sentence to hold onto

You are the owner of the record that says **what the organisation promises to
do** (the baseline) and **why that promise answers its regulators** (the
cross-walk). OSCAL makes that record versioned, diffable, and reviewable — it
does not write it for you, and it does not decide it for you. When the ISM
moves, you are the person who notices, decides, and moves the record. That is
the job, and it was always the job; this pack just shows you the new filing
cabinet.

<!-- pack-nav -->
---
**Next:** [1. The OSCAL documents you own →](01-oscal-documents.md)
<!-- /pack-nav -->
