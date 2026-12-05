# Ch. 0 — What OSCAL is for a security assessor

**Hat: Blue (framing).**

You have run assessments the way they have been run for decades: a client
sends a control register or a spreadsheet, you test, you write findings back
in more spreadsheets or a report, and the officially correct version of what
you found lives in whatever document the authorising officer can point at.
OSCAL does not ask you to give any of that up. It asks you to change the
*medium* the material travels in, from word-processor documents and macros
to plain JSON files that are produced once and rendered many ways.

That change is the whole selling point, and it is worth being precise about
what it does and does not do before you invest in it.

## What OSCAL is

OSCAL (the Open Security Controls Assessment Language) is a set of JSON and
XML schemas published by NIST for representing the documents of a security
assessment as structured data. There are eight of them; the four that matter
to you as an assessor are:

- **catalog** — the controls themselves ("what the rules are");
- **profile** — a selected, baseline slice of a catalog ("which rules this
  system is assessed against");
- **system-security-plan** — a system's statement of what it does about those
  controls ("the boundary, described");
- **assessment-results** — what an assessment actually found ("your findings,
  as data").

The Australian connection: the ISM (Information Security Manual) is itself
published by the Australian Cyber Security Centre as an OSCAL catalog, with
a *resolved profile* per classification and per Essential Eight level. So
"assessing against the ISM" and "reading an OSCAL catalog" are the same act
in machine form.

## What OSCAL is NOT

- **It is not an automated assessor.** Nothing in OSCAL decides whether a
  control is satisfied. It records and relates; you judge.
- **It is not a GRC product.** It is a file format. GRC tools can consume it,
  but it does not need one.
- **It is not a single document that must be perfect.** It is a *family* of
  linked documents, produced by different teams, that reference each other by
  identifier. You will receive several of them at once.

## Where you sit in the picture

The assessment you run sits in the middle of a production line. Other teams
make the JSON that describes reality and intent; you make the JSON that
records what you found. OSCAL's contribution is that all of it is structured,
linked, and versionable.

```mermaid
flowchart LR
    subgraph TEAMS["Teams that<br/>produce<br/>JSON before<br/>you"]
        A["Regulator / ASD<br/>catalog +<br/>resolved<br/>profiles"]
        B["System owner<br/>system-<br/>security- plan"]
        C["Component<br/>reg. + IaC<br/>components +<br/>provenance"]
    end
    subgraph YOU["Your<br/>assessment"]
        D["You assess the<br/>JSON<br/>+ test the reality"]
        E["You fill the<br/>Excel<br/>template<br/>= your findings"]
        F["findings verb<br/>turns Excel<br/>into<br/>assessment-<br/>results<br/>JSON"]
    end
    subgraph AFTER["What your<br/>JSON becomes"]
        G["Artefact<br/>generation<br/>reports for<br/>stakeholders"]
        H["POA&M /<br/>remediation<br/>off the findings"]
        I["Next quarter's<br/>re- assess<br/>diffs cleanly"]
    end
    A --> D
    B --> D
    C --> D
    D --> E --> F
    F --> G
    F --> H
    F --> I
    style D fill:#ffd,stroke:#aa0
    style F fill:#afc,stroke:#0a0
```

You are the red node: the human judgement. The green node is the one piece of
*new* tooling you must learn — how your completed Excel template becomes a new
JSON payload (chapter 4). Everything else you already know how to do; the
difference is the medium it travels in.

## How to read this pack

The next five chapters are "what is true." Chapter 1 names the four models
you will meet. Chapter 2 maps each JSON payload to the team that owns it.
Chapter 3 shows you what those files actually look like when a client hands
them over. Chapter 4 is the heart — the feedback loop where your findings
become `assessment-results` JSON. Chapter 5 explains how your JSON, and the
other teams' JSON, are rendered into the reports stakeholders actually read.

Then two chapters tell you what to *feel* and be *careful* about: chapter 6
names the honest limits (and separates them from mere discomfort with the new
medium), and chapter 7 the benefits. Chapter 8 is the one to keep open while
you work: a paste-and-run walkthrough of a whole assessment against the
committed fixtures, offline.

One rule governs every command in this pack: **it is shown running against a
real committed fixture, and its output is the real output** — never a
hand-composed expectation. If a command would not run offline from this repo
as written, it is not in the pack.

## The boundary, restated

A command that prints "Satisfied" is echoing a value that a person recorded
in a workbook. It has not tested the control. Nothing in this toolchain can
or will certify a control as implemented. Your assessment remains the only
thing that can speak to that, and it is recorded as data — not handed to an
automaton to be rubber-stamped.

<!-- pack-nav -->
---
**Next:** [Ch. 1 — The OSCAL models you will meet →](01-oscal-models.md)
<!-- /pack-nav -->
