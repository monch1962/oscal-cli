# Worked walkthrough: Meridian Mutual's first OSCAL year

This chapter runs the whole toolchain cradle to grave. It follows Meridian
Mutual (the bank from `06-worked-example-meridian-mutual.md`) from its first
legacy-data pull to an IRAP control-matrix scaffold, showing the real command,
the real output, and what each step means for the business.

Everything below runs offline from the fixtures committed to this repo. No
network, no ASD mirror, no `build/` cache required. Build the tool once and
paste the commands.

```bash
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"
```

Run the commands from the repo root. Every reference below is the real tool,
`oscal-cli`, invoked exactly as it is called.

**Boundary, kept throughout:** the tool describes and structures; it never
asserts that Meridian is compliant. The overlay map
(`data/au_mapping.rego`) is illustrative, not regulator-verified. An OSCAL
SSP records the statement Meridian makes about itself; an assessor decides
whether it is true. Every artifact below carries that limit.

---

## The shift: before OSCAL, after OSCAL

The stages below are the tool doing the work. To see why they matter, put
Meridian's position before OSCAL next to its position after. Before, the
same control facts are re-keyed into four separate registers that never talk
to each other, and each ISM release re-opens all of them:

```mermaid
flowchart TD
    subgraph SRC["Where Meridian's evidence lives today"]
        A["CISO spreadsheet"]
        B["Policy Word documents"]
        C["SIEM reports and evidence PDFs"]
        D["System owner notes in Confluence"]
    end
    subgraph REG["Four registers, hand re-keyed"]
        E["ISM register"]
        F["APRA CPS 234 register"]
        G["SOCI / CIRMP register"]
        H["PSPF register"]
    end
    A --> E
    A --> F
    B --> F
    B --> H
    C --> E
    C --> G
    D --> E
    D --> G
    D --> H
    REG -. "quarterly ISM release re-opens all of them" .-> A
```

The pain is structural: the same ISM control appears in four registers, each
typed and checked by hand, each reviewed in a different monthly cycle. One
system change re-opens four reviews. Nothing is diffable, nothing is
machine-checked, and the quarterly ISM release is a manual re-read of the
whole manual.

After OSCAL, one spine replaces the four registers. The ISM catalog is the
source of truth, the AU props and Rego overlay express the other frameworks'
obligations on top of it, and every artifact Meridian produces is derived
from that single spine so they stay consistent by construction:

```mermaid
flowchart TD
    subgraph SPINE["One spine: the ISM in OSCAL"]
        C["ISM catalog (ASD-shipped)"]
        R["Resolved PROTECTED baseline"]
    end
    C --> R
    subgraph MAP["AU props + Rego overlay"]
        O["au:classification, au:essential-eight, regulator and sector props; data/au_mapping.rego"]
    end
    R --> O
    subgraph OUT["Artifacts derived from the same spine"]
        S["SSP — the system boundary"]
        M["Cross-framework traceability matrix"]
        D["Quarterly ISM diff"]
        I["IRAP control-matrix scaffold"]
    end
    O --> S
    O --> M
    R --> D
    R --> I
```

What becomes possible that was hard or impossible before:

- **One fact, verified once.** A control is recorded against the ISM spine
  once; `map` derives whether it satisfies CPS 234, SOCI and PSPF from the
  overlay rather than a second human transcription. Before, four registers
  silently disagreed; after, they cannot.
- **Quarterly ISM releases become a diff, not a re-read.** Before, Meridian
  re-opened every register and re-read the manual. After, `oscal-cli diff`
  names exactly which ISM controls changed and which of Meridian's
  framework obligations are affected — a forced review of only what moved.
- **The assessment boundary is prepared, not re-keyed.** Before, the IRAP
  control-matrix scaffold was typed fresh from the manual each assessment.
  After, `matrix --irap` emits it from the resolved baseline in seconds,
  aligned to the release being assessed, with the implementation and
  evidence cells left open for the assessor.
- **Evidence can be attributed and diffed.** Because the SSP uses
  deterministic UUIDs, Meridian can checksum and version its control
  position across revisions. Before, a Word register had no checksum and no
  change history.

The diagrams compress the walkthrough that follows: each stage below is one
of the arrows in the second diagram drawn as a real command.

---

## Stage 1 — Bring the legacy compliance store into the spine

