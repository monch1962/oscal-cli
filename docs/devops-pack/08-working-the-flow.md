# Ch. 8 — Working it: the whole flow offline

**Hat: Green (paths).**

This is your run sheet. Everything below runs **offline, against the committed
Meridian fixtures**, and every output block is the real output of the command
above it. Build the tool once (see the README), run the commands from the repo
root, and you will have exercised the four verbs that are yours — `legacy`,
`ssp`, `components`, `validate` — end to end in about ten minutes. It maps
chapter by chapter back to the discussion.

The flow you are about to run:

```mermaid
flowchart TD
    A["1. read the<br/>rules<br/>(baseline)"] --> B["2. migrate the<br/>legacy store<br/>into rows"]
    B --> C["3. build the<br/>system<br/>security plan"]
    C --> D["4. validate the<br/>plan shape"]
    D --> E["5. diff the<br/>register vs<br/>IaC"]
    E --> F["6. prove it is<br/>deterministic"]
    style B fill:#afc,stroke:#0a0
    style E fill:#afc,stroke:#0a0
```

---

## Step 1 — Read the rules

Confirm which controls the PROTECTED baseline selects from the local catalog,
so you know the shape of the record you are building:

```bash
oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED
```

```text
ism-1637	An outsourced cloud service register is developed, implemented and maintained
ism-1570	Outsourced cloud service providers undergo an IRAP assessment at least every 24 months
ism-2112	Disable direct external data access for AI applications handling classified data
```

Parenthetical: the richer Meridian inventory carries the full set you will
build the plan from. This small `apply` example just shows reading a baseline.
The quarterly churn is a `diff`:

```bash
oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json
```

```text
added: 0, removed: 0, changed: 1
  ~ ism-1637
```

One control changed between the two catalog releases — that is the ISM moving,
as data, instead of a PDF diff you eyeball.

## Step 2 — Migrate the legacy store

Hand the adapter rows to `legacy` and let the confidence gate split the honest
from the disputed:

```bash
oscal-cli legacy --input data/work/adapter_rows.json
```

```text
accepted: 3   review queue: 1 (threshold 0.80)

accepted:
  acc  core-banking  ism-1405  Implemented
  acc  core-banking  ism-1507  Implemented
  acc  core-banking  ism-1508  Implemented

review queue (decide before any of these become load-bearing):
core-banking  ism-1405  Pending  conf=0.70 [CONFLICT]
```

`ism-1405` is contested between two sources. The tool did not merge it; it sits
in the queue for a human. That is the migration discipline of chapter 5 in
action.

## Step 3 — Build the system security plan

Feed the accepted rows straight into `ssp`, naming the system and its boundary:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" \
  --profile "#ISM_PROTECTED" \
  --components "core-banking-app=00000000-0000-4000-8000-000000000001@terraform-address:aws:ecs:service/core-banking-app,core-banking-db=00000000-0000-4000-8000-000000000002@terraform-address:aws:rds:db/core-banking-db-v2" \
  --format json > /tmp/meridian-ssp.json
```

This writes the conformant plan (chapter 3) to a file. Read the human summary
too, so you know what the plan claims:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --profile "#ISM_PROTECTED"
```

```text
# System security plan: meridian-core

Version: 1.0
Import profile: #ISM_PROTECTED
System: System security plan for meridian-core.

| Control | Requirement |
|---|---|
| ism-0009 | Supplementary security controls are identified for each system |
| ism-0043 | Systems have a cyber security incident response plan |
| ism-0141 | Service providers report cyber security incidents to a designated point of contact |
...
```

## Step 4 — Validate the plan shape

Structural conformance, not substance (chapter 6):

```bash
oscal-cli validate --file /tmp/meridian-ssp.json
```

```text
ok: /tmp/meridian-ssp.json is a conformant system-security-plan document
```

The plan is a well-formed `system-security-plan`. Note it says nothing about
truth — it says the shape is right.

## Step 5 — Diff the register against IaC

The drift signal that keeps your governed components honest:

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

`new-risk-engine` is an asset your IaC declares that the governed register has
not adopted — the exact thing to raise before it becomes evidence. `core-banking-db`
and `core-banking-db-v2` share no address, so this is stale-and-rename, not a
move. The names and addresses are what your team triages.

## Step 6 — Prove it is deterministic (it will be diffed)

Because every verb is byte-deterministic, run `components` twice and `cmp`:

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json --format json > /tmp/d1.json
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json --format json > /tmp/d2.json
cmp /tmp/d1.json /tmp/d2.json && echo "IDENTICAL: drift output is deterministic"
```

```text
IDENTICAL: drift output is deterministic
```

That is what lets the drift signal live in a nightly CI job: the bytes are a
pure function of the inputs, so a change in output is always meaningful.

---

## The ten-minute rehearsal, at a glance

```bash
# 0. build once
go build -o bin/oscal-cli ./cmd/oscal-cli && export PATH="$PWD/bin:$PATH"

# 1. read the rules + quarterly churn
oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED
oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json

# 2. migrate the legacy store (review the queue!)
oscal-cli legacy --input data/work/adapter_rows.json

# 3-4. build + validate the plan
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --profile "#ISM_PROTECTED" --format json > /tmp/ssp.json
oscal-cli validate --file /tmp/ssp.json

# 5-6. drift signal + its determinism
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json --format json > /tmp/d1.json
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json --format json > /tmp/d2.json
cmp /tmp/d1.json /tmp/d2.json && echo "IDENTICAL: deterministic"
```

Run that once against the fixtures and you have internalised the whole loop:
read the rules, migrate the messy store through its review queue, build the
plan, validate its shape, surface the drift against your IaC, and prove the
output is byte-deterministic so it can live in a pipeline. The migration gate
and the drift signal are the parts that keep the record honest — everything
else is a deterministic shape produced from inputs you already hold.

<!-- pack-nav -->
---
**Previous:** [← Ch. 7 — What this buys you](07-benefits.md) · **Next:** [Glossary →](appendix-glossary.md)
<!-- /pack-nav -->
