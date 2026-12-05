# Where do the OSCAL files live? Choosing a git directory structure

A decision guide for the architect who has to answer a question that every
OSCAL adoption eventually hits: *once the JSON files exist, where in the git
repo do they go?* One directory? One per system? Something more structured?
This chapter gives the options, who each one fits, and an eight-question
framework for choosing. The prior storage question (files in git vs a
database) is settled in the reference architecture: the authoring truth is
JSON files in a git repo, with derived serving tiers recomputable from it.
This chapter is about the shape of that repo. Get the shape right and the
review, the diff, and the audit all get easier. Get it wrong and the repo
will quietly fight you for years.

## The three layouts that cover almost everyone

### 1. A single flat directory

Every OSCAL file in one directory. It works, and it is the right answer, for
exactly one shape of estate: one system, one baseline, one or two people.

- **Good:** nothing to navigate, nothing to explain, `cat` and `grep` just
  work.
- **Fails when:** a second system arrives. Two SSPs plus their controls in
  one directory means name collisions, no review boundary, and the quarterly
  catalog update touches everything at once. Versioned filenames
  (`catalog_v26_09_final_FINAL.json`) are the smell that says the structure
  is gone.

Do not read this as a dismissal. For the estate it fits, flat is honest and
fast, and the tree would be over-build. The section on choosing tells you
when you are that estate.

### 2. Per-system (per-project) directories

Each system gets its own directory holding its SSP and the controls it
references. This is trestle's `ssp/<system>/` pattern: the system boundary is
the directory boundary, and everything an auditor needs for one system sits
under one root.

- **Good:** clean review isolation per system; two teams can work without
  colliding; an auditor can be pointed at one directory.
- **Fails when:** every system directory carries its own copy of a shared
  catalog. Five systems on PROTECTED means five copies of a 2.7 MB catalog
  and five quarterly diffs to run. Isolation bought with duplication.

### 3. Layered: shared content + per-system plans (the default)

Shared `catalogs/` and `profiles/` at the top, referenced by per-system
`ssp/` and `component-definitions/` directories. One catalog for the whole
estate; each system directory holds only what is genuinely its own.

