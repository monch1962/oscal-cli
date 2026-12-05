# Ch. 3 — The boundary, described

**Hat: White (facts).**

The System Security Plan (SSP) is the system describing itself. For you it is
the document that answers "what is in scope, what does the system claim to do
about the controls, and what is the boundary I am being asked to approve?"
It is a *described* boundary and a *stated* plan — never a certification.

## The SSP in one diagram

A real SSP produced by this toolchain has exactly five top-level pieces. Here
is the shape, with the names you will see in the actual JSON:

```mermaid
flowchart TB
    subgraph SSP["The SSP"]
      M["metadata<br/>(title, version)"]
      IP["import-profile<br/>(which baseline<br/>it assesses<br/>against)"]
      SI["system-<br/>implementation<br/>(the boundary,<br/>described)"]
      CI["control-<br/>implementation<br/>implemented-<br/>requirements:<br/>which controls<br/>are in scope"]
      U["uuid (a stable<br/>identifier)"]
    end
    M --> IP
    M --> SI
    M --> CI
    U --- M
    style CI fill:#ffd,stroke:#aa0
```

Two details matter most for your review:

- **`import-profile` tells you which baseline.** The `href` names the resolved
  profile (for example `#ISM_PROTECTED`) that defines the controls the system
  is assessed against. If you know the baseline is wrong, nothing downstream is
  reliable — so this is the first thing to check.
- **`implemented-requirements` is a *statement*, not proof.** Each entry says
  "this control is in scope and here is the description." It does not certify
  satisfaction. It is the claim the assessor then tests.

## Reading a real one

Here is the opening of a real SSP emitted by the tool against a committed
fixture (`data/work/meridian-mutual-controls.json`). This is the boundary line
as it actually appears:

```json
{
  "system-security-plan": {
    "uuid": "7a476211-007e-43fc-b203-4e56acc7c35d",
    "metadata": {
      "title": "Meridian Core Banking",
      "last-modified": "1970-01-01T00:00:00Z",
      "version": "1.1",
      "oscal-version": "1.2.3"
    },
    "import-profile": {
      "href": "#ISM_PROTECTED"
    },
    "system-characteristics": {
      "system-ids": [ { "id": "meridian-prod" } ],
      "system-name": "Meridian Core Banking",
      "description": "System security plan for meridian-prod.",
      "system-information": { "information-types": [ { "uuid": "...", "title": "meridian-prod information",
        "description": "Information processed by meridian-prod; not characterised by this toolchain." } ] },
      "status": { "state": "under-development" },
      "authorization-boundary": { "description": "System boundary for meridian-prod; components are listed under system-implementation." }
    },
    "system-implementation": {
      "remarks": "System security plan for meridian-prod.",
      "components": [ { "uuid": "...", "type": "this-system", "title": "meridian-prod",
        "description": "System security plan for meridian-prod.", "status": { "state": "under-development" } } ]
    },
    "control-implementation": {
      "description": "Implemented control requirements for meridian-prod.",
      "implemented-requirements": [
        {
          "uuid": "...",
          "control-id": "ism-0009",
          "remarks": "Supplementary security controls are identified for each system",
          "props": [
            { "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" },
            { "name": "essential-eight", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "ML2" },
            { "name": "sector", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "finance" },
            { "name": "regulator", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "asd, apra" }
          ]
        }
      ]
    }
  }
}
```

Three things to notice as the reader:

1. **The `props` tell you the AU context on each control.** This requirement
   carries `au:classification: PROTECTED`, `au:essential-eight: ML2`,
   `au:sector: finance`, and `au:regulator: asd, apra` — the inputs the
   cross-walk uses to decide which frameworks it serves (more in chapter 5).
2. **The description is a claim, not evidence.** "Supplementary security
   controls are identified for each system" is what the system says it does. No
   evidence is attached here; that lives in the assessment results.
3. **It is deterministic.** The same inputs always produce the same UUID and
   the same bytes. When someone hands you a revised SSP, the difference between
   versions is a clean diff, not a re-read of two documents.

## The boundary is described, and that is the point

The SSP answers *what is in scope and what does the system say.* It cannot
answer *is it true* — that is what the assessor tests (chapter 4). The boundary
you approve is the boundary the SSP describes, so the first risk in any review
is a boundary that does not match reality: components not described, or
described components that do not exist. That is precisely the gap the
assessor's work is meant to close.

```mermaid
flowchart LR
    SSP["SSP says: a<br/>control is in<br/>scope, with a<br/>description"]
    AR["AR records: the<br/>assessor tested<br/>it, with a finding<br/>(what was<br/>observed)"]
    SSP --> GAP{Does the<br/>finding test<br/>the claim?}
    GAP -->|yes| CONF["Claim and<br/>record align"]
    GAP -->|no| WARN["Gap: untested<br/>claim (look<br/>closer)"]
    style SSP fill:#ffd,stroke:#aa0
    style AR fill:#ffd,stroke:#aa0
    style WARN fill:#fdd,stroke:#a00
```

This "claim versus recorded finding" pairing between the SSP and the AR is the
heart of your review, and it is the subject of the next chapter.

<!-- pack-nav -->
---
**Previous:** [← Ch. 2 — Who produced what](02-who-produced-what.md) · **Next:** [Ch. 4 — What the assessor recorded →](04-what-the-assessor-recorded.md)
<!-- /pack-nav -->
