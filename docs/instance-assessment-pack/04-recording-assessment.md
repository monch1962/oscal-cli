# Ch. 4 — Recording a finding, and the round-trip

**Hat: White (facts).**

The scaffold from the previous chapter is the surface you work on. This
chapter is about the two things that happen on it: you record your judgement,
and — separately — you think about what round-trips back into OSCAL
`assessment-results`. The honest answer to "does my populated hardening
workbook flow back into `assessment-results`?" matters enough to state plainly
here, and it has a real shape you need to know before you rely on it.

## Filling the scaffold

For each row you test the live system and record, in your own words:

- **implementation** — what the running system *does* about this control;
- **evidence** — the artifact that shows it (config, command output, scan
  result);
- **assessor_finding** — one of the closed vocabulary: `Satisfied`,
  `Not Satisfied`, `Partially Satisfied`, `Not Assessed`;
- **auditor_notes** — anything an auditor re-reading later should know.

The drop-down constrains `assessor_finding`, and the factual columns cannot be
changed, so a filled workbook cannot drift the baseline while you work. A
defensible row after you inspect the cluster might read:

```text
domain             Admission Controller
control_id         cis-1.2.10
source_id          1.2.10
source             CIS Kubernetes Benchmark v2.0
control_description Ensure that the --enable-admission-plugins parameter ... does not include AlwaysAdmit
implementation     API server launched with --enable-admission-plugins=NodeRestriction
evidence           /etc/kube-apiserver.conf, line 12; observed ps <pid> output
assessor_finding   Satisfied
auditor_notes      Checked 2026-12-03; re-check after next deploy.
```

The workbook is the record of *your* judgement. It is not a certification —
nothing the toolchain emits ever asserts the system is hardened.

## What round-trips into OSCAL assessment-results

This is where the toolchain's two flows differ, and you need to know which one
you are in:

- **The ISM-aligned flow closes the loop.** `matrix --irap --format xlsx`
  produces the IRAP scaffold for *ISM* controls (`ism-*` ids); an assessor fills
  it; `findings --input wb.xlsx` ingests it back into an OSCAL
  `assessment-results` document. This is the documented round-trip in the
  assessor pack, and it works because the control-ids correspond to real catalog
  controls.
- **The hardening-catalogue flow now closes for the fixture baseline too.** The
  workbook `assess` produces carries *catalogue* control-ids (`cis-*`, `sh-*`)
  — the CIS and NSA/OWASP hardening controls — which are not ISM controls, so
  `findings` raises an error if you hand it an ISM catalog:

```bash
oscal-cli findings --catalog testdata/ism-catalog.json --system demo-cluster \
  --input /tmp/kubernetes-scaffold.xlsx --format json
```

```text
error: ar: finding references unknown control "cis-1.2.10"
```

That is the tool being honest, not broken: it refuses to mint findings for
control-ids it cannot tie to a catalog. The way to close the loop is to give it
a catalog that owns the hardening control-ids. This repo ships exactly that:
`data/work/kubernetes-hardening.catalog.oscal.json`, generated from the
component-definition's own implemented-requirements (and deterministically
regenerable — the CI gate catches a stale copy). With it, the filled hardening
workbook lands in `assessment-results` the same way the ISM one does:

```bash
oscal-cli findings --catalog data/work/kubernetes-hardening.catalog.oscal.json \
  --system demo-cluster --input /tmp/kubernetes-scaffold-filled.xlsx --format json
```

```json
{"assessment-results": {"uuid": "13bcd8de…",
  "import-ap": {"href": "urn:oscal-cli:assessment-instrument"},
  "results": [{
    "description": "Assessment results recorded for demo-cluster.",
    "start": "1970-01-01T00:00:00Z",
    "reviewed-controls": {"control-selections": [{"include-controls": [
      {"control-id": "cis-1.2.10"}, {"control-id": "cis-1.2.18"},
      {"control-id": "sh-admission-001"}, {"control-id": "cis-5.4.1"}]}]},
    "remarks": "Records the assessor's recorded view of each control; it does not assert implementation or certification.",
    "findings": [
      {"uuid": "…", "title": "Finding for cis-1.2.10", "description": "…",
       "props": [{"name": "assessor-status", "value": "Satisfied"}],
       "target": {"type": "objective-id", "target-id": "cis-1.2.10", "status": {"state": "satisfied"}}},
      …]}]}}
```

That catalog owns the four fixture controls with their provenance
(`source`/`source-id`/`domain` in each control's props). It asserts nothing
about any live system — it exists so the *findings* that name the controls can
be validated against a baseline that owns them.

**The honest remainder:** the catalog covers the fixture slice. The **full**
138-control hardening baseline still needs its real-source owning catalog
(a cloud-services-OSCAL artefact derivable from the same generation step) before
documented commands on the full catalogue close the loop. Until then, assess on
the fixture as this pack teaches, or map hardening controls to ISM controls and
use the ISM-aligned flow.

## Where the assessment-results document lives

An AR document records a *specific assessment of a specific system* — so it
belongs **with the project being assessed**, or in a **completely separate
compliance report**, never parked inside the toolchain repo. This repository
ships the fixtures and the tooling; it is not the home for anyone's real
assessment results. When you run `findings`, write the output to the assessed
project's own location (or its compliance-report store):

```bash
oscal-cli findings --catalog data/work/kubernetes-hardening.catalog.oscal.json \
  --system demo-cluster --input /tmp/kubernetes-scaffold-filled.xlsx \
  --format json > /path/to/the/assessed/project/assessment-results.json
```

The AR's determinism (identical inputs → identical bytes) is what makes that
placement safe: committed beside the project, it diffs cleanly against next
quarter's re-run, and the honesty note travels inside the document so it can
never be mistaken for a certification no matter where it lands.

## How to act honestly

- Treat the populated hardening workbook as **your auditable record** of the
  instance assessment: it is locked on the baseline, open on your judgement,
  and diffable against a re-run next quarter.
- Close the fixture loop with `findings --catalog
  data/work/kubernetes-hardening.catalog.oscal.json` and **place the AR with the
  assessed project or its compliance report** — not in this repo.
- Use the **ISM-aligned flow** (`matrix --irap` → fill → `findings`) when the
  assessment must land in OSCAL `assessment-results` for controls that map to
  the ISM.
- Where a hardening control maps to an ISM control, record both in the same
  workbook so the mapping is explicit and greppable, not implicit.

The two flows share the same principle: the toolchain renders a scaffold and
records a view. Whether the view lands immediately in `assessment-results` (ISM
flow) or via the owning hardening catalog, the judgement is yours, the honesty
note travels inside the document, and the AR's final home is the assessed
project's — never the toolchain repo.

```mermaid
flowchart LR
    subgraph H["Hardening<br/>catalogue<br/>flow"]
        A["assess -><br/>scaffold"]
        F1["you fill it"]
        W["commit-ready<br/>workbook"]
        ARH["findings -><br/>assessment-<br/>results"]
    end
    subgraph I["ISM-aligned<br/>flow"]
        M["matrix --irap<br/>-> scaffold"]
        F2["you fill it"]
        AR["findings -><br/>assessment-<br/>results"]
    end
    A --> F1 --> W --> ARH
    M --> F2 --> AR
    style ARH fill:#afc,stroke:#0a0
    style AR fill:#afc,stroke:#0a0
```

<!-- pack-nav -->
---
**Previous:** [← Ch. 3 — The baseline and the scaffold](03-baseline-and-scaffold.md) · **Next:** [Ch. 5 — The living surface: drift against your infrastructure →](05-components-drift.md)
<!-- /pack-nav -->
