# OSCAL-cli: one catalogue for the whole security programme

**Meridian Mutual — from four drifting registers to one assessed spine**

A slide deck companion to [TALK.md](TALK.md) and the
[walkthrough](README.md). Present it as the visual half of the talk: [TALK.md]
is the script, this is the screen.

**How to run it here:** each slide is one markdown section, split by `---`.
The markdown renders as a deck (e.g. in a presenter tool or a Github-style
slideshare renderer); `tools/` in this repo can render it to PDF if needed.

**Two tracks.** The deck is built in the same two lengths as the talk:

- **Specialist track — 12–14 slides.** For a technical room that already
  knows OSCAL or IRAP. More of the verb surface, the fail-closed guard as a
  deliberate beat, determinism as the closing argument.
- **General track — 8 slides.** For a security or conference room that
  mostly does not know OSCAL. The authorising officer's decision is the
  frame; one before/after slide carries the argument.

**Honesty labels on every slide.** A small tag on each slide says what its
content is:

- **`[real output]`** — verbatim from the committed demo run. Run `bash
  demo/scripts/run-demo.sh` and you produce exactly this.
- **`[committed fixture]`** — a real committed document under `demo/docs/`
  or `demo/data/`.
- **`[illustration]`** — narrative; it represents a typical situation, it is
  NOT tool output. The toolchain does not fabricate the "before" world, and
  neither does this deck.

There is no fabricated output in this deck. The only non-tool content is the
explicitly-labelled "before" half, which is a description, not a claim.

---

<!-- ===================== OPENING ===================== -->

## Title — Meridian Mutual

**One catalogue for the whole security programme**

Meridian Mutual is a mutual bank holding PROTECTED data. It must answer to
ASD, APRA, SOCI and the PSPF — four regulators, four frameworks, at once.

This deck shows the two ways an organisation like Meridian does that today:
the four-register way, and the one-catalogue way that oscal-cli and
cloud-services OSCAL enable.

`[illustration]` — Meridian and its four frameworks are representative.

---

## Before — four registers, one system

`[illustration — narrative, not tool output]`

Today, Meridian's security obligations live in four places that do not talk
to each other:

- the essential-eight spreadsheet
- the APRA CPS 234 register
- the PSPF self-assessment
- the SOCI map

**The cost is structural, not a people problem.** When a control changes —
say an ISM control is renumbered or an AI control appears — an analyst must
find it in *each* register and update it *four times*. The registers drift.
The AO signs at the end based on four snapshots taken on four different days.

**One hedge before we leave the "before":** this is how an assessment feels
from the inside when the source of truth is spread across registers. We are
describing the shape of the problem, not the output of any OSCAL tool.

---

<!-- ===================== THE PIVOT ===================== -->

## Pivot — the idea the whole toolchain rests on

**One catalogue is the source of truth. Every framework is an overlay on it.**

That single sentence is the architecture. Nothing after this slide is a
tool-you-are-lucky-to-have; it is a requirement of the model.

`[committed fixture — demo/docs/ism.catalog.oscal.json]`

```bash
oscal-cli validate --file demo/docs/ism.catalog.oscal.json
```

```text
ok: demo/docs/ism.catalog.oscal.json is a conformant catalog document
```

`[real output]`

---

## After — the one-catalogue spine

`[real output]` — `demo/data/meridian-controls.json` + `demo/data/au_mapping.rego`

One Rego policy maps every Meridian obligation onto the ISM controls. A single
control carries several frameworks:

```bash
oscal-cli map --controls demo/data/meridian-controls.json \
  --policy demo/data/au_mapping.rego --format text
```

```text
| Control | Title | ... | Regulators | Mapped frameworks |
| ism-0009 | Supplementary security controls are identified for each system | PROTECTED | asd, apra | apra-cps234, essential-eight, pspf, soci-cirmp |
| ism-0043 | Systems have a cyber security incident response plan | PROTECTED | asd, apra | apra-cps234, pspf, soci-cirmp |
| ism-0141 | Service providers report cyber security incidents to a designated point of contact | PROTECTED | apra | apra-cps234, pspf, soci-cirmp |
```

