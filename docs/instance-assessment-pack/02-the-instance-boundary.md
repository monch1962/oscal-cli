# Ch. 2 — The instance vs the catalogue

**Hat: White (facts).**

This chapter pins down the one distinction the whole workflow stands on. It is
the easiest thing to blur and the most expensive to blur wrongly.

## The catalogue is a map, not the territory

`cloud-services-OSCAL` catalogues what a *component* can support. The
Kubernetes component-definition says *"the Admission Controller domain supports
cis-1.2.10 (disallow AlwaysAdmit)."* That statement is true in the catalogue the
moment the catalogue is committed. **It tells you nothing about your cluster.**

The gap between the two is the entire reason an instance assessment is a job at
all:

- The catalogue lists a control as in scope. ✅ fact about the catalogue.
- The control is **satisfied by the running system**. ❌ nothing in either
  repository can tell you this.

A running cluster might:
- run an API server with `--enable-admission-plugins` set to a value that
  includes `AlwaysAdmit` — the exact behaviour `cis-1.2.10` exists to prevent;
- have a different runtime entirely from what the catalogue's provenance text
  describes;
- be healthy today and misconfigured after the next deploy.

None of those are facts about the catalogue. They are facts about the instance,
and only a person testing the instance can establish them.

```mermaid
flowchart LR
    subgraph C["The catalogue<br/>pipeline"]
        CD["component-<br/>definition"]
        SUP["supports<br/>control"]
    end
    subgraph I["Your instance<br/>pipeline"]
        LIVE["the running<br/>system"]
        T["you test<br/>the live<br/>system"]
        SAT["satisfies<br/>control"]
    end
    CD --> SUP
    LIVE --> T
    T --> SAT
    SUP -. "in scope,<br/>not proven" .-> SAT
    style T fill:#ffd,stroke:#aa0
    style SUP fill:#afc,stroke:#0a0
    style SAT fill:#afc,stroke:#0a0
```

The catalogue track (left) ends at *supports*: the control is known to be
achievable by that component. The instance track (right) ends at *satisfies*:
a person tested the running system. The dotted line between them is where they
are *allowed* to disagree — in scope, not yet proven — and nothing on the
catalogue track can cross it to a green stamp.

## The three things that stay separate

| Thing | What it is | Who produces it |
|---|---|---|
| **Baseline** | The in-scope controls and their provenance | The catalogue author (upstream, regenerated) |
| **Evidence + judgement** | What the running system actually does, tested | **You, the assessor** |
| **Record** | The findings, as data | You, via the toolchain (`assess`, `findings`) |

The toolchain can produce the **first** and the **third** automatically. It
cannot and does not produce the **second**. "The assessor is the judge" is not
a slogan; it is the only way the second column gets filled.

## How this shows up as output

Run `assess` on the fixture and every row's factual columns come straight from
the catalogue — but the judgement columns are blank:

```bash
oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json \
  --format text
```

```text
[Admission Controller] cis-1.2.10 (1.2.10) — Ensure that the --enable-admission-plugins parameter is set to a value that does not include AlwaysAdmit
[Admission Controller] cis-1.2.18 (1.2.18) — Ensure that the --insecure-port parameter is not set
[Admission Controller] sh-admission-001 (sh-admission-001) — Lightweight directory access protocol for admission rule review
[Secrets] cis-5.4.1 (5.4.1) — Prefer using Secrets as files over Secrets as environment variables
```

Every line is a *baseline* statement. None is a *satisfaction* statement. The
scaffold's locked/editable split is the same idea in worksheet form: the
domain, control-id, source-id, source and description columns are locked because
they are catalogue facts; `implementation`, `evidence`, `assessor_finding` and
`auditor_notes` are editable because they are **yours** to fill after you test
the live system.

## A worked instance gap

Suppose `cis-1.2.10` is in scope and you inspect the live cluster's API server
arguments. You find `--enable-admission-plugins=AlwaysAdmit`. That is a
defensible finding: *in scope, tested, not satisfied, evidence recorded*. The
catalogue did not know, could not know, and was not wrong. The gap between the
catalogue's "supports" and the instance's "does not" is exactly what a finding
records — and the two can disagree without either being wrong, because they are
statements about different things.

## Keep this line in mind through the rest

- The **baseline** (ch. 3) is the catalogue rendered as a scaffold.
- Your **judgement** (ch. 4) is what you fill in.
- The **record** (ch. 4) is what survives, can be committed, and can be diffed
  against next quarter.

Next: turning the catalogue's baseline into the scaffold you work from.

<!-- pack-nav -->
---
**Previous:** [← Ch. 1 — The OSCAL documents you will meet](01-oscal-documents.md) · **Next:** [Ch. 3 — The baseline and the scaffold →](03-baseline-and-scaffold.md)
<!-- /pack-nav -->
