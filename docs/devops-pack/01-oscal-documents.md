# Ch. 1 — The OSCAL documents you will meet

**Hat: White (facts).**

There are eight OSCAL models. An implementer does not need all eight; the
toolchain in this repo touches four of them, and only three will ever show up
in your day job. This chapter names those four and, for each, what "the file is
for" and who in the pipeline produces it. Current to OSCAL v1.2.3 [verified].

## The four documents

```mermaid
flowchart TD
    subgraph RULES["Control layer<br/>(what the<br/>rules are)"]
        CAT["catalog<br/>the controls,<br/>as a file"]
        PROF["profile<br/>a selected<br/>baseline<br/>slice"]
    end
    subgraph SYS["Implementation<br/>layer<br/>(what a sys­tem<br/>does)"]
        SSP["system-<br/>security-<br/>plan"]
    end
    subgraph ASM["Assessment<br/>layer<br/>(what was<br/>found)"]
        AR["assessment-<br/>results"]
    end
    CAT --> PROF
    PROF --> SSP
    SSP --> AR
    style SSP fill:#afc,stroke:#0a0
```

Read it left to right as a pipeline: rules get selected, a system states what it
does about them, and an assessment records what was found. Your day job
produces the highlighted node — the system security plan — and feeds the two
that change over time (catalog and, through the components register, the
implementation detail).

### catalog — the controls ("what the rules are")

The ISM itself is a catalog. It is a long, hierarchical file of controls, each
with an identifier (`ism-0009`), a statement, and properties. The ASD ships it
and a *resolved profile* per classification / Essential Eight level already
filtered to that baseline. As an implementer you usually *read* this, you do
not author it.

### profile — a selected slice ("which rules this system is assessed against")

A profile selects and tailors controls from one or more catalogs into a
baseline (for example, `#ISM_PROTECTED`). Your plan points at a profile by
`import-profile.href`. The architect or the baseline owner maintains this; your
toolchain resolves and reads it.

### system-security-plan — a system's statement ("the boundary, described")

This is the document `oscal-cli ssp` emits, and the one you will know best. It
says: this system imports this baseline, has this boundary, and implements
these controls via these components. Critically for you, it carries
`system-components` — the named assets a finding can bind to, each with a stable
uuid and any `props` you attach (such as a Terraform address). It is a
*description*. It never says controls are satisfied.

### assessment-results — what an assessment found ("findings, as data")

The assessor's output, produced when a populated workbook comes back. As an
implementer you rarely author this, but you will consume its findings to know
what to remediate. It is the closest thing to "the assessor's finding, in a
file you can diff next quarter."

## What you touch day to day

The toolchain's own data model is simpler than the full schema, because the CLI
is built to work on the parts that matter. The inventories it reads are plain
arrays of controls carrying the AU properties (`au:classification`,
`au:essential-eight`) that the resolved baselines use, plus the mapping props
that let the Rego overlay work. When you run `ssp`, it turns that inventory
into a conformant `system-security-plan` with `implemented-requirements` — one
per control.

```mermaid
flowchart LR
    subgraph IN2["Your inputs<br/>(from the repo)"]
        CTL["controls<br/>inventory<br/>(au props)"]
        COMP["component<br/>register +<br/>IaC state"]
    end
    subgraph OUT2["Your outputs<br/>(conformant<br/>OSCAL)"]
        SSP2["system<br/>security plan"]
        DRIFT["drift signal:<br/>stale +<br/>unmapped +<br/>changed"]
    end
    CTL --> SSP2
    COMP --> DRIFT
    style SSP2 fill:#afc,stroke:#0a0
    style DRIFT fill:#afc,stroke:#0a0
```

The main mental model for the whole repo, restated: one catalog (the ISM) is
the spine; every framework is an overlay expressed as rules over that catalog;
your system plan selects a baseline and names its components; and your register
keeps those components honest against your infrastructure.

**Takeaway:** of the four models, you produce the `system-security-plan`, you
read the `catalog` and `profile`, and you hand the `assessment-results` to the
teams who remediate. The glossary at the back lists the terms.

<!-- pack-nav -->
---
**Previous:** [← Ch. 0 — What OSCAL is for a platform engineer](00-framing.md) · **Next:** [Ch. 2 — The toolchain map: verbs to jobs →](02-toolchain-map.md)
<!-- /pack-nav -->