Meridian has years of evidence locked in spreadsheets, PDFs and Confluence.
A connector has already normalised a first sample into adapter rows (one
Uniform RawRow per claim, with a confidence score). `legacy` splits those
rows into an accepted set and a human-review queue.

```bash
oscal-cli legacy --input data/work/adapter_rows.json
```

```
accepted: 3   review queue: 1 (threshold 0.80)

accepted:
  acc  core-banking  ism-1405  Implemented
  acc  core-banking  ism-1507  Implemented
  acc  core-banking  ism-1508  Implemented

review queue (decide before any of these become load-bearing):
core-banking  ism-1405  Pending  conf=0.70 [CONFLICT]
```

Three rows are accepted because they are unambiguous and high-confidence.
One is parked: the same control came from a second source with lower
confidence and a different status, so `legacy` flags it as a `[CONFLICT]`
for an owner to decide rather than silently merging. This is the migration
staying honest: extraction makes claims machine-readable, the review queue
keeps a disputed claim from becoming a load-bearing fact.

The accepted set is what feeds the next stage.

## Stage 2 — Author the system boundary as an OSCAL SSP

With the in-scope controls identified, Meridian names the system and emits
an OSCAL System Security Plan. `ssp` produces both a human-readable summary
and a machine-readable OSCAL document.

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED"
```

```
# System security plan: Meridian Core Banking

Version: 1.1
Import profile: #ISM_PROTECTED
System: System security plan for meridian-core.

| Control | Requirement |
|---|---|
| ism-0009 | Supplementary security controls are identified for each system |
| ism-0043 | Systems have a cyber security incident response plan |
| ism-0141 | Service providers report cyber security incidents to a designated point of contact |
| ism-0718 | The CISO regularly reports directly to the board on cyber security matters |
| ism-1405 | A centralised event logging facility is implemented |
| ism-1507 | Requests for privileged access are validated when first requested |
| ism-1508 | Privileged access is limited to only what is required for duties |
| ism-1634 | Security controls are selected and tailored for each system |
| ism-1784 | The incident response plan is exercised at least annually |
| ism-1984 | Event logs are encrypted in transit using ASD-approved cryptography |
| ism-2000 | The board seeks regular briefings on the organisation's cyber security posture |
```

The JSON form closes the catalog → profile → SSP spine that the compliance
story depends on:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED" --format json
```

```json
{
  "system-security-plan": {
    "uuid": "8a8c1586-d2e7-4c67-a063-32f315002f5d",
    "metadata": { "title": "Meridian Core Banking", "version": "1.1" },
    "import-profile": { "href": "#ISM_PROTECTED" },
    "system-implementation": {
      "uuid": "15abfc8d-6848-430b-ac14-ba252e56dcf0",
      "description": "System security plan for meridian-core."
    },
    "control-implementation": {
      "description": "Implemented control requirements for meridian-core.",
      "implemented-requirements": [
        { "control-id": "ism-0009", "description": "Supplementary security controls are identified for each system" }
      ]
    }
  }
}
```

The UUIDs are derived deterministically from the inputs, so the same command
always produces the same bytes. Meridian can checksum, diff, and version this
plan across revisions. It contains Meridian's statement about its boundary;
it says nothing about the validity of Meridian's actual certificates or
procedures. That is the assessor's finding, not the tool's output.

## Stage 3 — Prove one control satisfies four frameworks

The point of the spine is that a single ISM control should meet obligations
under several frameworks at once. `map` renders Meridian's inventory through
the Rego overlay and shows, per control, which frameworks it satisfies:

```bash
oscal-cli map --controls data/work/meridian-mutual-controls.json \
  --policy data/au_mapping.rego --format csv
```

```
id,title,classification,essential_eight,sector,regulators,mapped_frameworks
ism-0009,Supplementary security controls are identified for each system,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-0043,Systems have a cyber security incident response plan,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-0141,Service providers report cyber security incidents to a designated point of contact,PROTECTED,,finance,apra,apra-cps234; pspf; soci-cirmp
```

Read the row for `ism-1405` (centralised event logging): the ISM requires it,
APRA CPS 234 requires security event logging for an ADI's information assets,
the Essential Eight ML2 target includes centralised logging as a detection
control, and SOCI's CIRMP and the PSPF both expect monitoring and detection
evidence. One control, four obligations, one implementation, one piece of
evidence. That is the payoff of the spine, made machine-readable.

