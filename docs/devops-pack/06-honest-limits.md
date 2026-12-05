# Ch. 6 — What feels wrong, and the honest limits

**Hats: Red (feelings) then Black (limits).**

This chapter separates the real limits from the discomfort of a new format.
First the gut reactions an implementer honestly has on first contact, then the
limits that are actually true — and the ones that are not.

## Red — what it feels like

The first time you see `oscal-cli ssp` produce a plan, or `legacy` route a row
into a review queue, something in you recoils. The reactions are real and worth
naming before they steer you:

- **"This is more abstraction for the same facts."** You already carry a
  component inventory and IaC. Why a third representation?
- **"A plan that nobody asked to be generated sounds like busywork."** JSON to
  make a spreadsheet go away, replaced by JSON.
- **"My Terraform already proves what exists. This register is redundant and
  will drift."**
- **"If a tool records a status, someone will mistake it for a verdict."**

None of those is silly. Each one is the correct instinct behind a real worry —
and each has a specific answer in the next section.

## Black — the limits that are true

- **The toolchain never asserts implementation, and it never certifies.**
  `ssp` *describes* a boundary and its components; `findings` *records* what an
  assessor chose. A status string is echoed data, not a verified conclusion.
  If you wire a verb output into a dashboard and a non-engineer reads "ISM
  control ism-0009: Satisfied" as a fact, you have misled them. The honesty note
  (`does not assert implementation or certification`) is carried into the
  assessment-results document deliberately. Your renewal output is not an audit.
- **The drift signal is only as good as your inputs.** `components` diffs a
  register against an IaC *snapshot*. If that snapshot is stale (a pre-`refresh`
  state file), the signal is stale. Flatten a fresh plan/state, or the `-` and
  `+` rows mislead you.
- **Registration is staffed, not automatic.** A discovered resource is flagged,
  not adopted. The register only stays in step if a human actually triages the
  unmapped/stale rows. The tool faithfully raises the flag; it cannot raise the
  owner.
- **Connectors are structure-coupled.** `legacy --connector xlsx|pdf` parses the
  layout of its sample file. A client's differently-laid-out file needs the
  connector's parsing adjusted first. There is no universal parser here.
- **Exact-name matching.** The drift signal keys on `name` match. A rename
  shows as stale + unmapped (two rows) rather than a "move" — with the address
  column there to help you join them, but the machine does not join them for
  you.
- **`validate` is structural, not semantic.** A conformant catalog or plan can
  still describe nonsense. A document that "is a valid catalog" is not a
  document that says true things.

## What is NOT a real cost (the refutations)

- **"The register will drift" — yes, and that is the feature.** The alternative
  to a register that drifts visibly is a register that drifts silently. The
  tool does not prevent drift; it makes drift *loud*, which is what lets you act
  on it before it becomes evidence.
- **"IaC already proves what exists" — it proves what infra declares, not what
  the record governs.** The point of the component register is governance
  adoption (which asset may a finding bind to), which IaC does not carry. `name`
  + `type` from IaC is the input; the governed register is the decision surface.
- **"A generated plan is busywork" — the plan is the thing other people
  depend on.** An assessor reads it to know the boundary; a finding binds to its
  components; the next quarter's diff compares against it. It is infrastructure
  for the security record, even if nobody "reads" it prose-first.
- **"More abstraction" — OSCAL is one schema family, not a new system.** You
  are not learning a platform or a product; you are learning a deterministic
  JSON shape the CLI produces from flat inputs you already hold. The abstraction
  buys one thing the spreadsheets could not: diffability by byte, and honest
  provenance on every value.

## The implementer's own boundary

There is one limit that is *yours* specifically, and it deserves its own label:

> **A discovered resource is never automatically adopted.**

When IaC reports an asset your register has not taken on, the tool flags it and
you decide. If you ever find a step that "auto-adopts" everything the IaC finds
— a script that round-trips every resource into the register — the drift signal
has become decoration, and the register has stopped describing governance. Keep
the adoption human; keep the flag machine.

**Takeaway:** the real limits are: no assertion of implementation, no adoption
without a human, inputs must be fresh, connectors are per-layout, matching is
by exact name, and `validate` checks shape not truth. Every gut reaction on the
Red list is either that, or a genuine benefit wearing a sceptic's face. Chapter
7 names the benefits — mostly the ones on the "refutations" list, tied to the
mechanism that actually delivers them.

## The report path's dependencies

`report` renders documents through tools it does not ship:

| Need | What is required | Without it |
|---|---|---|
| DOCX, HTML, Markdown | `pandoc` | `--format json` and `text` still work; the rest say "pandoc" by name |
| PDF, exact fidelity | LibreOffice (`soffice`) | falls back to the browser path |
| PDF, fallback | a Chromium-family browser | `--pdf-engine none` refuses, and `report --doctor` says so |
| Confluence | a Cloud site, space, account email and API token | `publish --dry-run` still plans the publish |

None of these is vendored, and none is called by the OSCAL document verbs. The
honest limit is that a report is only as branded as the reference `.docx`
someone made: the tool renders structure and text, and does not invent layout.
PDF is reproducible (the engine's wall-clock stamps are replaced in place), but
only the Chromium path has been exercised end to end — the LibreOffice path is
implemented and selected when present, and has not been run without LibreOffice
installed.

## The POA&M is validated by schema, not by the reference tool

The reference implementation's `validate` does not implement the plan of action
and milestones model: given a POA&M it reports "required key [assessment-plan]
not found" and rejects `plan-of-action-and-milestones` as extraneous, because it
tries to read the document as an assessment plan. That gap is now covered from
the other side: `demo/scripts/validate-schema.py` validates emitted documents
against the release's JSON Schema, pinned by version and by the sha256 of each
schema file, and CI runs it over the committed samples plus a freshly generated
POA&M.

What that check cannot do is the constraint tier — `allowed-values`, `expect`,
cross-reference integrity — which the reference tool applies to the other document
types. So a POA&M is schema-valid and structurally tested; it is not held to the
same tier as the SSP and results, and a reviewer should treat that as the
difference it is.

The first run of this check found two real defects in the POA&M the tool had been
emitting: `system-id` was a bare string where the model requires an object, and
`risk` was missing its required `statement`. Both are fixed; the point is that
nothing had looked.

## PDF reproducibility is engine-specific

The renderer replaces the browser's wall-clock stamps with a fixed date, which
makes two runs byte-identical — on the browser build where that was measured
(macOS Chrome, 2026). A different Chromium build may stamp metadata the
normaliser does not know about, so CI asserts the structure instead: a real PDF
with the same page count. The byte-identical claim is re-run with
`OSCAL_PDF_BYTE_IDENTICAL=1` on a machine whose engine has been checked. Calling
that "reproducible" without the qualifier is how a gate becomes a lie.

<!-- pack-nav -->
---
**Previous:** [← Ch. 5 — The migration path](05-migration-path.md) · **Next:** [Ch. 7 — What this buys you →](07-benefits.md)
<!-- /pack-nav -->