- **Good:** one catalog means one source of truth for the quarterly ISM
  diff; per-system directories keep review isolation; shared components
  (a vendor's SSP fragment used by three systems) are written once.
- **This is the default for any estate with more than one system, a shared
  baseline, or more than one team.** It is trestle's native layout and the
  one the rest of this chapter assumes.

Think of it as the difference between a filing cabinet and a library: the
cabinet grows a drawer per system and copies everything, the library shelves
one copy of each book and lends it out. OSCAL's import hrefs are the library
catalogue, and they work precisely because the shared copies stay in one
place. The moment you copy a catalog into five system directories you have
also copied its drift, because the next quarterly ISM release will be applied
five times, reviewed five times, and slightly differently each time.

## The refinements that answer the hard cases

**Version-scoped catalogs.** Put the regulator's release version in the
catalog path: `catalogs/ism/PROTECTED/v2026.09.4/`. The quarterly ISM
release then lands as a *new directory*, the old version stays as audit
history, and `oscal-cli diff` compares two versions directly. Without this,
a catalog update overwrites the old file and the "what changed this
quarter" question has no answer. The only cost is a convention: something
has to point at *current* (a symlink or a one-line manifest), and that
pointer must be documented. It is a small cost, and it is the difference
between a quarterly review round and a quarterly archaeology dig. The
versioned paths also carry the audit story: a reviewer can open a pull
request that adds `v2026.12.1/` and see exactly what the regulator changed
since `v2026.09.4/`, without any tooling beyond `git diff`.

**The authoring/derived split.** Keep the committed tree small and
human-reviewable by separating what people write from what tools generate.
Authoring truth (SSPs, profiles, adopted legacy rows) lives in `oscal/`,
committed and reviewed. Generated artifacts (resolved baselines, assembled
splits, derived matrices) live in `build/`, gitignored or release-tagged.
This keeps a 2.7 MB generated catalog out of every pull request that is
really about a 200-line SSP change. The repo this pack ships with already
does exactly this (`testdata/` and `data/work/` committed, `build/`
gitignored). The discipline is simple: if a human did not write it and a
reviewer would not read it, it does not belong in the reviewable tree.

**Regulator-mirror layout.** Copy the upstream tree shape
(`catalogs/<ns>/<version>/`) exactly. Worth it when you drop vendor or
regulator packs in unmodified; pure overhead when you do not.

**Split fragments.** Trestle can split a large catalog into per-control
files and reassemble on demand. Only justified for documents at the
5–10 MB edge (git chafes there); below that it is tool dependence that
makes the file "a lie until assembled."

**Content-addressed directories.** UUID-named from content hashes. A
reproducibility winner for artifact pipelines, a review and comprehension
loser for people. A phase-two verification layer, not a primary layout.
There is a middle path worth naming: keep the human layout for authoring,
and let the build pipeline emit content-addressed copies into a release
directory when reproducibility matters; the humans read `ssp/`, the pipeline
reads hashes, and neither has to give up its native way of working.

## Which organisations should choose which

The layout should track the estate, not the other way round. A few familiar
shapes cover most of the space:

- **One system, one baseline, solo owner:** the flat directory is correct.
  Do not build the tree; the framework's own falsification rule says flat
  wins here.
- **A small bank with two systems, both PROTECTED:** layered shared catalog
  + two per-system directories. Six files maintained instead of ten.
- **A large enterprise with systems at different baselines:** layered, with
  one `catalogs/` holding each resolved baseline (`PROTECTED/`, `E8-ML1/`)
  and per-system profiles. The shared layer survives multiple baselines;
  what splits is the profile, not the catalog.
- **A multi-team estate:** per-system directories are non-negotiable for
  merge sanity; the shared catalog stops the duplication that would
  otherwise follow.
- **A heavy consumer of vendor packs:** add the regulator-mirror layer so
  packs drop in unmodified.
- **An estate with very large documents (5–10 MB+):** split fragments, and
  only there.

## Choosing: the eight-question framework

Work the questions top to bottom. Each one narrows the remaining space; by
question eight the layout is effectively decided. Answer them with the
estate you will have in eighteen months, not the one you have today.

| # | Question | If yes | If no |
|---|---|---|---|
| 1 | How many systems will this hold? | more than one → per-system dirs | one → flat is fine |
| 2 | Do systems share a baseline? | layered shared catalogs | per-system profiles, still one catalog |
| 3 | Do multiple teams write files? | per-project isolation | flat tolerable |
| 4 | Does the regulator release quarterly? | version-scoped catalogs + a current pointer | version scoping optional |
| 5 | Are any documents 5–10 MB or larger? | trestle split/assemble | plain files |
| 6 | Do you ingest vendor/regulator packs unmodified? | regulator-mirror layer | skip |
| 7 | Do generated artifacts pollute reviews? | authoring/derived split (`build/` gitignored) | single tree |
| 8 | Is reproducibility a pipeline requirement? | content-addressed phase-two layer | derive UUIDs only |

## The shape the default leads to

```
oscal/                        committed authoring truth
  catalogs/
    ism/
      PROTECTED/<version>/    resolved baseline, version-scoped
      E8-ML1/<version>/
  profiles/
    <system>-<baseline>/      per-system profiles referencing the catalogs
  component-definitions/      shared components (vendors, platforms)
  ssp/
    core-banking/             per-system boundary
    meridian-core/
  work/                       review-gated legacy extraction rows
build/                        gitignored: generated baselines, matrices
```

This is trestle's layout, the repo's own de-facto split, and the
version-scoped cache pattern the toolchain already uses — three expressions
of the same idea at three scales.

## Where AI sits in the tree

An estate with a growing AI presence (the Meridian assumption) needs the
same discipline, applied to components. The tree above already has the
shelf: `component-definitions/` is where AI workloads live, and the rules
that keep a catalog honest apply unchanged:

- **One component definition per AI workload.** A fraud-detection model, a
  customer assistant, a credit-decisioning model, an internal copilot: each
  is its own component, carrying model version and lineage in its
  characteristics. A model update is then a diff to one file, not a
  rewrite of a blob.
- **Agentic systems are capabilities, not monolithic files.** An agent
  spans model, tools, memory and orchestration, so it is a capability over
  several component definitions. The layout should make that visible:
  `component-definitions/<system>/<agent>/` containing the model, the tool
  and the memory components, so a change to one tool is a change to one
  file in the tree.
- **The AI RMF catalog is imported, not hand-built.** NIST ships the AI RMF
  in OSCAL form; it belongs under `catalogs/` like the ISM does, versioned
  and diffable, and framework updates land as a directory change. The
  catalog does not need a special AI section; it needs a normal one.
- **AI controls and no-anchor gaps are recorded in the same tree.** The ISM
  AI controls (ism-2072, ism-2091) are ordinary controls and sit in the
  same resolved baseline. Agentic concepts with no single ISM anchor are
  recorded as props on the component (no direct anchor, empty control
  mapping) rather than forced into a nearest-guess link, so the gap is a
  named, reviewable fact in the same pull request that touches the model.
- **The version and authoring splits apply to models as much as catalogs.**
  A model component changes on a cadence of its own; the same
  version-scoping and review discipline keeps model drift visible the way
  catalog drift is.

The layout does not give AI a separate section. That is the point: the
spine treats the model the same way it treats the ledger, and the tree
should too.

## The one governing rule

**Decide the layout once, early, and document it in the repo README.** Every
OSCAL document references its profile and catalog by href, so changing the
layout later means a repo-wide href migration. The cost is not in any single
choice; it is in changing the choice. An architect who picks the layered
default for any estate beyond the single-system case and writes the decision
down has done the load-bearing part of this chapter. What remains is
enforcement, and enforcement is cheap: a CI check that asserts every import
href resolves within the tree catches a drift that would otherwise surface,
months later, as an assessor's question about why a plan references a file
that no longer exists.

The framework is deliberately falsifiable: if the estate is genuinely one
system and one baseline, flat is right and the tree is over-build. Choose
the smallest structure that still gives every system, baseline, and team its
own review boundary, and no smaller. The layout should feel a little too
small on day one; it should feel exactly right on the day the second system
arrives.

<!-- pack-nav -->
---
**Previous:** [← Worked walkthrough: Meridian Mutual's first OSCAL year](09-walkthrough-meridian-year.md)
<!-- /pack-nav -->
