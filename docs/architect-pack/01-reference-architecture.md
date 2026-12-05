# Reference architecture: one OSCAL spine, N Australian overlays

## The model in one line

One control catalogue (the ISM), one implementation profile, and a set of overlay
mapping profiles carry every Australian framework. Nothing is re-built per
framework; each framework is expressed as rules about the same catalogue.

## Layers

```mermaid
flowchart TD
    subgraph DECISION["Decision<br/>(human)"]
        IRAP["IRAP report ·<br/>authorising<br/>officer (DOCX/<br/>XLSX)"]
    end
    subgraph EVIDENCE["Evidence<br/>(vendor- native)"]
        VENDOR["LZA/ CATS, Wiz<br/>→ OSCAL<br/>export"]
    end
    subgraph OVERLAYS["Overlays<br/>(Rego rules<br/>keyed to AU<br/>props)"]
        OL["apra- cps234 ·<br/>soci- cirmp ·<br/>pspf · essential-<br/>eight"]
    end
    subgraph SPINE["Spine (ASD-<br/>shipped<br/>OSCAL)"]
        ISM["ISM catalogue<br/>+<br/>resolved<br/>profiles<br/>per<br/>classification &<br/>Essential Eight<br/>ML1–ML3"]
    end

    ISM --> OL
    VENDOR -. OSCAL export .-> IRAP
    OL --> IRAP
    SPINE -.->|one control satisfies several frameworks| IRAP
```

## The spine

- ASD publishes the ISM as an OSCAL catalogue (v2026.09.4) plus **resolved
  profiles** per classification (NC / OFFICIAL:Sensitive / PROTECTED / SECRET /
  TOP_SECRET) and per **Essential Eight ML1–ML3**.
- Choosing the right resolved profile **is** the baseline-selection step. The
  catalogue is already filtered, so no client-side re-mapping of the control set
  is needed.
- A GitHub mirror gives machine-readable JSON/XML/YAML for programmatic intake.

## The overlays

Each framework is an overlay: a set of Rego rules that answer "for this control,
which obligations does it satisfy?" The same ISM control can map to APRA CPS 234
and SOCI CIRMP at once (see the traceability matrix output by `oscal-cli map`).

The AU `props` namespaces the overlays read:

- `au:classification`: NC / OFFICIAL:Sensitive / PROTECTED / SECRET / TOP_SECRET
- `au:essential-eight`: ML1 | ML2 | ML3
- `au:sector`: energy | health | transport | finance | government | …
- `au:regulator`: asd | apra | home-affairs (PSPF) | cisc (SOCI)
- `apra:notification-hours`: 24 / 72 / 480 / 20-business-days (assessment results)
- `cirmp:applicable`: baseline | enhanced

## The evidence and decision layers

- **Evidence** stays on vendor-native automation (LZA/CATS, Wiz) that exports
  OSCAL for interoperability. We do not force the evidence engine into a pure
  OSCAL internal model.
- **The decision** stays human: IRAP is an assessment, not a certification; the
  authorising officer decides, on DOCX/XLSX reports. OSCAL makes the inputs cheap
  and current; it does not replace the decision.

## Explicit non-goals

- Not a GRC platform, not a compliance engine, not an audit tool.
- Does not author the CSP's narrative, run control tests, or automate authorisation.
- The ISM <-> PSPF/APRA/SOCI cross-walk is real on-going work; the tool makes it
  visible and versioned, it does not write the mapping for you.

## Cross-framework recovery of the decision loop

This architecture reconstructs the OSCAL analyses in `~/Projects/six-thinking-hats/`:
for Australia, OSCAL is clearly way forward at the baseline layer (ASD ships it, no
competitor) and a multi-format posture remains right because evidence is vendor-native
and the report/decision is human. This doc is the implementation of that decision.

<!-- pack-nav -->
---
**Next:** [What OSCAL does — and does not do →](02-what-oscal-does-and-does-not-do.md)
<!-- /pack-nav -->
