# Ch. 2 — Who produced what

**Hat: White (facts).**

This chapter maps each artefact to the team that produced it — and, just as
importantly, to what *kind* of honesty went into it. For an authorising officer
the question "who made this and what did they actually claim?" is the question
that decides how much weight to give the record.

## The ownership map

```mermaid
flowchart LR
    subgraph RULES["The rules"]
      ASD["ASD publishes<br/>ISM catalog<br/>+ resolved<br/>profiles"]
      BASE["Baseline owner<br/>picks the<br/>profile the<br/>system is<br/>assessed on"]
    end
    subgraph CLAIM["The claim"]
      OWN["System owner:<br/>the SSP (the<br/>boundary,<br/>described)"]
    end
    subgraph RECORD["The record"]
      ASS["Assessor:<br/>assessment<br/>results (what<br/>they found)"]
      MAP["Baseline owner:<br/>the cross-walk<br/>(which control<br/>serves which<br/>framework)"]
    end
    ASD --> BASE
    BASE --> OWN
    OWN --> ASS
    MAP --> ASS
    style OWN fill:#ffd,stroke:#aa0
    style ASS fill:#ffd,stroke:#aa0
    style MAP fill:#ffd,stroke:#aa0
```

## The kinds of statement — and how much to trust them

Every artefact you read is making a different *kind* of claim, and they are not
all equally strong. This is the single most useful framing for your review:

| Artefact | Producer | Kind of statement | Trust it as |
|---|---|---|---|
| ISM catalog / profile | ASD + baseline owner | "These are the rules." | Authoritative rules |
| System Security Plan | System owner | "This is our boundary; here is what we do." | A claim, by a party with a stake |
| Assessment Results | Assessor | "This is what we found for each control." | A recorded professional view |
| Cross-walk / matrix | Baseline owner | "This control serves this framework." | Analyst judgement, versioned |

The key distinction is between the **claim** (the SSP says "control X is in
scope and here is our description") and the **recorded finding** (the AR says
"the assessor marked control X as Satisfied, with this evidence"). One is the
system speaking about itself; the other is an independent assessor speaking
about what they observed. Your decision needs both, but they answer different
questions.

## The honesty that went into each one

Each producer made a choice that determines how much you can trust the record:

- **The system owner** describes intent and boundary. They have a legitimate
  interest, so the SSP is where the *claim* lives — and it is the document the
  assessor then tests against reality.
- **The assessor** records what they found, against the controlled status
  vocabulary. Their integrity is the load-bearing part: the AR is only as good
  as the assessor's willingness to record what they actually saw.
- **The baseline owner** maintains the cross-walk. It is *analyst judgement*
  (whether control X genuinely serves framework Y), kept versioned and reviewed
  so the linkage does not silently rot. It links and records; it never certifies.

```mermaid
flowchart LR
    subgraph TRUST["Why you can<br/>weigh each<br/>artefact"]
      S1["SSP: versioned<br/>+ deterministic<br/>(same claims<br/>every read)"]
      S2["AR: assessor's<br/>recorded view,<br/>deterministic,<br/>diffable"]
      S3["Cross-walk: one<br/>named owner,<br/>reviewed on a<br/>cadence"]
    end
    style S1 fill:#ffd,stroke:#aa0
    style S2 fill:#ffd,stroke:#aa0
    style S3 fill:#ffd,stroke:#aa0
```

## The one question this chapter answers

When someone hands you a record, ask: **who produced it, and what kind of
claim is it?** A claim from the system owner, a recorded view from the
assessor, and a judgement from the baseline owner all carry the word "control"
and all deserve *different* weight in your decision. The toolchain groups them
under clear root keys precisely so you can tell them apart at a glance.

<!-- pack-nav -->
---
**Previous:** [← Ch. 1 — The documents you are handed](01-the-documents-you-receive.md) · **Next:** [Ch. 3 — The boundary, described →](03-the-boundary-described.md)
<!-- /pack-nav -->
