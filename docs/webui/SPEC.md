# oscal-cli Web UI — specification

A wizard-driven web interface for `oscal-cli`, aligned to the six personas the
repo already documents, exposing **all** functionality through the UI. It runs
locally on an operator's laptop and is a second thin front end over the same
in-process `internal/*` libraries the CLI and `serve` already share — it does
not re-implement any pipeline logic.

This spec is the product of a DeBono six-thinking-hats session. The hat
sections (White / Green / Yellow / Black / Red / Blue) are kept visible at the
end as the analysis that produced the design; the normative spec is the
chapters before them.

---

## 1. Design requirements

| # | Requirement | Source |
|---|---|---|
| R1 | Align to the six personas the repo already names | `docs/{architect,assessor,authorising-officer,baseline,devops,instance-assessment}-pack/` |
| R2 | All functionality exposed through the UI | User directive |
| R3 | Wizard-type interface that *leads* each persona to each step | User directive |
| R4 | Local, single-operator tool; no multi-user auth/RBAC | User directive |
| R5 | Backed by the existing `serve` loopback HTTP API | User directive |
| R6 | Privilege-heavy verbs included, as gated dry-run→confirm actions | User directive |
| R7 | Deterministic output preserved (byte-stable, input-digest props) | Repo contract (`internal/*` tests) |
| R8 | Every emitted OSCAL document gateable by `validate --full` | Repo contract (`--full`, 8 pinned NIST schemas) |

**Anti-balloon rule (the one hard constraint):** the UI composes the *existing*
serve endpoints verb-by-verb. It does not re-derive profile-resolution, control
scoping, or the assessment spine. If a verb's engine grows, the HTTP handler
for it grows; the UI never grows its own engine. (This is the Black-Hat verdict
in Section 7: an orchestrating UI is the same balloon my earlier hats pass
declined as a `run` verb — in browser form it is worse.)

**Anti-hide rule (equally hard):** every wizard step surfaces the exact command
being built, copyable, to stderr+UI. A user who cannot see the command loses
the escape hatch that makes a demo tool trustworthy.

---

## 2. Personas and their wizards

*Wizard v2 (this session): every persona step now carries an instruction card
rendered from the shared `STEP_LIBRARY` — what the step does, its inputs, its
outputs, and the human documents its artefact can render ("View as document").
The presets below are unchanged in step order; the cards add the guidance
(W1–W4) and the render affordance (G1–G11) on top.*

The six personas map to outcome-named wizard flows. Each preset is the SAME
wizard engine with a step order (`steps`) and a list of verb detail to hide
(because the persona does not need the CLI vocabulary). A preset is a
*thinning*, never a separate implementation.

Legend: **em** = this session's ending `validate --full` gate; **(g)** = gated
privilege action; **visible ❯** = verb is exposed but as an optional step the
persona may skip.

### 2.1 Architect
*Job: decide what the compliance spine is. Reads `architect-pack`.*
1. **Refresh the baseline** — `fetch` (live mirror) or upload a catalogue.
2. **Author a profile** — `profile` (pick controls; anti-dangling gate).
3. **Resolve it** — `resolve` → assessed control list.
4. **Map overlays** — `map --format oscal` (APRA/PSPF/SOCI cross-walk).
5. **Validate everything** — `validate --full` on profile + resolved catalog.

### 2.2 Assessor
*Job: record implementation/evidence/findings. Reads `assessor-pack`.*
1. **Scope the assessment** — `plan` (issue the assessment plan) + `matrix --irap` (locked scaffold workbook).
2. **Harvest the controls** — `assess` (component-definition → assessor workbook).
3. **Record your judgement** — `findings` (workbook → assessment-results), incl. `--evidence-dir` (sha256-verified artefacts) and `--plan` scope enforcement.
4. **(optional) Hand over the gaps** — `findings --poam` → plan of action.

### 2.3 Authorising Officer
*Job: the final approve-to-operate call. Reads `authorising-officer-pack`.*
1. **Read the portfolio** — `rollup` (one row per system).
2. **See the change** — `trend` (what closed/reopened) + `stale` (baseline lag).
3. **Build the report** — `report` (model + md/pdf/docx via brand pack).
4. **Sign / issue** — `publish` **(g)** (Confluence) — dry-run → diff → confirm.

### 2.4 Baseline & Cross-walk Owner
*Job: keep the spine honest. Reads `baseline-pack`.*
1. **Refresh the baseline** — `fetch`.
2. **Diff the releases** — `diff` (quarterly delta).
3. **Author + resolve profiles** — `profile` / `resolve`.
4. **Keep the cross-walk honest** — `map --format oscal`.
5. **Gate it** — `validate --full`.

