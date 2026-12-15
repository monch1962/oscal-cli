# Plan: OSCAL-in-30-seconds onboarding for the non-OSCAL user (P1 set)

Source: six-thinking-hats assessment of oscal-cli capability & usability from a
non-OSCAL lens (White/Black/Yellow/Green/Red/Blue, Dec 2026). Verdict: the
vocabulary wall at first contact is the single usability failure; the fixes are
cheap and mostly content-already-written. This plan ships the P1 set.

## Goals
1. A 30-second "what is this / OSCAL in one breath" primer reachable from the
   README top, the `--help` footer, and the wizard landing ("Start") tab.
2. A problem→verb map at the top of `--help` ("I want to… → which verb").
3. A one-click guided-demo affordance in the wizard that replays the existing
   `demo/scripts/run-demo.sh` (Meridian tour) via a new serve route.

Definitions (the primer's four boxes):
- OSCAL = a NIST data format for exchanging compliance documents.
- catalog = your control library; profile = your chosen baseline;
  SSP = your security story; assessment-results = your audit trail;
  POA&M = your remediation list.

## Tasks (each test-first: failing test → implement → green → commit)

### T1 — `--help` primer + problem→verb map (main.go `usageText`)
Add to `usageText`: a short primer block ("OSCAL = NIST data format for
exchanging compliance documents. This tool prints and processes those
documents. You don't need to know the format to read the outputs.") and the
four-word vocab map, plus a "What do you want to do?" → verb table.
- Test: `TestHelpHasPrimer` — asserts `usageText` and `usageFor` output contain
  the primer sentence and at least 4 problem→verb rows ("want→which").
- Test: existing verb list still present (no regression).

### T2 — README primer section
Insert a short "What is OSCAL?" callout near the top (before the long
capability paragraph), spelling the acronym and the four document types.
- Test: none (docs); verified by the humanizer gate + eyeball. Trailing
  content unchanged.

### T3 — wizard landing primer (index.html `tab-launch`)
Add a compact primer panel above the persona cards on the Start tab, with the
same four-word vocab map and a one-line definition, plus an identical
vocabulary expansion inside the STEP_LIBRARY render path is NOT required here
(steps already explain themselves); this is the landing only.
- Test: `TestWizardLandingPrimer` — parse embedded index.html, assert the
  primer marker text appears in `#tab-launch` and the vocab map is present.

### T4 — guided-demo route + wizard button (serve.go + serve_test.go + index.html)
- New `POST /demo` serve route: runs `demo/scripts/run-demo.sh` (offline
  by default — the script skips network `fetch`) with a bounded timeout,
  streams the transcript as text. Bounded: rejects if the demo dir is absent;
  long-running guard so a hung script cannot wedge the server.
- Wizard Start tab: a "Run the guided demo" button that POSTs `/demo` and
  shows the transcript in a panel below (with a "why this matters" caption
  and a link to the command).
- Test: `TestServeDemoRoute` — route is registered (wrong method→405,
  body contains demo banner or a clean not-found error when demo data absent);
  `TestServeWebUI` still passes (page unchanged signature).

## Acceptance
- `go test ./...` green; `go vet` clean.
- `oscal-cli help` shows the primer + problem→verb map.
- README top explains OSCAL in one paragraph.
- Wizard Start tab shows the primer and a guided-demo button wired to `/demo`.
- Existing help/verb/wizard behaviour unchanged.

## P2 set (built immediately after P1; same TDD loop)
The Green Hat prioritised: per-step prerequisite banners, in-situ acronym
popovers, `--classification` value hints, step-title renames (P2); persona
aliasing (P3, cheap). All target the first-contact vocabulary wall.

### P2-A — step-title renames (wizard jargon -> plain intent)
Rename step titles a non-OSCAL person cannot parse, keeping lib/verb/command
intact:
- "Harvest the controls" (assess, ×2) -> "Build the assessor workbook"
and re-word the profile card ("anti-dangling gate" -> "refuses a pick that is
not actually in the catalogue").
- Test: `TestWizardPlainTitles` — embedded index.html must not contain
  "Harvest the controls" or "anti-dangling"; must contain the new titles.

### P2-B — `--classification` value hints (help text + wizard)
The CLI help for apply/fetch and the wizard's classification field should show
the known Australian bands and note it selects, not semantically validates.
- help: add to usageText a "classification bands" hint on apply/fetch.
- wizard: fetch/apply classification field label gains a hint line.
- Test: `TestHelpClassificationHint` (usageText contains OFFICIAL/PROTECTED/
  TOP_SECRET and "not semantically"); `TestWizardClassificationHint`
  (index.html field label hint). 

### P2-C — per-step prerequisite banners
Each STEP_LIBRARY entry whose output needs an artifact another step or
colleague produces (assess needs a component-definition; matrix --irap and
findings need the IRAP/filled workbook; components needs IaC state; map needs
a policy but ships one) gains a `needs:` array rendered in the instruction
card as "You'll need: X (produced by / comes from Y)".
- Test: `TestStepLibraryNeeds` — every lib whose renders or inputs reference an
  unconsumable artifact declares a `needs`; every `needs` entry has artefact+where.
- Render: instructionsHTML prints "You'll need" from lib.needs.

### P2-D — in-situ acronym popovers (lightweight)
A small GLOSSARY (OSCAL, ISM, IRAP, Essential Eight, POA&M, Rego, SSP, AESCSF)
rendered as hover/`<details>` expansions inside the wizard: the primer already
covers the core five; add the remaining terms to the Start-tab primer list and
make the STEP_LIBRARY cards expand the acronyms they use on first mention.
- Test: `TestWizardGlossary` — embedded index.html contains a GLOSSARY const
  with at least {OSCAL, ISM, IRAP, POA&M, Rego, Essential Eight}; the primer
  list covers them.

### P2-E — persona aliasing (P3, cheap)
Each persona card gains a neutral one-line alias beside the Australian title
(e.g. "Authorising Officer — the decision-maker"), so a non-Australian GRC
person can still pick the right path.
- Test: `TestWizardPersonaAlias` — every PERSONAS entry has an `alias` field
  and the Start-tab card render includes it.

## Acceptance (returns to the six-hats criteria)
- `go test ./...` green; `go vet` clean.
- No wizard step title or profile card uses the flagged jargon.
- classification bands shown in help + wizard, with the not-validating note.
- Assessor steps and palette explain what you need before the step.
- Glossary expands the acronyms on the Start tab and in step cards.
- Persona cards carry a neutral alias.

## Post-P2, still parked (P3 the rest)
Glossary popover on every term, "not sure who you are?" persona router,
`--classification` value validation (vs hint only).
## P3 set (built after P2; parking list from the six-hats plan)
The remaining three parked items, all targeting the same first-contact wall.

### P3-A — classify `--classification`: real value validation (vs hint only)
Black: a typo like `PROTECTD` or `OFFICIAL:SENSITIVE` silently yields an empty
control list (case/typo uncertainty). Implement canonical-band validation:
- internal/mirror gains `KnownClassifications()` (the resolved-profile bands:
  NON_CLASSIFIED, OFFICIAL:Sensitive, PROTECTED, SECRET, TOP_SECRET) and a
  `Normalize` that is case-insensitive: accept OFFICIAL:SENSITIVE -> the
  canonical OFFICIAL:Sensitive; reject UNKNOWN with a band list and the value.
- cmdApply + cmdFetch normalize their classification flag through it and fail
  with the message (non-zero exit) on an unknown band, instead of silently
  producing an empty list / an opaque artifact-not-found error.
- Tests: mirror package classification normalization; a main_test asserting
  `apply --classification PROTECTD` exits non-zero with the bands that say
  why; `OFFICIAL:SENSITIVE` accepted.

### P3-B — "Not sure who you are?" persona router (wizard)
Start tab gains a small router: "Not sure which persona?" -> three plain
questions (do you decide what to comply with / assess a system / own the
baseline?) -> suggests the matching persona. Pure client-side JS + a
`router-box` block; the recommended-card highlight is not required, only the
suggestion text under the router.
- Test: TestWizardPersonaRouter — index.html contains a `router-box` element,
  a trigger string "Not sure which persona", and a function `recommendPersona`
  mapping answers to persona names.

### P3-C — acronym popovers on every term (wizard cards)
The STEP_LIBRARY instruction cards should expand GLOSSARY acronyms inline:
render each known acronym (ISM, IRAP, POA&M, Rego, SSP, ...) that appears in a
card's desc/inputs/outputs as an `<abbr title="definition">ACR</abbr>` so a
hover explains it on the spot, not only on the Start-tab glossary.
- Test: TestWizardCardAbbr — the instructionsHTML body builds `<abbr` for
  GLOSSARY terms (assert the render template references GLOSSARY when framing
  a term); step library html must contain the abbr-expansion helper.
