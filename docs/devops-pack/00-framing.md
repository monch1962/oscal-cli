# Ch. 0 — What OSCAL is for a platform engineer

**Hat: Blue (framing).**

You already run infrastructure-as-code. Your Terraform, BICEP, and
CloudFormation files already describe reality — the resources that exist, the
gates that must be true, the risk every change carries. OSCAL does not ask you
to give any of that up. It asks you to treat the organisation's *security
control record* the same way you already treat infrastructure: as data, not
documents.

That is the whole mental shift, and it is worth being precise about.

## What OSCAL is

OSCAL (the Open Security Controls Assessment Language) is a set of JSON and XML
schemas published by NIST for representing the documents of a security
programme as structured data. It is not an assessment tool. It is not a GRC
product. It is a **file format** — a family of linked JSON documents that
reference each other by identifier, exactly the way infrastructure references
its resources.

The Australian connection makes this concrete for you: the ISM (Information
Security Manual) is published by the Australian Cyber Security Centre as an
OSCAL catalog, with a *resolved profile* per classification and per Essential
Eight level. So "reading what the rules are" for a PROTECTED system is, in
machine form, loading an OSCAL catalog and asking which controls a baseline
selects.

## What OSCAL is NOT

- **It is not an automated assessor.** Nothing in OSCAL decides whether a
  control is satisfied. It records and relates; the assessor judges.
- **It is not a GRC product.** It is a file format. GRC tools can consume it,
  but it does not need one. This matters to you because it means the toolchain
  is something you can run in a pipeline, not a vendor portal you hand data to.
- **It is not one perfect document.** It is a *family* of documents produced by
  different teams: the regulator ships a catalog, the architect resolves a
  baseline, you (or a system owner) emit the plan, the assessor records
  findings.

## Where you sit in the picture

The toolchain in this repo is built around one spine: a single control catalog
(the ISM) that every other framework overlays onto. Your job lives in the parts
that make that spine physical — migrating reality into it, and keeping it in
step with your infrastructure.

```mermaid
flowchart LR
    subgraph IN["What you<br/>bring in"]
        A["Legacy store:<br/>spreadsheets,<br/>PDFs, notes"]
        B["IaC state:<br/>Terraform /<br/>BICEP /<br/>CloudFormation"]
    end
    subgraph YOU["Your<br/>toolchain"]
        C["legacy verb:<br/>normalise to<br/>accepted +<br/>review queue"]
        D["ssp verb:<br/>controls to<br/>system<br/>security plan"]
        E["components<br/>verb: diff<br/>register vs<br/>IaC"]
    end
    subgraph OUT["The spine you<br/>feed"]
        F["Catalog +<br/>resolved<br/>baseline<br/>(rules)"]
        G["System<br/>security plan<br/>(boundary +<br/>components)"]
        H["Component<br/>register<br/>+ provenance"]
    end
    A --> C
    B --> E
    C --> D
    D --> G
    E --> H
    C --> F
    style C fill:#afc,stroke:#0a0
    style E fill:#afc,stroke:#0a0
```

The green nodes are the two pieces of tooling that are *yours*: the migration
path (`legacy`) and the drift signal (`components`). The `ssp` verb is shared —
it produces the plan the whole programme references — but you are often the one
who runs it, because you hold the component inventory that names the boundary.

The key idea to carry through the whole pack: **OSCAL gives your compliance
record an address.** Just as a resource has a Terraform address, a control, a
component, and a finding get identifiers a tool can point at. Once that is true,
the things you already do — diff, version, deploy, remediate — become things you
can do to the security record.

## How to read this pack

The next five chapters are "what is true." Chapter 1 names the four document
types you will meet, chosen for an implementer. Chapter 2 maps the CLI verbs to
the jobs you actually do. Chapter 3 shows you the JSON you will generate.
Chapter 4 is the drift signal against your infrastructure — the heart for you.
Chapter 5 walks the migration path from a messy legacy store into the spine.

Then two chapters tell you what to *feel* and be *careful* about: chapter 6
names the honest limits, chapter 7 the benefits. Chapter 8 is the one to keep
open while you work: a paste-and-run walkthrough of the whole flow offline.

One rule governs every command in this pack: **it is shown running against a
real committed fixture, and its output is the real output** — never a
hand-composed expectation. If a command would not run offline from this repo as
written, it is not in the pack.

## The boundary, restated for you

Your toolchain describes reality and flags drift. It does not certify anything.
When a command prints a status, it is echoing a value a person recorded. The
one thing your tooling *can* claim for you is honest provenance: where a value
came from, and whether the thing you govern still exists in your
infrastructure. That is enough — and it is more than the spreadsheets ever
gave you.

<!-- pack-nav -->
---
**Next:** [Ch. 1 — The OSCAL documents you will meet →](01-oscal-documents.md)
<!-- /pack-nav -->
