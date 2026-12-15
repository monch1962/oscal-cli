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

## Out of scope (P2/P3 from the assessment)
Per-step prerequisite banners, in-situ acronym popovers, `--classification`
value hints, step-title renames, glossary popover, persona router/aliases.
