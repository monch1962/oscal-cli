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
- **The hardening-catalogue flow does not close that exact loop today.** The
  workbook `assess` produces carries *catalogue* control-ids (`cis-*`, `sh-*`)
  — the CIS and NSA/OWASP hardening controls — which are not ISM controls. The
  `findings` ingest validates control-ids against a supplied catalog and **fails
  closed** on an unknown control:

```bash
oscal-cli findings --catalog testdata/ism-catalog.json --system demo-cluster \
  --input /tmp/kubernetes-scaffold.xlsx --format json
```

```text
error: ar: finding references unknown control "cis-1.2.10"
```

That is the tool being honest, not broken: it refuses to mint findings for
control-ids it cannot tie to a catalog. It means a populated hardening-catalogue
workbook is a **commit-ready record of your assessment**, but turning it into an
OSCAL `assessment-results` document requires either a mapping from the
hardening controls to an ISM baseline, or a catalog ingestion path for component
definitions — both of which are the obvious next steps for this toolchain, not a
claim that the loop already closes.

## How to act on that honestly

- Treat the populated hardening workbook as **your auditable record** of the
  instance assessment: it is locked on the baseline, open on your judgement,
  and diffable against a re-run next quarter.
- Use the **ISM-aligned flow** (`matrix --irap` → fill → `findings`) when the
  assessment must land in OSCAL `assessment-results` for controls that map to
  the ISM.
- Where a hardening control maps to an ISM control, record both in the same
  workbook so the mapping is explicit and greppable, not implicit.

The two flows share the same principle: the toolchain renders a scaffold and
records a view. Whether the view lands immediately in `assessment-results` (ISM
flow) or stays as a commit-ready workbook awaiting a mapping (hardening flow) is
a matter of catalog alignment — not of whether your judgement happened.

```mermaid
flowchart LR
    subgraph H["Hardening<br/>catalogue<br/>flow"]
        A["assess -><br/>scaffold"]
        F1["you fill it"]
        W["commit-ready<br/>workbook"]
    end
    subgraph I["ISM-aligned<br/>flow"]
        M["matrix --irap<br/>-> scaffold"]
        F2["you fill it"]
        AR["findings -><br/>assessment-<br/>results"]
    end
    A --> F1 --> W
    M --> F2 --> AR
```