# 1. Why OSCAL, why now

**Hat: Blue (framing)**

This chapter sets the frame for everything that follows. It says who this
pack is for, what problem OSCAL claims to solve, and how the pack is laid
out, so that when you reach the facts, the trade-offs and the verdict you are
reading them against a clear sense of what is being asked of you.

## 1.1 Who this is for

This pack is written for experienced security architects. That means people
who have done the work: you have selected baselines, written system security
plans, handed evidence to an assessor, sat in front of an authorising
officer, and lived through the annual or continuous-monitoring cycle. You
understand what a control actually is, and you are deeply aware that the
control documentation your organisation ships is often several versions behind
the reality it describes.

What you do not have is a working model of OSCAL. That is exactly what this
pack supplies. It is not a beginner's guide to compliance, and it does not
explain what a control is. It explains what OSCAL is, how its data is
shaped, what it buys you, what it costs you, and how to decide whether to
touch it. The tone assumes you can read a schema and follow a data-flow
diagram, because you almost certainly can.

## 1.2 The problem OSCAL claims to solve

Stand back and look at how compliance documentation is produced today in most
organisations, including good ones.

```mermaid
flowchart LR
    subgraph TODAY["Today:<br/>documents that<br/>assert"]
        W["Word SSP"] --> A1["An assessor<br/>reads it"]
        X["Excel control<br/>register"] --> A2["A spread of<br/>owners keep it"]
        Y["SharePoint<br/>evidence cache"] --> A3["Screenshots<br/>and logs"]
        Z["PDF audit<br/>report"] --> A4["A human<br/>compiles it<br/>again"]
    end
    A1 --> P["The authorising<br/>officer<br/>decides"]
    A2 --> P
    A3 --> P
    A4 --> P
    style P fill:#f99,stroke:#a00
```

The problem is not that these documents are inaccurate, though they often
are. The problem is that nothing about them is machine-readable in a way that
can be trusted and reused. The SSP is prose. The control register is a
spreadsheet whose column headings mean something different to every owner who
edits it. The evidence is in an unstructured cache. Every time the ISM or
the NIST 800-53 baseline or your own framework changes, a human has to
re-read, re-interpret and re-assert the same information.

OSCAL's claim is straightforward: express all of this as structured data,
against a standard, so that the catalog, the baseline you select, the plan of
how you meet it, the components you rely on, the evidence of how you fair and
the record of what you plan to fix are all the same kind of thing, and can be
diffed, validated, shared and reused.

```mermaid
flowchart LR
    subgraph OSCAL["With OSCAL:<br/>data that<br/>links"]
        C["Catalog<br/>(the controls)"] --> Pr["Profile<br/>(the baseline<br/>you pick)"]
        Pr --> SSP["System Security<br/>Plan<br/>(how you meet<br/>it)"]
        SSP --> AR["Assessment<br/>Results<br/>(evidence you<br/>offer)"]
        AR --> POAM["Plan of Actions<br/>and<br/>Milestones<br/>(what you will<br/>fix)"]
    end
    C -. "one spine" .-> MANY
    style SSP fill:#9f9,stroke:#0a0
```

The one-sentence summary, which this pack will test and not just repeat, is
that OSCAL turns your compliance narrative into a graph of connected, typed,
versioned data.

## 1.3 What OSCAL is not

Because it matters for every later chapter, be clear on the boundaries up
front.

- **OSCAL is a language, not a tool.** As the NIST project page puts it,
  OSCAL provides machine-readable formats; it ships with no automation
  capabilities of its own `[verified]`. It is closer to the role JSON plays
  for APIs than to the role a GRC product plays. This is the single most
  common misunderstanding, and it drives most of the disappointment around
  OSCAL adoption.
- **OSCAL does not tell you what good security is.** It encodes controls and
  baselines; it does not decide which baselines apply to you. That judgement
  remains a human and regulatory one.
- **OSCAL does not assess you.** An OSCAL document can describe how you
  implement a control and can carry evidence of assessment, but nothing in
  the format asserts that you are compliant, and no tool is required to
  believe a description. The assessment decision stays with assessors and
  the authorising officer.

