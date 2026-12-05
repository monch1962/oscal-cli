# Ch. 2 — Who produces each JSON

**Hat: White (facts).**

The OSCAL graph you assess does not come from one place. Different teams
produce different payloads, at different cadences, and your "client" is really
a set of teams who hand you each other's JSON. Before you trust an artefact it
is worth knowing who owned it, because that tells you what it is able to
assert. This chapter maps every payload to its owner and to the truth it can
and cannot carry.

## The ownership map

```mermaid
flowchart TD
    subgraph REG["Regulator<br/>(ASD)"]
        CAT["catalog<br/>the ISM controls"]
        PROF["resolved profile<br/>per<br/>classification /<br/>E8"]
    end
    subgraph SYSO["System owner's<br/>team"]
        SSP["system-<br/>security- plan<br/>the boundary +<br/>statement"]
        COMP["component<br/>register / IaC<br/>state"]
    end
    subgraph ING["Ingestion /<br/>automation<br/>team"]
        LEG["legacy /<br/>connectors<br/>bring old stores<br/>in"]
        DRIFT["components<br/>change- signal<br/>keeps register<br/>honest"]
    end
    subgraph ASR["You, the<br/>assessor"]
        AR["assessment-<br/>results<br/>your findings"]
    end
    subgraph OUT["Stakeholders"]
        BOARD["board / CISO<br/>reports"]
        GRC["GRC tools"]
        POAM["POA&M owners"]
    end
    REG --> SYSO
    ING --> SSP
    COMP --> ING
    SYSO --> ASR
    ING --> ASR
    ASR --> OUT
    style ASR fill:#ffd,stroke:#aa0
    style AR fill:#afc,stroke:#0a0
```

## The ownership table

| OSCAL payload | Produced by | Cadence | It is able to state | It is NOT able to state |
|---|---|---|---|---|
| `catalog` (the ISM) | ASD, as published | Quarterly releases | What the controls are | Anything about one system |
| `profile` (resolved baseline) | ASD, as published | Quarterly releases | Which controls are in scope for a classification | That any system satisfies them |
| `system-security-plan` | The system owner's team, via `oscal-cli ssp` | At build, and on boundary change | That these controls are in scope; the boundary; the description | That anything is actually implemented |
| `system-components` (in the SSP) | The system owner / component register | At build, and on drift | Which named assets are inside the boundary, with IaC provenance | That an asset implements a control |
| `assessment-results` | **You**, via `oscal-cli findings` on the returned workbook | After the assessment | What you found, per control, against evidence you were shown | A certification — the authorising officer decides |
| `plan-of-action-and-milestones` | Remediation owners, from your findings | After your results feed in | What will be remediated and by when | That remediation happened |

## Two ownership truths that shape your trust

**First: the SSP is the system's own statement, so treat it as a claim.**
The team that owns the system writes "this control is in scope, and here is
the requirement description." That is the system describing itself — the same
as a client telling you in a meeting which systems exist. You would never
certify on the client's word alone; you test. OSCAL's SSP is that self-statement
in machine form, and it deserves exactly the same scepticism. The
`implemented-requirements` description is what the system *says* about a
control, not what a test established.

**Second: your `assessment-results` is the only payload in the graph you own,
and it is the one with honest teeth.** It records a controlled status
(`Satisfied`, `Not Satisfied`, `Partially Satisfied`, `Not Assessed`) plus the
implementation statement and the evidence you accepted. Because it is
structured and linked back to the SSP, it is auditable, diffable, and it feeds
the downstream artefacts directly — no one re-keys your findings into a
second register. That is the property that turns your report from a document
into data, and it is the whole reason this pack exists.

## What this means for how you assess

- **Verify the scope file against the reality**, exactly as you always have:
  the SSP names the boundary; you confirm the systems/components it names are
  the ones you can see.
- **Do not take the SSP's descriptions as evidence.** They are claims to be
  tested. Your Excel column for "implementation" is where you record what the
  system told you; your `evidence` and status are where you record what you
  established.
- **Know which payload is trustworthy for what.** The catalog is authoritative
  on the rules. The SSP is authoritative on the boundary's *claimed* extent,
  nothing more. Your results are authoritative on what you found.
- **The ownership label is the audit trail.** Each `RawRow`, each finding, and
  each AR payload carries a source. When you ask "who do I chase for this?",
  the answer is encoded in the file.

## What you actually remember from this chapter

1. **Four owners:** regulator (catalog/profile), system owner (SSP + components),
   automation teams (ingestion/drift), and you (assessment-results).
2. **The SSP is a self-statement — verify it.**
3. **Your AR is the only payload you own, and it is structured, not a memo.**
4. **Downstream artefacts read your findings as data** — floorboards stay
   honest because they are not re-keyed.

<!-- pack-nav -->
---
**Previous:** [← Ch. 1 — The OSCAL models you will meet](01-oscal-models.md) · **Next:** [Ch. 3 — The JSON you are given →](03-the-json-you-receive.md)
<!-- /pack-nav -->
