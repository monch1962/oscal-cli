# Ch. 5 — The cross-walk and the traceability matrix

**Hat: White (facts).**

This chapter covers the two artefacts that make the "one spine, many overlays"
claim visible: the **cross-walk** (the analyst judgement that maps an ISM
control onto framework obligations) and the **traceability matrix** (the
rendered view of that across a system's controls). For you they answer "when a
control is not satisfied, what is actually at stake — which regulators, which
frameworks?"

## The core idea: one control, several obligations

An ISM control can serve several frameworks at once. A control requiring
outsourced cloud providers to undergo an IRAP assessment is relevant to APRA
CPS 234, to PSPF, and to SOCI CIRMP at the same time. The cross-walk is the
record that says so, and the matrix is the table that shows it.

```mermaid
flowchart LR
    C1["ISM<br/>control"] -->|"one spine"| P1["PSPF"]
    C1 --> P2["APRA CPS 234"]
    C1 --> P3["SOCI CIRMP"]
    C1 --> P4["Essential Eight"]
    style C1 fill:#ffd,stroke:#aa0
```

## Reading the map

Run the cross-walk against the Meridian fixture and you get this (real output
of the `map` verb):

```text
$ oscal-cli map --controls data/work/meridian-mutual-controls.json --policy data/au_mapping.rego
| Control | Title | Classification | Regulators | Mapped frameworks |
|---|---|---|---|---|
| ism-0009 | Supplementary security controls are identified for each system | PROTECTED | asd, apra | apra-cps234, essential-eight, pspf, soci-cirmp |
| ism-0043 | Systems have a cyber security incident response plan | PROTECTED | asd, apra | apra-cps234, pspf, soci-cirmp |
| ism-0141 | Service providers report cyber security incidents to a designated point of contact | PROTECTED | apra | apra-cps234, pspf, soci-cirmp |
```

Each row is one ISM control, and the last column lists every framework that
mapping says it serves. This is the "one control satisfying several frameworks"
spine rendered — which is exactly the property that makes a single ISM baseline
efficient across many obligations.

## Where the "satisfies" language must stop

The matrix says a control *maps to* a framework. It must not be read as saying
the control *satisfies* the framework — satisfaction is what the assessor records
(chapter 4) and what you, the authorising officer, decide. The cross-walk is a
*link*, made by an analyst and versioned. So the honest reading of a matrix row
is: "if this control is not satisfied, these framework obligations are the ones
at risk" — not "this control meets these obligations."

```mermaid
flowchart LR
    M["Matrix: a control<br/>maps to a<br/>framework"] --> Q{"Does mapping<br/>mean satisfied?"}
    Q -->|no| R["No: it is the<br/>assessor's view,<br/>then you decide"]
    Q -->|yes| W["Wrong reading."]
    style W fill:#fdd,stroke:#a00
```

## The traceability matrix

The traceability matrix is the same mapping rendered with the AU context of each
control (classification, Essential Eight level, sector, regulator). Here is the
real output against the Meridian fixture:

```text
$ oscal-cli matrix --controls data/work/meridian-mutual-controls.json
| Control | Title | Classification | Essential Eight | Sector | Regulators |
|---|---|---|---|---|---|
| ism-0009 | Supplementary security controls are identified for each system | PROTECTED | ML2 | finance | asd, apra |
| ism-0043 | Systems have a cyber security incident response plan | PROTECTED | — | finance | asd, apra |
| ism-0141 | Service providers report cyber security incidents to a designated point of contact | PROTECTED | — | finance | apra |
```

Notice ism-0009 carries `ML2` on the Essential Eight column while ism-0043 and
ism-0141 show `—` (they are not Essential Eight controls; the empty cell is the
honest row). The matrix gives you, at a glance, the AU posture context of every
control in scope — which baseline, which maturity, which sector, which
regulators.

## What this chapter adds to your decision

The cross-walk and matrix are the *consequence* layer. When chapter 4 shows a
control is Not Satisfied, this chapter tells you which obligations that touches:
a failed ism-0043 (incident response plan) is not a local issue — the matrix
shows it maps to APRA CPS 234, PSPF and SOCI CIRMP, so the residual risk lands
across several regulators at once. That is what gives weight to a single
finding in your review.

```mermaid
flowchart LR
    NS["Not Satisfied:<br/>ism-0043"] --> XM["Cross-walk:<br/>it serves<br/>CPS 234, PSPF<br/>+ SOCI"]
    XM --> RISK["Wider residual<br/>risk across<br/>regulators"]
    style NS fill:#fdd,stroke:#a00
    style RISK fill:#ffd,stroke:#aa0
```

The one sentence to hold onto: **the matrix shows the reach of a control, the
AR shows its status, and only you decide what the two together mean for
approval.**

<!-- pack-nav -->
---
**Previous:** [← Ch. 4 — What the assessor recorded](04-what-the-assessor-recorded.md) · **Next:** [Ch. 6 — What feels wrong, and the honest limits →](06-honest-limits.md)
<!-- /pack-nav -->