The mapping is illustrative, not regulator-verified. The rows are tagged by
an analyst using the AU prop namespaces; an APRA or Home Affairs
determination of "satisfaction" is a regulatory judgement, not a Rego rule.

## Stage 4 — Absorb the quarterly ISM release without re-keying

Three months pass. ASD ships a new ISM release. Meridian's compliance effort
should only need to re-review what actually changed, not re-read the whole
manual. `diff` compares two catalogues:

```bash
oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json
```

```
added: 0, removed: 0, changed: 1
  ~ ism-1637
```

Machine-readable form, so a cron or CI check can consume it:

```bash
oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json --format json
```

```json
{
  "added": null,
  "removed": null,
  "changed": ["ism-1637"],
  "added_count": 0,
  "removed_count": 0,
  "changed_count": 1,
  "total": 1
}
```

The same answer Meridian's compliance team used to get by re-keying PDFs.
Where the live release is used (see the README's `fetch --version` example),
the JSON form feeds a "which of our controls' evidence changed" check that
names the framework controls affected — the diff becomes a forced review
round, not a silent note.

## Stage 5 — Prepare the assessor scaffold

When an IRAP assessment approaches, Meridian hands its assessor a control-matrix
scaffold. `matrix --irap` emits it from the controls in scope, with the factual
columns filled and the implementation / evidence columns left open.

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json
```

```
| Control | Label | Statement | Implementation | Evidence |
|---|---|---|---|---|
| ism-0009 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0043 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0141 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0718 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1405 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1507 | — | — | _(to complete)_ | _(to complete)_ |
```

Note the honest boundary: because Meridian's adapted inventory
(`--controls`) does not carry the ISM's `parts.statement` prose, the
Statement column is blank here. When you point `--catalog` at the raw
resolved baseline, the scaffold fills the real statement text ASD publishes
(the flat inventory shape and the raw catalog shape are both accepted; the
source determines how much prose is available):

```bash
oscal-cli matrix --irap --catalog testdata/ism-catalog-irap.json
```

```
| Control | Label | Statement | Implementation | Evidence |
|---|---|---|---|---|
| ism-0009 | — | System owners, in consultation with each system's authorising officer, identify any… | _(to complete)_ | _(to complete)_ |
```

Note the `…`: the text table ellipsises the statement at a word boundary so
the row stays readable; the JSON and CSV forms carry the full prose verbatim.
The scaffold describes the controls in scope; it never asserts they are
implemented. The `_(to complete)_` cells are for Meridian's system owners and
the IRAP assessor. This is the artifact the assessor expects, produced from
the same one command on every ISM release, so the scaffold Meridian hands over
stays aligned with the baseline being assessed.

## Stage 6 — Conformance check before anything ships

Before Meridian treats an artifact as authoritative, `validate` checks its
structure. It accepts both catalog shapes (flat `controls` and the real ISM's
nested `groups`) and exits non-zero on any problem, so it can gate CI:

```bash
oscal-cli validate --file testdata/ism-catalog.json
```

```
ok: testdata/ism-catalog.json is a conformant catalog document
```

`validate` verifies structural conformance — required elements present and
non-empty, control IDs unique. It is not the full NIST OSCAL JSON Schema, and
it says nothing about whether Meridian's controls are actually effective.
It is the lowest bar the tool enforces before any artifact is shared.

## The whole thing, piped

Because every document-taking verb accepts `-` for stdin, Meridian can close
the migration as a single pipe — legacy extraction straight into an SSP:

```bash
oscal-cli legacy --input data/work/adapter_rows.json --format controls \
  | oscal-cli ssp --controls - --system core-banking --profile "#ISM_PROTECTED" --format json
```

```json
{
  "system-security-plan": {
    "uuid": "43186bbf-5126-4e5e-808e-0b49776e2cd6",
    ...
```

That is the arc of a working year: legacy store → review queue → accepted
rows → SSP → cross-framework map → quarterly diff → assessor scaffold.
Each stage is individually useful; together they are a way of working that
goes from "evidence locked in spreadsheets" to "a versioned, diffable,
assessor-ready control position" — without once asserting that any of it is
true. Assessment decides that. The tool makes the discipline possible.