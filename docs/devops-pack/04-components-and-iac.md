# Ch. 4 — The component register and your infrastructure

**Hat: White (facts).**

This is the chapter that is most *yours*. OSCAL's component model (chapter 1)
lets a system plan bind findings to named components. But a register of
components is only as good as its correspondence to reality — and you are the
person who knows whether the thing the register claims still exists. The
`components` verb turns that ordinary drift check into something a machine can
name for you.

## The setting: a governed register vs an IaC snapshot

Your organisation keeps a **governed component register** — the list of assets a
finding may bind to (from the same inventory that populates the plan's
`system-components`). Meanwhile your infrastructure-as-code declares the
resources that actually exist. The two are meant to agree. When they drift,
that drift is signal.

The tool takes two flat JSON arrays keyed on component `name` (and optional
`type` / `address`), and reports the difference. The IaC side is flattened by
you first — a per-tool one-liner, since Terraform, BICEP and CloudFormation each
emit their own shape (structure-coupled, adjust to your layout). For Terraform:

```bash
terraform show -json | jq -r '.values.root_module.resources[] | {name, type}'
```

## The drift signal

Run the diff against the committed Meridian register and IaC snapshot:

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
  + new-risk-engine     (address: aws:lambda:function/new-risk-engine)  (in IaC, not in register)
```

Three kinds of signal, each with a distinct meaning:

- **stale (in register, absent from IaC):** the register claims an asset your
  infrastructure no longer declares. Either it was retired and the register
  lags, or it was renamed. The address column is the tell: `core-banking-db`
  and `core-banking-db-v2` share no address here — this is a genuinely stale
  entry, not a rename.
- **unmapped (in IaC, not in register):** a candidate new asset your governed
  register has not adopted. `new-risk-engine` is infrastructure-as-code
  reporting an asset nobody has taken ownership of — the thing your team most
  wants a machine to surface, because it is exactly what "drift" means in
  practice.
- **changed (same name, different type):** a type drift on a matched name —
  the same governed name now declares a different kind of resource.

## The honesty boundary here

Read the tool's philosophy carefully, because it is what keeps this useful:

**A discovered resource is never automatically adopted.** When IaC reports an
asset your register has not taken on, the tool flags it (`+` row) and a human
decides. Adoption stays a governance act. The `components` verb only *reads*
both files; it never writes the register, never emits a uuid, never touches the
plan, and never claims a discovered resource satisfies a control. It is a
change signal.

```mermaid
flowchart TD
    subgraph L["Left: your<br/>register"]
        R1["core-banking-<br/>app"]
        R2["core-banking-<br/>db"]
        R3["fraud-models"]
        R4["retired-iam"]
    end
    subgraph R["Right: your<br/>IaC state"]
        I1["core-banking-<br/>app"]
        I2["core-banking-<br/>db- v2"]
        I3["new-risk-<br/>engine"]
        I4["fraud-models"]
    end
    R2 -. stale .-> I1
    R3 -. stale .-> I2
    R4 -. stale .-> I3
    I2 -. unmapped .-> R2
    I3 -. unmapped .-> R3
    style R2 fill:#fdd,stroke:#a00
    style I3 fill:#fdd,stroke:#a00
```

Read it as: any component present on one side and absent on the other is a
machine-raised question. Your job is to answer those questions before a
component becomes load-bearing evidence — before an assessor's finding binds to
an asset that no longer exists, or misses one that was never adopted.

## Determinism and the JSON form

Exactly like every verb, `components` is deterministic and pipe-friendly:

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json --format json
```

```json
{
  "stale": ["core-banking-db", "fraud-models", "retired-iam"],
  "unmapped": ["core-banking-db-v2", "new-risk-engine"],
  "changed": []
}
```

That JSON is what a CI gate or a dashboard consumes. Because it is a pure
function of the two inputs, running it in a nightly job yields a deterministic
answer you can diff over time — and a change in that output is itself a signal
worth triaging.

**Takeaway:** `components` gives you the same "is reality in step with the
record" check you apply to your code, applied to the compliance register. It
never adopts a resource on its own; it surfaces the drift and leaves the
governance decision to you. Chapter 8 runs it end to end.