**Before:** one change, four edits, four drift points.
**After:** one change in the catalogue, the overlay recomputes.

---

<!-- ===================== SPECIALIST TRACK ===================== -->

## Specialist track

From here to the end is the 12–14 slide specialist arc. General-track
presenters skip to the **General track** section.

---

## S1 · The baseline is a verb, not a spreadsheet

`[real output]` — `apply` against the committed catalogue

```bash
oscal-cli apply --catalog demo/docs/ism.catalog.oscal.json \
  --classification PROTECTED --essential-eight ML2 --format text
```

```text
ism-1634  Security controls are selected and tailored for each system
ism-0009  Supplementary security controls are identified for each system
ism-1405  A centralised event logging facility is implemented
ism-1984  Event logs are encrypted in transit using ASD-approved cryptography
ism-1507  Requests for privileged access are validated when first requested
ism-1508  Privileged access is limited to only what is required for duties
```

Six of thirteen controls in the catalogue apply at PROTECTED / ML2. That
number is computed, not copied from a register.

---

## S2 · A baseline is not static — the delta

`[real output]` — two committed catalogue snapshots, `diff`

```bash
oscal-cli diff --old demo/docs/ism.catalog-old.oscal.json \
  --new demo/docs/ism.catalog.oscal.json --format text
```

```text
added: 1, removed: 0, changed: 1
  + ism-2091
  ~ ism-0043
```

An AI control appeared (`ism-2091`); the wording of `ism-0043` moved. The
catalogue carries the change in the rules. It still says nothing about
Meridian's estate — that is the next act.

---

## S3 · The boundary, described — and the instance, assessed

`[real output]` `[committed fixture]`

```bash
oscal-cli ssp --controls demo/data/meridian-controls.json --system meridian \
  --title "Meridian Mutual System Security Plan" --version 1 \
  --profile "./demo/docs/ism.catalog.oscal.json" --format json \
  > demo/output/meridian.ssp.oscal.json
```

Then the estate's hardening baseline, harvested into an assessor scaffold:

```bash
oscal-cli assess --component-def demo/docs/kubernetes-hardening.component-definition.json \
  --format text
```

```text
[Admission Controller] cis-1.2.10 (1.2.10) — Ensure that the --enable-admission-plugins parameter is set to a value that does not include AlwaysAdmit
[Secrets] cis-5.4.1 (5.4.1) — Prefer using Secrets as files over Secrets as environment variables
```

The component-definition says what a Kubernetes security domain *can support*.
The assessor fills the judgement against the live system.

---

## S4 · The estate drifts — and the tool says so

`[real output]` — governed register vs IaC snapshot

```bash
oscal-cli components --register demo/data/meridian-components.json \
  --state demo/data/meridian-iac-state.json --format text
```

```text
stale: 3, unmapped: 2, changed: 0
  - core-banking-db     (in register, absent from IaC)
  - fraud-models        (in register, absent from IaC)
  - retired-iam         (in register, absent from IaC)
  + core-banking-db-v2  (in IaC, not in register)
  + new-risk-engine     (in IaC, not in register)
```

A change signal, not a verdict. Before re-assessing, re-scope against what
actually exists.

---

## S5 · The honest-failure beat

`[real output]` **— this one is SUPPOSED to fail; say so before you run it**

Point `findings` at a catalogue that does not own the control IDs in the
workbook. A lazier tool would carry the row through silently.

```bash
oscal-cli findings --catalog testdata/ism-catalog.json \
  --system meridian --input demo/data/meridian-irap-filled.xlsx --format json
```

```text
error: ar: finding references unknown control "ism-0009"
```

**That message is the product.** The tool fails closed on a control ID it
cannot back with a catalogue. If the fixture cannot vouch for a finding, the
finding does not get made.

---

