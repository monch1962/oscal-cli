# Ch. 1 — The OSCAL documents you will meet

**Hat: White (facts).**

Four OSCAL document types matter for instance-level assessment. Three you
meet in the other packs; the fourth — the **component-definition** — is the one
that connects you, the assessor, to the cloud-service and Kubernetes
catalogues you are working from.

## The four in one table

| Document | What it holds | Who makes it | You read it as |
|---|---|---|---|
| **catalog** | The controls themselves ("what the rules are") | Regulator (e.g. ASD publishes the ISM as OSCAL) | The universe of controls |
| **profile** | A selected baseline slice of a catalog ("which rules apply to this system") | The system owner / a resolved profile | The in-scope rule set |
| **component-definition** | Named components and the controls each one *supports* | The catalogue author (cloud-services-OSCAL) | The baseline of what a service/domain can support |
| **system-security-plan** | A system's statement of what it does about the controls ("the boundary, described") | The system owner (`ssp`) | The intended boundary |
| **assessment-results** | What an assessment actually found ("your findings, as data") | The assessor (`findings`) | The defensible record |

## Catalog vs component-definition — the distinction that matters here

The catalog is a nested list of *controls*. A component-definition is a list of
*components*, each of which names the controls it can support. That is the
whole reason `cloud-services-OSCAL` exists as component definitions rather than
catalogues: an `aws-kms` component says *"the KMS service can support these
key-management controls"* — it does not say the ISM catalog has a new control
called `aws-kms`. The two documents ask different questions:

- **Catalog:** "what must be satisfied?"
- **Component-definition:** "what can this component help satisfy?"

```mermaid
flowchart LR
    subgraph C["The<br/>catalogues"]
        CAT["catalog<br/>must be<br/>satisfied"]
        DEF["component-<br/>definition<br/>can support"]
    end
    subgraph S["Your system"]
        SSP["system-<br/>security-pl<br/>boundary<br/>described"]
        AR["assessment-<br/>results<br/>findings<br/>recorded"]
    end
    CAT -. "baseline" .-> SSP
    DEF --> AR
    style DEF fill:#afc,stroke:#0a0
    style AR fill:#afc,stroke:#0a0
```

For an instance assessment you need **both** ends aligned: the in-scope controls
(a baseline) on one side, and the components you actually run on the other. The
component-definition is what lets you say *"here is the hardening baseline for
the Kubernetes domains I am assessing, with provenance for each control."*

## What the catalogue's component-definition actually looks like

Every component is `type: "policy"` (a security domain) carrying one
`control-implementation` whose `implemented-requirements` list the hardening
controls it supports, each with provenance props (`source`, `source-id`):

```json
{"uuid": "a99a31ed-de21-4f0b-8c2e-222222222222", "type": "policy",
 "title": "Admission Controller",
 "control-implementations": [{"source": "https://www.cisecurity.org/benchmark/kubernetes/",
   "implemented-requirements": [
     {"control-id": "cis-1.2.10",
      "description": "Ensure that the --enable-admission-plugins ... does not include AlwaysAdmit",
      "props": [{"name": "source", "value": "CIS Kubernetes Benchmark v2.0"},
                {"name": "source-id", "value": "1.2.10"}]}]}]}
```

The committed fixture this pack uses throughout is the same shape, truncated to
two domains (`Admission Controller`, `Secrets`) so every command runs offline:

```bash
oscal-cli validate --file data/work/kubernetes-hardening.component-definition.json
# ok: data/work/kubernetes-hardening.component-definition.json is a
#     conformant component-definition document
```

Real output, from the real binary, against a committed file. That fixture is a
*slice* of the cloud-services-OSCAL Kubernetes catalogue — if you want the full
eleven domains and 138 controls, that repository's
`kubernetes/kubernetes.component-definition.oscal.json` is the same shape and
behaves the same way under every command in this pack.

## Which end you own

- The **catalogue** is maintained upstream (cloud-services-OSCAL). It is
  deterministically regenerated and gated in CI, so you can trust it is a
  consistent baseline — but it is *not* your instance.
- The **component-definition** in the catalogue is the *scale and provenance*
  of what you will assess.
- **Your** document is the populated workbook and the findings you record
  against it. That is the part no tool manufactures.

The next chapter draws the exact line: where a running system stops being the
catalogue, and why nothing the catalogue says ever certifies the system.

<!-- pack-nav -->
---
**Previous:** [← Ch. 0 — What this pack is for, and what it must never claim](00-framing.md) · **Next:** [Ch. 2 — The instance vs the catalogue →](02-the-instance-boundary.md)
<!-- /pack-nav -->