### 2.5 Platform / DevOps Engineer
*Job: operate the toolchain end-to-end. Reads `devops-pack`.*
1. **Migrate the legacy store** — `legacy` (adapter rows; `--connector xlsx|pdf`).
2. **Compose the SSP** — `ssp` (system plan; `--component-def` inheritance).
3. **Diff the component register** — `components` (register vs IaC state).
4. **Remediate** — `remediate` (client response → POA&M), `overdue`.
5. **Validate + publish** — `validate --full`, `report`, `publish` **(g)**.
   - Power users use the Command Palette (2.7) instead of the wizard for this
     persona; both emit the same commands.

### 2.6 Instance-level assessor (cloud / Kubernetes)
*Job: assess a specific deployment. Reads `instance-assessment-pack`.*
1. **Author the component-definition** — `component-def` (from a service tree).
2. **Harvest the controls** — `assess`.
3. **Scope** — `plan`.
4. **Record** — `findings` (+`--evidence-dir`).
5. **Loosen the report** — `rollup`.

### 2.7 Command Palette (open to all)
A power-user overlay that runs any of the served verbs directly (all 25: every
CLI verb except the control verbs `serve`/`help`, plus `summarise` and
`version`). Reuses the same
form components and the same backend mapping as the wizard; every run echoes
the command. This is what makes "the CLI is never far away" literal.

---

## 3. The wizard engine

*Wizard v2 additions: the step's guided form is now preceded by an instruction
card (`STEP_LIBRARY[lib]`): description, inputs, outputs, and — when the
artefact the step produces (or holds as a field) can be rendered — "View as
document" buttons backed by `RENDER_MAP` (each maps one render verb to an
existing serve endpoint; sources are `body` = the step's own form fields,
`field:<k>` = one specific field, or `output` = the document the step just
produced). Renders whose request would need pipeline logic the step never ran
are deliberately NOT offered — a dead-end button is worse than none. The
render-honesty rule mirrors the anti-hide rule: a listed render must resolve to
a wired serve route, enforced by `TestRenderMapRoutesResolve`.*

One engine, six presets. Each wizard session:

1. **Launcher** — choose a persona (or Command Palette). (R3)
2. **Workspace** — create/open a named workspace that owns the inputs you
   upload (catalog, workbook, policy, component-definition) and the artifacts
   you produce (profile, resolved catalog, SSP, AR, POA&M, report). Inputs are
   stored server-side in the serve cache dir so a crash mid-wizard does not
   lose a filled workbook. (Black-Hat state-loss verdict, §7.)
