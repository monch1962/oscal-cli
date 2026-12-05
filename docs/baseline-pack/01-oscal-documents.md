# 1. The OSCAL documents you own

**Hat:** White (the facts — what each document is, who authors it, who owns it).

Let me name the documents you are accountable for. OSCAL's four formal models
are the catalog, the profile, the system-security-plan (SSP), and the
assessment-results documents. As the baseline and cross-walk owner you
**own** the first two, **depend on** the fourth, and you hold a fifth artefact
that is yours alone: the **cross-walk**.

## The four models, who authors them

| Model | What it is | Author | Your role |
|---|---|---|---|
| Catalog | The full set of controls (the ISM) | Control-set owner (ASD, or your org's own baseline) | **You own the org's copy, versioned** |
| Profile | A selection of catalog controls — a baseline | You: the baseline/overlay owner | **You select it** |
| SSP | A system's plan, built against a profile | System owner / implementation team | You review it for baseline fit |
| Assessment results | What an assessor recorded | Assessor | You consume it (does the evidence match the map?) |

NIST's own role description is the decisive one here: a **profile is authored
by the baseline owner** — that is you. Nothing in the machinery writes your
baseline for you; it makes the choice visible and versioned.

## The fifth artefact: the cross-walk

The cross-walk is not one of OSCAL's four models. It is a **mapping record**:
for each of your organisation's controls, which ISM control it links to and on
what basis. It is the thing that answers "does ISM control X satisfy PSPF's
personnel security domain, APRA CPS 234 area 5, and SOCI CIRMP at once?".

```mermaid
flowchart LR
    subgraph Yours
        ISM[ISM<br/>catalog]
        BW[Cross-walk]
        MK[Profile<br/>baseline]
        FW[PSPF / APRA<br/>/ SOCI<br/>obligations]
    end
    ISM --> MK
    MK -.satisfies.-> FW
    BW -- links to --> ISM
    BW -- each control --> FW
```

## What you own, precisely

- **The org's ISM catalog** — fetched from the ASD mirror, pinned to a release
  version, and re-fetched when ISM ships a new release.
- **The profiles (baselines)** — the selection of controls at each
  classification / Essential Eight level the organisation builds to.
- **The cross-walk** — the analyst judgement that maps your control set onto
  the ISM controls, tagged as *contributes-to* or *overlaps*, never
  *satisfies*.

## What you touch but do not own

- The **SSP** — it is the implementers' and system owners' job to build against
  your profile. You review it for baseline fit.
- The **assessment results** — the assessor records findings against the
  baseline you defined. You read it to check the evidence still matches the map.

## How it shows up in this repo

The tools you will actually run in this pack map cleanly onto your ownership:

| Job | Verb | What it shows you |
|---|---|---|
| Pull the ISM catalog, pinned | `fetch --version` | A resolved baseline catalog |
| List a baseline | `apply` | The controls at a classification / E8 level |
| see how a control maps to frameworks | `map` | The cross-walk, rendered |
| see what changed between ISM releases | `diff` | added / removed / changed controls |
| check a document is well-formed | `validate` | Structural conformance |

## The one sentence to hold onto

You own the **catalog, the profiles, and the cross-walk**. Those three records
are what every extractor, implementer, and assessor builds on. When they are
well-formed, versioned, and reviewed, the whole model holds together; when they
diverge, everything upstream goes stale silently.

<!-- pack-nav -->
---
**Previous:** [← 0. What OSCAL is for a baseline and cross-walk owner](00-framing.md) · **Next:** [2. The JSON you own →](02-the-json-you-own.md)
<!-- /pack-nav -->