## S6 · Assessment-results travel with the assessed project

`[real output]` — owning catalogue

```bash
oscal-cli findings --catalog demo/docs/ism.catalog.oscal.json \
  --system meridian --input demo/data/meridian-irap-filled.xlsx \
  --format json > demo/output/meridian.assessment-results.oscal.json
```

The document records the assessor's statuses. And it carries a note that
travels *inside* the document, so it can never be separated from it:

```text
"Records the assessor's recorded view of each control; it does not assert
implementation or certification."
```

**That note is the boundary, on purpose.** The AR describes what the assessor
recorded; it does not certify the live system. Wherever the AR lands — beside
the assessed project, in a compliance report — the note goes with it.

---

## S7 · The determinism close

`[real output]`

Run the demo twice. The committed samples reproduce byte-for-byte:

```text
meridian.ssp.oscal.json                 reproduce->commit: OK
meridian.assessment-results.oscal.json  reproduce->commit: OK
2/2 committed sample documents verified byte-identical.
```

Determinism is the reason assessment-results are safe to commit beside the
project and diff against next quarter's re-run. Same inputs, same bytes.

**The whole specialist argument, in one line:** one catalogue; every framework
an overlay; a tool that fails loudly before it writes a finding it cannot back;
and results that diff cleanly against the assessed project.

---

<!-- ===================== GENERAL TRACK ===================== -->

## General track

The 8-slide arc for a room that does not know OSCAL. It reuses the real slides
above; this section is the narrative frame around them.

---

## G1 · The authorising officer's question

`[illustration — frame, not output]`

A mutual bank holds PROTECTED data. It answers to four regulators. An
authorising officer has to sign a document that says the controls on that data
are in place.

The question in the room is not *can the toolchain run*. It is: **can we
trust what it writes?**

This deck is a case for that trust.

---

## G2 · The way it works today

`[illustration — narrative, not tool output]`

Four registers. One change, four edits, four snapshots taken on four
different days, one signature on top of four drifting spreadsheets.

The AO signs knowing the "before" is not really auditable.

---

## G3 · One catalogue instead

`[real output]` — the `map` slide from the pivot, abbreviated

One catalogue. Every framework is an overlay computed by a policy, not a
second register.

---

## G4 · The tool turns it into something an assessor fills

`[real output]` `[committed fixture]`

```bash
oscal-cli assess --component-def demo/docs/kubernetes-hardening.component-definition.json \
  --format text
```

Locked facts, blank judgement, a human in the loop. The component-definition
offers; the assessor decides.

---

## G5 · The tool is honest by construction

`[real output]` — the fail-closed beat, one slide

Point at a catalogue that does not own the control IDs. The tool refuses:

```text
error: ar: finding references unknown control "ism-0009"
```

That is not a bug. That is the product: no finding is written that the
fixture cannot back.

---

## G6 · What you get to sign

`[real output]` `[committed fixture]`

```text
"Records the assessor's recorded view of each control; it does not assert
implementation or certification."
```

The AO gets an assessment-results document that records the assessor's view,
travels beside the project, and — because the whole run is deterministic —
can be diffed against next quarter's. What it does not pretend to be:
a certification.

**The one-line answer to the AO's question:** the fixtures describe what a
component can support; the assessor decides what is satisfied; the tool keeps
those two honest.

---

## G7 · Try it yourself

Everything in this deck runs offline from the repo, against committed
fixtures, and reproduces byte-for-byte:

```bash
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
bash demo/scripts/run-demo.sh
```

There is no network, no hand-pasted output, and no way for the demo to drift
from its documentation.

---

<!-- ===================== CLOSE ===================== -->

## Close — the one rule this deck keeps

**The fixtures support; the human judges.**

Every screen here is either real tool output, a committed fixture, or an
explicitly-labelled illustration of the world before OSCAL. Nothing claims a
live system is certified. The tool describes what a component can support;
the assessor — not a renderer — decides what is satisfied.

That is the honest line, and the deck ends on it.