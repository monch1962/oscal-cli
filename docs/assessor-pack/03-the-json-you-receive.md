# Ch. 3 — The JSON you are given

**Hat: White (facts).**

When a client runs OSCAL the way the architect pack describes, you do not get
one document. You get a *set* of JSON payloads that reference each other. This
chapter shows you that set against the committed Meridian fixtures, with the
real shapes, so when a client hands you the batch you can read it the moment
you open the directory. Every file below exists in `testdata/` and
`data/work/` in this repo; the commands run offline as written.

## What the handover looks like

```mermaid
flowchart LR
    subgraph IN["The batch you<br/>receive"]
        CAT["catalog JSON<br/>(or the profile is<br/>implied)"]
        SSP["system-<br/>security- plan<br/>JSON"]
        COMP["components:<br/>register + IaC<br/>state"]
    end
    subgraph RD["You read it with"]
        V["oscal- cli<br/>validate -- file"]
        S["your own eyes<br/>on the JSON"]
    end
    IN --> RD
    RD --> SCOPED["a verified<br/>understanding<br/>of scope +<br/>boundary"]
    style SCOPED fill:#afc,stroke:#0a0
```

## The catalog: the rules in scope

A catalog tells you what the controls are. The committed fixture
(`testdata/ism-catalog.json`) is a miniature ISM carrying Australian props:

```json
{
  "catalog": {
    "uuid": "cat-ism",
    "metadata": { "title": "ISM (sample for demo)", "version": "2026.09.4" },
    "controls": [
      {
        "id": "ism-1637",
        "title": "An outsourced cloud service register is developed...",
        "props": [
          { "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" },
          { "name": "regulator", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "asd, apra" }
        ]
      }
    ]
  }
}
```

Read `id` (the control you assess), `title`, and the Australian `props` that
tell you the baseline. In the real ISM the controls live under nested `groups`
rather than a flat array; the tooling flattens that for you, and you can
safely treat the list as your scope.

## The SSP: the boundary as data

The `system-security-plan` is the system describing itself. An SSP emitted
from the Meridian inventory looks like this (the `system-implementation`
shown first, where the boundary and any named components live). Its
`last-modified` is the deterministic placeholder unless a date was supplied:

```json
{
  "system-security-plan": {
    "uuid": "60c09bbd-d29d-4fd6-afd7-cb3b8a11a9ca",
    "metadata": { "title": "meridian-core", "last-modified": "1970-01-01T00:00:00Z", "version": "1.0", "oscal-version": "1.2.3" },
    "import-profile": { "href": "#ISM_PROTECTED" },
    "system-characteristics": {
      "system-ids": [ { "id": "meridian-core" } ],
      "system-name": "meridian-core",
      "description": "System security plan for meridian-core.",
      "system-information": { "information-types": [ { "uuid": "...", "title": "meridian-core information",
        "description": "Information processed by meridian-core; not characterised by this toolchain." } ] },
      "status": { "state": "under-development" },
      "authorization-boundary": { "description": "System boundary for meridian-core; components are listed under system-implementation." }
    },
    "system-implementation": {
      "remarks": "System security plan for meridian-core.",
      "components": [ { "uuid": "...", "type": "this-system", "title": "meridian-core",
        "description": "System security plan for meridian-core.", "status": { "state": "under-development" } } ]
    },
    "control-implementation": {
      "description": "Implemented control requirements for meridian-core.",
      "implemented-requirements": [
        { "uuid": "...", "control-id": "ism-0009", "remarks": "Supplementary security controls are identified for each system" }
      ]
    }
  }
}
```

Two reading habits for an assessor:

- The `import-profile.href` tells you which baseline (here `#ISM_PROTECTED`)
  the plan claims to be assessed against. Note it, and match it to the profile
  you were told covers the system.
- Each `implemented-requirement` is a **description the system makes about
  itself** — it is the statement to be tested, not the evidence.

When the system carries named components, they appear in `system-implementation`
as `components`, each with its stable uuid, a `title`, the model's required
`type` and `description`, a `status`, and optional `props` holding IaC
provenance:

```json
"components": [
  {
    "uuid": "00000000-0000-4000-8000-000000000001",
    "type": "service",
    "title": "core-banking-app",
    "description": "core-banking-app component.",
    "status": { "state": "under-development" },
    "props": [ { "name": "terraform-address", "value": "aws:ecs:service/core-banking-app" } ]
  }
]
```

Those named components are where your findings can bind: instead of a finding
tagged only to the system, you can record "this control, this asset." The
component register that produced them comes in the same handover.

## The components package: register + IaC drift

The component register and the IaC state snapshot (`data/work/`) describe what
the governing team *thinks* exists and what infrastructure-as-code *actually*
declares. The drift between them is the change signal:

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
```

```
stale: 3, unmapped: 2, changed: 0
  - core-banking-db   (address: aws:rds:db/core-banking-db)   (in register, absent from IaC)
  - fraud-models      (address: aws:sagemaker:endpoint/fraud-models)  (in register, absent from IaC)
  - retired-iam       (in register, absent from IaC)
  + core-banking-db-v2  (address: aws:rds:db/core-banking-db-v2)  (in IaC, not in register)
  + new-risk-engine     (address: aws:lambda:function/new-risk-engine)  (in IaC, not in register)
```

For an assessor this is less about the drift and more about *boundary hygiene*:
a candidate asset (`new-risk-engine`) sitting outside the governed register is
exactly the kind of gap worth asking about during scoping. "Your register
says `new-risk-engine` does not exist, your IaC says it does — which is the
system I am assessing?" is a legitimate scoping question with a machine
answer.

## A first read of any file: `validate`

Before you read deep, run the conformant check — it confirms the file is a
well-formed OSCAL document of the claimed type (required metadata present,
control IDs unique). It is structural, not substantive: it proves the file is
*shaped* right, never that its content is true.

```bash
oscal-cli validate --file testdata/ism-catalog.json
```

```
ok: testdata/ism-catalog.json is a conformant catalog document
```

```bash
oscal-cli validate --file /tmp/meridian-ssp.json   # an SSP you wrote out
```

```
ok: /tmp/meridian-ssp.json is a conformant system-security-plan document
```

`validate` accepting both the flat-catalog shape and a nested-groups SSP is
deliberate — a real client may ship either, and both are read the same way.

What this check does **not** do: it does not run the Metaschema constraints the
reference implementation applies. A document can pass here and still be rejected
by `oscal-cli validate` from metaschema-framework — we learned that the hard way
when an `implemented-requirement` with no `by-component` and a prop named
`au:classification` both passed this check and failed theirs. The documents this
toolchain emits are checked against that implementation; anything hand-edited is
not, so when conformance is what you are relying on, run both.

## What you actually remember from this chapter

1. **The root key names the model** — read it first, every time.
2. **The catalog is the rules; the SSP is the system's self-statement.**
3. **`import-profile` tells you the baseline;** match it to what you were told.
4. **`system-components` names assets** so a finding can bind to one.
5. **The component drift signal surfaces scoping gaps** worth a question.
6. **`validate` confirms shape, never truth** — exactly the distinction that
   runs through everything OSCAL touches.

<!-- pack-nav -->
---
**Previous:** [← Ch. 2 — Who produces each JSON](02-ownership.md) · **Next:** [Ch. 4 — The feedback loop: your findings become JSON →](04-the-feedback-loop.md)
<!-- /pack-nav -->