You will see these boundaries tested hard in chapter 5. If you keep them in
mind, a lot of what otherwise looks like an OSCAL limitation is actually a
tooling gap, and a lot of what looks like a tooling win is actually the
format earning its keep.

## 1.4 How the pack is laid out

The pack follows De Bono's Six Thinking Hats as a deliberate learning arc,
so that you get facts before feelings, trade-offs before benefits, and a
verdict only after both sides are honestly on the table.

- **Chapter 2, the facts (White hat).** What OSCAL is, who made it, where it
  is in its lifecycle, the three layers and the eight models, and the
  serialisation formats. Neutral, citable, dense.
- **Chapter 3, the data formats (White hat, deep dive).** How each model is
  actually structured, with diagrams. This is the chapter to return to when
  you are looking at real OSCAL files.
- **Chapter 4, what architects feel (Red hat).** The gut reactions on first
  contact, named and explored, so that you can recognise them rather than be
  steered by them.
- **Chapter 5, the honest trade-offs (Black hat).** Adoption cost, tooling
  maturity, schema churn, the learning curve, and the uncomfortable FedRAMP
  adoption evidence. The counterweight to any hype.
- **Chapter 6, the benefits (Yellow hat).** What OSCAL genuinely buys you
  when it works, and the concrete shape of that value.
- **Chapter 7, adoption paths (Green hat).** Incremental ways in, build versus
  buy, OSCAL 2.0, and the specific Australian angle that matters if you sit
  in that jurisdiction.
- **Chapter 9, competing products (all hats).** OpenControl, the SCAP stack,
  proprietary GRC platforms, compliance-as-code tooling, and the spreadsheet
  baseline, scored honestly against OSCAL.
- **Chapter 10, decision framework (Blue hat, synthesis).** A structured way
  to decide whether, where, and how much OSCAL to adopt, leading to a verdict
  you can defend to your CISO or to yourself.

Two chapters do not sit under a single hat and are worth flagging up front.
**Chapter 3, the data formats**, is a White-hat deep dive long enough to be
its own study unit; it is the chapter you return to with a real OSCAL file in
front of you. **Chapter 8, OSCAL and AI security**, is an application chapter:
because AI governance is where the OSCAL models earn their keep fastest, and
because the AI RMF now ships in OSCAL, it gets a full chapter rather than a
passing mention.

## 1.5 How to read the verdict chapters

Two chapters carry the load of the judgement: the trade-offs (5) and the
benefits (6). Read them as a pair. The trade-offs are real and the benefits
are real, and the decision framework in chapter 9 exists precisely because
they do not cancel each other out. A mature read is not "is OSCAL good or
bad", it is "for this organisation, at this point, for this boundary, what is
the honest effort profile and the honest return". That is the question this
pack equips you to answer.

The evidence markers used throughout are worth restating: `[verified]` means
a claim you can check against the source cited in the glossary appendix;
`[view]` means an interpretation or industry position. Treat `[view]` claims
as the author of the pack's judgement, to be tested, not trusted.

## 1.6 What you will be able to do after reading

By the end you should be able to, without further research:

- Explain the three OSCAL layers and eight models and how they connect.
- Read a Catalog, a Profile, and an SSP and say what each construct does.
- Name the serialisation formats and the conversion story between them.
- State the honest adoption barriers, with the FedRAMP evidence in hand.
- State the genuine benefits, tied to concrete mechanisms rather than slogans.
- Score OSCAL against the realistic alternatives for your situation.
- Give a defensible, timeboxed verdict on adopting OSCAL in your organisation.

That is a lot. The chapters are short and the diagrams are meant to be
studied, not skimmed. Reading the whole pack once, taking an hour to sketch
your own version of the chapter 3 diagrams by hand as you go, will fix the
most of the value. The remaining value only lands when you open a real OSCAL
artifact, which is a chapter 7 action item.

<!-- pack-nav -->
---
**Next:** [2. The facts →](02-facts.md)
<!-- /pack-nav -->
