# Ch. 5 — The living surface: drift against your infrastructure

**Hat: White (facts).**

The scaffold and the filled workbook in the previous chapters are a
point-in-time record. A cluster or an account does not hold still: deployments
land, resources are retired, new workloads appear. This chapter is the
`components` verb — the closest the toolchain comes to your instance's *living
surface*: it diffs the **governed component register** (the components you have
decided to assess and that you hold in the catalogue) against an
**infrastructure-as-code state snapshot** of what is actually declared.

## The signal is drift, not compliance

`components` answers one question: *"Is the set of components I govern in step
with what the IaC actually declares?"* It reports three classes:

- **stale** — components in the register that IaC no longer declares;
- **unmapped** — resources IaC declares that the register has not adopted;
- **changed** — components whose IaC address has changed.

It is a *change signal*, deliberately. It does not say a component is
misconfigured, insecure, or non-compliant. It says: the register and the real
surface have drifted, and drift is exactly the kind of thing you want to know
about before you re-assess against a stale baseline.

```mermaid
flowchart TD
    subgraph REG["Your governed<br/>register"]
        A["stale<br/>in register,<br/>gone from IaC"]
        C["changed<br/>same name,<br/>new address"]
    end
    subgraph IAC["Infra-<br/>structure<br/>as-code"]
        B["unmapped<br/>in IaC,<br/>not adopted"]
    end
    REG -->|"diff"| IAC
    A ~~~ C
    C ~~~ B
    style A fill:#fdd,stroke:#a00
    style B fill:#ffd,stroke:#aa0
    style C fill:#8ff,stroke:#08a
```

`stale` (red) are register entries the IaC no longer declares — a system that
may have been replaced. `unmapped` (amber) are IaC resources the register has
not adopted — new workloads you may have to scope. `changed` (blue) are
components whose IaC address moved — re-verify the evidence still points at the
right resource. All three are signals to re-scope, never verdicts on the
system.

Run it on the committed fixtures:

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
```

```text
stale: 3, unmapped: 2, changed: 0
  - core-banking-db  (address: aws:rds:db/core-banking-db)  (in register, absent from IaC)
  - fraud-models     (address: aws:sagemaker:endpoint/fraud-models)  (in register, absent from IaC)
  - retired-iam      (in register, absent from IaC)
  + core-banking-db-v2  (address: aws:rds:db/core-banking-db-v2)  (in IaC, not in register)
  + new-risk-engine  (address: aws:lambda:function/new-risk-engine)  (in IaC, not in register)
```

`-` is a register entry gone from IaC (retired or renamed); `+` is IaC
declaring something the register has not adopted (new workload you may need to
assess). The `@terraform-address:` provenance prop is how a register component
is tied back to the resource that declares it, so the line is greppable in your
infrastructure.

## Why this belongs in an instance-assessment pack

Re-assessment is a cadence, and a cadence is only as good as the freshness of
its baseline. Running `components` before you re-render the scaffold tells you
whether your *progressions* have changed:

- a **stale** component means your last assessment boundary no longer exists —
  the system you assessed may have been replaced;
- an **unmapped** resource means the account/cluster grew something you have
  not scoped — assess it before it becomes a blind spot;
- a **changed** address means the same-named component moved — re-verify the
  evidence you hold still points at the right thing.

The register + IaC snapshot is the same idea as the catalogue → scaffold flow
applied to *which* systems: a governed, diffable statement of what you hold in
scope, checked against what the infrastructure actually declares. It is a
symptom source for the assessor, never a verdict.

## Keep the boundary

`components` output is a **diff of declarations**. A `+ new-risk-engine` line
says "there is a new lambda you have not adopted into the register." It does
not say the lambda is weak, attacked, or non-compliant. The next `assess` run
you do will decide that — with you, testing the live system, recording the
finding.

<!-- pack-nav -->
---
**Previous:** [← Ch. 4 — Recording a finding, and the round-trip](04-recording-assessment.md) · **Next:** [Ch. 6 — What feels wrong, and the honest limits →](06-honest-limits.md)
<!-- /pack-nav -->
