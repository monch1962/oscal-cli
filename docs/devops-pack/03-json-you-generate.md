# Ch. 3 — The JSON you generate

**Hat: White (facts).**

Chapter 1 named the models; this chapter shows you the actual JSON shapes your
toolchain emits, captured from the real tool against the committed fixtures. If
it appears below, it is what the real binary printed — not a hand-composed
sample.

## The system security plan

`oscal-cli ssp` turns a control inventory into a conformant
`system-security-plan`. Run it with a named boundary and two components that
carry a Terraform address:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" \
  --profile "#ISM_PROTECTED" \
  --components "core-banking-app=00000000-0000-4000-8000-000000000001@terraform-address:aws:ecs:service/core-banking-app,core-banking-db=00000000-0000-4000-8000-000000000002@terraform-address:aws:rds:db/core-banking-db-v2" \
  --format json
```

The emitted document (keyed on `uuid` `60c09bbd…`, `system-implementation`
`15abfc8d…`). The `last-modified` shown is the deterministic placeholder the tool
uses when no date is supplied; `--last-modified` or `SOURCE_DATE_EPOCH` puts a
real one there (see the README's metadata note):

```json
{
  "system-security-plan": {
    "uuid": "60c09bbd-d29d-4fd6-afd7-cb3b8a11a9ca",
    "metadata": {
      "title": "Meridian Core Banking",
      "last-modified": "1970-01-01T00:00:00Z",
      "version": "1.0",
      "oscal-version": "1.2.3"
    },
    "import-profile": {
      "href": "#ISM_PROTECTED"
    },
    "system-implementation": {
      "remarks": "System security plan for meridian-core.",
      "components": [
        {
          "uuid": "00000000-0000-4000-8000-000000000001",
          "type": "service",
          "title": "core-banking-app",
          "description": "core-banking-app component.",
          "status": { "state": "under-development" },
          "props": [ { "name": "terraform-address", "value": "aws:ecs:service/core-banking-app" } ]
        },
        {
          "uuid": "00000000-0000-4000-8000-000000000002",
          "type": "service",
          "title": "core-banking-db",
          "description": "core-banking-db component.",
          "status": { "state": "under-development" },
          "props": [ { "name": "terraform-address", "value": "aws:rds:db/core-banking-db-v2" } ]
        }
      ]
    },
    "control-implementations": [ ]
  }
}
```

Three things to read off this:

- **The stable uuids.** The plan uuid and the component uuids never change for
  identical inputs. That is what makes the file diffable across revisions — you
  can `cmp` two generated plans and get a clean answer.
- **The `props`.** Because you supplied `@terraform-address:value`, each
  component carries a provenance prop (the OSCAL-sanctioned extension surface
  for "additional data not formally supported"). A component without a prop
  omits the key entirely, so old behaviour is byte-identical.
- **The boundary.** The components array *is* the boundary. When an assessor
  binds a finding, it binds to one of these named, stable assets — not "the
  system."

The text form is the human summary:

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
| ism-0718 | The CISO regularly reports directly to the board on cyber security matters |
| ism-1405 | A centralised event logging facility is implemented |
...
```

## The controls inventory

The inventories the CLI reads are plain JSON arrays of controls carrying the AU
properties the baselines use. One accepted row from a migration (chapter 5) has
this shape:

```json
{
  "id": "ism-1405",
  "title": "Control: ism-1405",
  "props": [
    { "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" }
  ],
  "parts": null
}
```

This is deliberate: the toolchain works on the flat, adapted inventory that the
resolved baseline already implies, so a scaffold, a matrix, and a plan all read
the *same* file.

## Determinism, proved

The property that makes your output long-term evidence is byte-identity on
identical input. Run `ssp` twice and compare:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" --profile "#ISM_PROTECTED" --format json > /tmp/p1.json
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" --profile "#ISM_PROTECTED" --format json > /tmp/p2.json
cmp /tmp/p1.json /tmp/p2.json && echo "IDENTICAL: plan output is deterministic"
```

```text
IDENTICAL: plan output is deterministic
```

Every verb built on this toolchain shares the property. It is not a nicety; it
is what allows the "diff a plan/register/results across quarters" story to work
at all. If the bytes do not change, a change set is meaningful; if they drifted
for no reason, no diff would ever be trustworthy.

**Takeaway:** the plan your team emits is a deterministic, diffable document
that names a boundary and its components with stable identifiers, and carries
provenance as OSCAL props. That file is the thing an assessor reads and the
thing you version.

<!-- pack-nav -->
---
**Previous:** [← Ch. 2 — The toolchain map: verbs to jobs](02-toolchain-map.md) · **Next:** [Ch. 4 — The component register and your infrastructure →](04-components-and-iac.md)
<!-- /pack-nav -->
