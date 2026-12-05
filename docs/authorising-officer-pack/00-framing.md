# Ch. 0 — What OSCAL is for an authorising officer

**Hat: Blue (framing).**

You have sat through accreditation reviews for years: a system owner submits a
plan and an assessment report, the assessor (or IRAP assessor) vouches for the
findings, and you decide whether the residual risk is acceptable. The material
has always travelled as word-processor documents and spreadsheets, and the
"officially correct" version of what was found lives in whatever file the
secretariat has decided to call authoritative.

OSCAL does not ask you to give any of that up. It changes the *medium* the
material travels in — from documents and macros to plain JSON files produced
once and rendered many ways. Everything else about your job is unchanged, and
the point of this pack is that the change to the medium is *your* gain, not an
imposition.

## What OSCAL is

OSCAL (the Open Security Controls Assessment Language) is a set of JSON and XML
schemas published by NIST for representing the documents of a security
assessment as structured data. The four that matter to you as the decision-maker
are:

- **catalog** — the controls themselves ("what the rules are");
- **profile** — a selected, baseline slice of a catalog ("which rules this
  system is assessed against");
- **system-security-plan** — a system's statement of what it does about those
  controls ("the boundary, described");
- **assessment-results** — what an assessment actually found ("the assessor's
  recorded view, as data").

The Australian connection: the ISM (Information Security Manual) is itself
published by the Australian Cyber Security Centre as an OSCAL catalog, with a
*resolved profile* per classification and per Essential Eight level. So
"assessing against the ISM" and "reading an OSCAL catalog" are the same act in
machine form.

## What OSCAL is NOT

- **It is not an automated decider.** Nothing in OSCAL decides whether a
  control is satisfied. It records and relates; you judge.
- **It is not a GRC product.** It is a file format. GRC tools can consume it,
  but it does not need one.
- **It is not a single document that must be perfect.** It is a *family* of
  linked documents, produced by different teams, that reference each other by
  identifier. You will receive several of them at once, as a set.

## Where you sit in the picture

You are the last node in a production line. Other teams make the JSON that
describes intent and the JSON that records what an assessor found. You consume
the result and decide. OSCAL's contribution is that everything upstream is
structured, linked, versioned, and — crucially for you — *diffable*, so you can
see exactly what changed since the last review rather than skimming two fat
reports.

```mermaid
flowchart LR
    subgraph UPSTREAM["Teams that<br/>produce the<br/>record"]
      A["System owner<br/>system security<br/>plan (boundary)"]
      B["Assessor<br/>assessment<br/>results (found)"]
      C["Baseline owner<br/>cross-walk<br/>(which control<br/>serves which<br/>framework)"]
    end
    subgraph YOU["Your decision"]
      D["You read the<br/>artefacts"]
      E["You weigh<br/>risk + evidence"]
      F["You decide:<br/>approve,<br/>approve with<br/>conditions, or<br/>not approve"]
    end
    A --> D
    B --> D
    C --> D
    D --> E --> F
    style D fill:#ffd,stroke:#aa0
    style F fill:#afc,stroke:#0a0
```

You are the amber node: the place where evidence becomes a decision. The green
node is the decision itself. Everything upstream of you is someone else's
machine-readable work, and everything downstream — the accreditation, the
conditions of approval, the POA&M that tracks remediation — hangs off what you
decide.

## How to read this pack

The next five chapters are "what is true." Chapter 1 names the artefacts you
will be handed and what each tells you. Chapter 2 maps each one to the team
that produced it, and the honesty that went into it. Chapter 3 shows you what a
system security plan actually looks like — the boundary, described. Chapter 4 is
the heart for you: reading what the assessor recorded and weighing findings.
Chapter 5 shows the cross-walk and the traceability matrix — how one ISM
control can satisfy several frameworks at once, which is what the "one spine,
many overlays" claim means and why it matters to your decision.

Then two chapters tell you what to *feel* and be *careful* about. Chapter 6
names the honest limits — what the records can and cannot tell you, and how to
tell a real limit from mere discomfort with a new medium. Chapter 7 names the
benefits tied to actual mechanisms, so the gains are concrete, not slogans.
Chapter 8 is the one to keep open while you review: a walkthrough that reads a
real SSP and a real assessment-results document against committed fixtures,
offline.

One rule governs every command in this pack: **it is shown running against a
real committed fixture, and its output is the real output** — never a
hand-composed expectation. If a command would not run offline from this repo as
written, it is not in the pack.

## The boundary, restated

A document that prints "Satisfied" is echoing a value that an assessor recorded
in a workbook. It has not tested the control, and it has not decided anything.
Nothing in this toolchain can or will certify a control as implemented — and
that is exactly as it should be, because it protects the one thing that is
yours alone: the decision. What you are being handed is more reliable evidence
to weigh, not a pre-digested verdict.

<!-- pack-nav -->
---
**Next:** [Ch. 1 — The documents you are handed →](01-the-documents-you-receive.md)
<!-- /pack-nav -->
