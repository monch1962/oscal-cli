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

## Authoring the component definition

The companion authoring step is `component-def`: instead of *detecting* drift,
it produces the governed catalogue you diff against. It takes a directory tree
of one small JSON per service, grouped by provider, and emits an OSCAL
`component-definition` document per provider:

```text
data/services/
  aws/aws-kms.json
  aws/aws-s3.json
  gcp/gcs.json
```

Each per-service file states the controls that service *supports*, the URI of
the source those controls come from, and an optional capability group that
combines components to satisfy a set of controls:

```json
{ "name": "aws-kms", "type": "service",
  "capability": "key-management", "controls": ["ism-1405", "ism-1634"],
  "source": "#ISM_PROTECTED" }
```

`source` is the control source OSCAL requires on every `control-implementation`.
A service that lists controls without one is an error rather than a document with
an empty href; `--source` supplies it once for a whole tree whose files omit it.

The verb either emits the full provider document, or — run without `--provider`
— one record per provider in a single JSON array (`--format jsonl` for a record
per line):

```bash
oscal-cli component-def --dir data/services --provider aws --format json
oscal-cli component-def --dir data/services --source "#ISM_PROTECTED" --format json
oscal-cli component-def --dir data/services --source "#ISM_PROTECTED" --format jsonl
```

And because the tree is the source of truth (everything is regenerated, never
hand-edited), it is deterministic: the same tree always yields the same bytes,
so the catalogue is diffable across revisions the way your code is. `--manifest
FILE` is the flat-array compatibility fallback.

The honest boundary carries over exactly: each control becomes an OSCAL
`implemented-requirement`, and its `control-id` is a statement that the
component can *help* satisfy it — nothing asserts the assembled solution
satisfies or is certified for it.

```mermaid
flowchart TD
    subgraph S["Services"]
        K["kms<br/>1405"]
        S3["s3<br/>1984"]
    end
    CD["component"]
    DEF["cdef"]
    SSP["ssp --cd"]
    PLAN["system-<br/>comps"]
    K --> CD
    S3 --> CD
    CD --> DEF
    DEF --> SSP
    SSP --> PLAN
```

## Giving an assessor the controls to record against

The same definition is also an *assessor's* artefact: `assess` harvests every
`implemented-requirements` entry the catalogue records (the control-id, its
source provenance, and the description) into the same protected, editable
scaffold-worksheet style the IRAP matrix uses, so an assessor can record
implementation, evidence, and a finding against each security-domain control
without being able to corrupt the factual columns:

```bash
oscal-cli assess --component-def kubernetes/kubernetes.component-definition.oscal.json \
  --format xlsx --out /tmp/assess.xlsx
```

The locked columns (`domain`, `control_id`, `source_id`, `source`,
`control_description`) come straight from the definition; the editable
judgement columns (`implementation`, `evidence`, `assessor_finding`,
`auditor_notes`) start blank and `assessor_finding` is constrained to the same
status drop-down as the IRAP scaffold. It records what the catalogue says each
domain *supports* and the assessor's view; nothing asserts implementation or
certification.

## Composing the plan from a definition

The authoring side closes the loop with the plan: `ssp --component-def` seeds a
system-security plan's `system-components` straight from an authored
definition, so the catalogue you maintain is the same content that appears in
the plan's boundary:

```bash
oscal-cli component-def --dir data/services --provider aws --format json | \
  oscal-cli validate --file -        # the authored file is conformant
oscal-cli component-def --dir data/services --provider aws --format json \
  > aws.component-definition.json && \
oscal-cli validate --file aws.component-definition.json
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --profile "#ISM_PROTECTED" \
  --component-def aws.component-definition.json --format json
```

`--capability NAME` filters that to one capability's members; `--components`
and `--component-def` are mutually exclusive. Each plan component carries a
`capability` prop so the grouping's provenance stays visible.

**Takeaway:** `component-def` + `ssp --component-def` make the service catalogue
a *generated, verified, composable* asset rather than a hand-kept list. Chapter
8 runs it end to end.

<!-- pack-nav -->
---
**Previous:** [← Ch. 3 — The JSON you generate](03-json-you-generate.md) · **Next:** [Ch. 5 — The migration path →](05-migration-path.md)
<!-- /pack-nav -->