3. **Stepper** — the persona's step list. Each step is one verb:
   - **Guided form** — required flags as marked fields, defaults shown, legal
     values listed (mirrors `formatAllowed`'s allowed-set).
   - **Show-command** — the assembled CLI, copyable, always visible.
   - **Run preview → Run** — dry-run first for verbs with side effects.
   - **Gate** — if the verb emits an OSCAL document (R8), the step auto-runs
     `validate --full` and shows problems inline. Green lights the step.
4. **Artifact viewer** — inspect a produced document: JSON render, the input
   sha256 chain (`input-workbook`, `input-controls`, `input-catalogue`,
   `input-plan` props), DOWNLOAD, and "handed to next step".
5. **Close** — target hook for `report`/`publish`, and the workspace summary.

**Determinism (R7):** the wizard runs the same code the CLI runs, so identical
inputs → byte-identical outputs. The artifact viewer surfaces the digest chain
so an AO can verify provenance without trusting the UI to say so.

---

## 4. Screens

| Screen | Purpose | Key UI |
|---|---|---|
| `launcher` | pick persona / palette | persona cards; palette trigger |
| `wizard` | the current persona's stepper | stepper rail, form, show-command, gate result |
| `artifact` | inspect one produced document | JSON tree, sha256 chain, DOWNLOAD, next-step |
| `gate-shield` | privilege-verb flow | dry-run panel → side-by-side diff → confirm → result |
| `palette` | raw verb runner | verb form (same components) + command echo |
| `workspace` | the drawer holding inputs+artifacts for a session | upload, list, reuse |
| `settings` | local config | loopback address, `--token-env` var name, mutool/pandoc/libreoffice paths, theme |

---

## 5. Gated privilege actions (§ R6)

`publish`, external `report` converters, live `fetch`, and `legacy --connector
pdf` all have real side effects. Each opens the **gate-shield**:

1. **Pre-flight** — the UI checks the prerequisite (e.g. `--doctor`: pandoc /
   libreoffice present; `mutool` for PDF; loopback reachable) and *warns*, not
   silently fails.
2. **Dry-run** — run with `--dry-run`/`--doctor` where the verb has one;
   otherwise a "what will happen" summary + the exact command.
3. **Confirm** — a forced confirmation screen that prints precisely what will
   be written or called (Confluence page title/space for `publish`; converter
   invoked for `report`). Cannot be bypassed with Enter.
4. **Execute** — run once; result surfaces in the artifact viewer.

**Credential rule (Black-Hat verdict, §7):** `publish` reads its bearer token
from `--token-env` (an OS env var), never from a field in the page — no token
enters browser history, autocomplete, or the saved workspace.

---

## 6. Backend mapping

The UI is the third consumer of the same `internal/*` libraries. Every control
maps 1:1 to an existing serve endpoint; nothing is re-implemented.

| Wizard verb | Existing backend | Notes |
|---|---|---|
| `apply` | `POST /apply` | |
| `diff` | `POST /diff` | |
| `matrix` / `--irap` | `POST /matrix`, `POST /matrix/irap` | workbook DOWNLOAD, `format: xlsx` |
| `map` | `POST /map` | add `format: oscal` to the served allowed set (mirror CLI) |
| `ssp` | `POST /ssp` | |
| `findings` / `--poam` | `POST /findings` | workbook base64; `poam:true` |
| `components` | `POST /components` | |
| `component-def` | `POST /component-def` | |
| `assess` | `POST /assess` | |
| `legacy` / connector | `POST /legacy` | PDF connector needs `mutool` pre-flight |
| `validate` | `POST /validate` | `full:true` in the body |
| `summarise` | `POST /summarise` | **NEW (v2)** — `{catalog | controls, format: text\|json}`; exactly-one-of contract, same engine as the CLI summarise verb (renders the first workflow artefact — the imported catalogue — as a human page) |
| `resolve` | `POST /resolve` | |
| `profile` | **NEW `POST /profile`** | see §6.1 |
| `overdue` | `POST /overdue` | |
| `plan` | `POST /plan` | |
| `rollup` | `POST /rollup` | |
| `stale` | `POST /stale` | |
| `report` | `POST /report` (model) + **NEW** format routes for md/docx/pdf | see §6.2 |
| `trend` | `POST /trend` | |
| `remediate` | `POST /remediate` | |
| `publish` | **NEW** gated `POST /publish` (dry-run + confirm) | see §6.3 |
| `fetch` | `GET /fetch` | live mirror; gate pre-flight |
| `version` | `GET /version` | |

### 6.1 `profile` — new served route
**BUILT (feat/webui branch).** `POST /profile` with body `{catalog,
catalog_id, title, version, control_ids, format}`. The anti-dangling gate
(selected control absent from the catalogue → 400) is enforced by the shared
`profileAuthorFromBytes` core both the CLI and the route hand into; the
emitted `imports[].href` is the caller's workspace catalogue id
(`catalog_id`), never a disk basename — so the profile points at the workspace
document rather than a sibling file that cannot exist in a request body.
Tests: `TestServeProfile` (RED→GREEN; correct href/metadata/with-ids; missing
field and dangling pick each 400).

### 6.2 `report` rendered formats — new routes
**BUILT (feat/webui branch).** `POST /report` with `format: md|html|docx|pdf`
plus a `brand` pack name (resolved under `report/brand/<name>`, walked up from
the working directory, or a literal path with a slash) returns the rendered
bytes with the right content type, via the same `docx`/`pdf` helpers the CLI's
`renderBranded` uses — a served report is byte-for-byte what `--format md`
prints. The md path is pure template (no pandoc) and fully testable; docx/pdf
go through pandoc with the standard pack when present. Pre-flight warnings
(deploying the `--doctor` logic as an error, not a silent gap) remain a future
polish. Tests: `TestServeReportRendered` (markdown body carries title/client/
provenance; missing brand and unknown format each 400).

### 6.3 `publish` — new gated route
**BUILT (feat/webui branch).** `POST /publish` with a `dry_run` field. A
dry-run builds the page body and **arms** its content sha256 in-memory (no
token, nothing written); a confirm (`dry_run: false`) of content that was not
dry-run first is a 403, and a confirm without a `CONFLUENCE_TOKEN` in the
serve process's environment is a 403 before any network call. The token comes
from the server env (`CONFLUENCE_TOKEN`, optional `CONFLUENCE_EMAIL`), never
the body — the §5 credential rule holds by construction. The arming record is
consumed on success, so the next publish needs a fresh dry-run. This is the
first time `publish` is reachable over the loopback API — required by R2
("all functionality exposed"). Tests: `TestServePublishGates` (dry-run plan;
confirm without env token refused; confirm of never-armed content 403 even
with a token present).

---

## 7. The hats analysis (method)

Run directly (facts in hand). Sequence: White → Green → Yellow → Black → Red →
Blue. This is the reasoning the chapters above encode; kept visible per the
user's "hats as anatomy" preference.

### White Hat — facts
Six personas already named and job-defined by the repo's own packs. 25 verbs;
27 serve endpoints (the 25 verbs plus `demo` and the index); `serve` is
loopback, token-gated beyond loopback, and a
thin front end over the same `internal/*` the CLI uses. `validate --full` and
`map --format oscal` and `profile` are first-class. Determinism and input-digest
props are contractual. `publish` (credentialed Confluence write) is deliberately
NOT a serve route today; `report` docs/PDF and `legacy --connector pdf` need
external binaries.

### Green Hat — options
Seven generated (in §above, this section's Green list): persona-first wizard;
outcome-named (not verb-named) steps; one universal wizard with presets;
workspace/project model; command-palette+hybrid; gated-action shield;
validate-inside-the-flow. Fused into a single design (Option 2 is the naming
rule, Option 1 the structure, Option 3 the engine, Option 4 the state, Option 6
the privilege handling, Option 7 the gate-at-every-step).

### Yellow Hat — gains, tied to mechanisms
A non-CLI persona can run the whole year (wizard steps = pack steps; guided
forms). Determinism is a trust feature (digest chain, show-command). Gated
actions keep "all functionality" literally true without an unattended bomb
(dry-run → diff → confirm). One engine + six presets avoids 6× form drift.
`validate --full` inside the flow makes the strictest check the most
approachable.

### Black Hat — real risks, not noise
**(1) Orchestrator balloon** — the UI must compose existing endpoints, never
re-derive the spine; the prior hats pass declined a `run` verb for exactly this
reason, and a browser orchestrator is worse. **(2) State-loss** — a filled
workbook lost on crash; the workspace is server-side state, not browser memory.
**(3) Credential exposure** — publish's token must come from env, never the
page. **(4) Wizard can hide the CLI** — every step must echo the command.
**(5) Presets must be thinnings, not new implementations.** **(6) Local-only
means no cross-machine collaboration — accepted, but not implied.**

### Red Hat — feelings
Assessor/AO relief ("usable without the flags"); architect/engineer suspicion
("another UI that can't do what my shell does") — answered by the palette +
show-command, never a choice between them; operator trust only if the loopback
boundary and token-from-env rule are visibly intact.

### Blue Hat — verdict
Spec = one wizard engine, six persona presets, outcome-named steps,
all-verbs-reachable, validate-gate-per-emit, privilege verbs behind the
gate-shield, credential-free page, and a command palette so the CLI is never
hidden. Backend = existing serve endpoints composed verb-by-verb, plus three
new routes the UI legitimately needs (`/profile`, rendered `report` formats,
gated `/publish`) — each adding a route rather than duplicating engine logic,
so the anti-balloon rule holds.

**Falsification pass (what would make this wrong):**
- If profile-authoring over HTTP turns out to need its catalogue on disk (the
  `imports[].href` can't point at a real sibling), then `profile` must stay
  CLI-only and the wizard step instead builds the profile to a downloadable
  file — the spec's §6.1 claim is the falsifiable spot. **Resolved on the
  feat/webui branch**: the href is the caller's workspace `catalog_id`, so the
  profile points at a document that genuinely exists in the workspace — no
  disk sibling is referenced, and the round-trip (author → resolve against the
  same catalogue key) is verified live.
- If an assessor or AO is found, in user testing, to not benefit from a wizard
  (they just want the command), the wizard is over-built and the Command
  Palette becomes the primary UI.

---

## 8. Deliverable/iteration notes

- **This is a spec**, not an implementation. Next steps (separate hats/build
  session): (a) add `POST /profile`, rendered `report` routes, and gated
  `POST /publish` to `serve` with TDD — the three backend gaps the UI needs;
  (b) add `format: oscal` to `POST /map`'s allowed set; (c) then build the
  front end as a static page over the loopback API.
- **Not in scope:** XML/YAML `convert` (deferred per the JSON-first decision);
  multi-user auth/RBAC (local operator); mobile layout.