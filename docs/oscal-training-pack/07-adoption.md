# 7. Adoption paths

**Hat: Green (creativity, alternatives, new ways through).**

The Black hat priced the costs and the Yellow hat named the benefits. This
chapter is about the way through the middle: how a real organisation actually
adopts OSCAL, given the costs are real and the tooling is uneven. It is not
an all-or-nothing decision. It is a set of incremental paths, an honest
build-versus-buy posture, a look at OSCAL v2, and the specific Australian
angle that changes the priorities for architects who sit there.

## 7.1 The start-small principle

The single most important strategic move is to refuse the all-or-nothing
frame. OSCAL does not require you to convert your entire compliance estate on
day one, and the teams that succeed treat it as a set of small, reversible,
measurable first steps around one controlled boundary. This is the
incremental approach that FedRAMP's own community feedback calls for as a
remedy to the "very difficult to adopt" con `[view]`. Start with one system,
one baseline, and two or three verbs, and let the value compound before you
expand.

The pack's suggested first steps, in order of increasing commitment:

| Step | What it involves | Verbs/tooling | Exit criterion |
|---|---|---|---|
| 1. Read | Reproduce the chapter 3 shapes by hand on a real catalog | A text editor + the NIST content repo | You can explain Catalog/Profile/SSP structure |
| 2. Select | Fetch a real catalog in OSCAL and choose a baseline | `oscal-cli fetch`, `apply`, `validate` | A validated profile for one classification |
| 3. Diff | Put two versions side by side and diff them | `oscal-cli diff` | You can answer "what changed" in minutes |
| 4. Author | Produce one real SSP for one system against that profile | `oscal-cli ssp` | A conformant SSP for a real, bounded system |
| 5. Map | Express your cross-framework overlay as Rego rules over the spine | `oscal-cli map --policy` | A system crosses frameworks from one spine |
| 6. Scaffold | Emit the IRAP control-matrix scaffold from the resolved baseline | `oscal-cli matrix --irap --catalog` | A pre-filled matrix with implementation and evidence cells left open |
| 7. Build the loop | Widen to the continuous/quarterly cadence and gate on it | diff + strict gate in CI/cron | Release changes force a review round |

Each step is individually valuable and individually low-cost. Step 3 is
where the benefit becomes visible to bystanders, because it answers the
"what changed in the ISM" question that regulators and management both care
about.

## 7.2 The migration pattern: legacy data, review-gated

For organisations whose compliance data lives in Word, Excel, PDF and a
wiki, there is a repeatable migration shape that keeps the mess honest. You
extract to a uniform intermediate record, run a deterministic normaliser that
splits rows into accepted-versus-review based on a confidence threshold, and
never auto-commit low-confidence or contradictory rows; they go to a human
review queue.

```mermaid
flowchart LR
    PDF["PDF posture"] --> RAW["RawRow<br/>(uniform)<br/>source, system,<br/>control,"]
    XLS["Excel register"] --> RAW
    DOC["Word SSPs"] --> RAW
    WIKI["Confluence<br/>export"] --> RAW
    RAW --> NORM["deterministic<br/>normaliser<br/>+ confidence<br/>threshold"]
    NORM --> ACC["ACCEPTED -><br/>ssp<br/>engineering"]
    NORM --> REV["REVIEW<br/>QUEUE<br/>(flagged<br/>conflicts): a<br/>human<br/>decides,<br/>never auto-<br/>merge"]
    style RAW fill:#bbf
    style REV fill:#ffd,stroke:#aa0
```

The discipline here is the point. Extraction makes legacy data
machine-readable; the review gate keeps it from becoming a load-bearing
compliance claim before a human has vouched for it. The portable, testable,
deterministic core is what you build once and reuse for every client and
every format; the per-format adapters are the per-client step.

## 7.3 Build versus buy versus borrow

An architect's first question is usually "is there a tool". The honest answer
(chapter 5.5) is that the tooling is real but fragmented, so the real question
is what to build, what to buy, and what to borrow.

```mermaid
flowchart LR
    subgraph BUILD["BUILD (in-<br/>house, small)"]
        B1["diff of two<br/>releases"]
        B2["validate a<br/>document"]
        B3["map: overlay -><br/>spine"]
        B4["awareness of<br/>AUs:<br/>classification,<br/>regulator<br/>props"]
    end
    subgraph BORROW["BORROW<br/>(open source)"]
        F1["oscal-cli verbs"]
        F2["trestle (object<br/>mgmt,<br/>validation,"]
        F3["validation,"]
        F4["XCCDF/ Tanium<br/>-> results)"]
        F5["OSCAL<br/>converters +<br/>REST<br/>API"]
    end
    subgraph BUY["BUY<br/>(commercial,<br/>carefully)"]
        C1["a GRC product<br/>with OSCAL<br/>import/ export"]
        C2["a compliance-<br/>as- code<br/>platform"]
        C3["assessor tooling<br/>when<br/>required"]
    end
    BUILD --> BORROW
    BORROW --> BUY
    style BORROW fill:#afc,stroke:#0a0
```

The pragmatic allocation `[view]`: **borrow** the open-source core (oscal-cli
or a Trestle-based stack) for the verbs every consumer needs, **build** the
thin glue specific to your jurisdiction — especially the Australian
cross-framework overlay, because that is the part with no off-the-shelf
vendor support and the part where your architectural judgement adds the most
value — and only **buy** a platform where the commodity features (inventory,
evidence workflows, assessor hand-off) genuinely earn their cost.

## 7.4 The governance that OSCAL does not automate

The pack is relentless about this boundary, so it repeats it here in the
adoption path. OSCAL makes the control cross-walk machine-checkable, but it
does not write the cross-walk. The ISM-to-PSPF-to-APRA-to-SOCI mapping is
real, on-going, analyst work that needs a named owner and a review cadence.
OSCAL makes the discipline visible and diffable; it does not remove the
judgement.

```mermaid
flowchart LR
    ISMK["ISM release<br/>(quarterly)"] --> MAPPING["the cross- walk<br/>(owned by one<br/>accountable<br/>person)"]
    REG["framework<br/>overlays<br/>change"] --> MAPPING
    MAPPING --> REVIEW["review: did<br/>changed<br/>controls still<br/>map?"]
    REVIEW --> RECORD["record + move<br/>reviewed-<br/>release head"]
    RECORD --> GATE["gate: release<br/>change<br/>forces a review<br/>round"]
    style MAPPING fill:#ffd,stroke:#aa0
```

The practical shape: one accountable owner plus a deputy, two cadences (the
quarterly ISM-release diff that the tooling gate already enforces, and an
annual or on-framework-change judgement pass that nothing automates), a
tracking head that moves only on an actual review, and the ISM's own feedback
form for per-row regulator comments. It is a governance proposal, owned by a
person, not finished policy, and it is the single most important work item
in a serious adoption — because a cross-walk that is not maintained is worse
than none.

## 7.5 OSCAL v2: adopt now, know the migration

Because v2 is a real future (chapter 2.3, chapter 5.7), the adoption path
designs for it rather than ignoring it. The rules that keep you migration-safe
are cheap and fall out of the standard's own discipline:

- **Keep your content on the current, supported v1.2.x line** and track v2
  milestones as they are published `[verified]`.
- **Do not hand-write schema tooling** against the format's sharpest edges;
  prefer the library/object-model layer (oscal-cli internals, trestle) that
  the ecosystem keeps current for you.
- **Treat your data as the durable asset, your tooling as replaceable.** If
  a v2 migration is needed, you migrate the tooling, not the meaning of the
  data.
- **Time the decision, not the panic.** Revisit the v2 timeline once per
  quarter when you diff the ISM, and adjust the migration posture then.

## 7.6 The Australian angle

For architects in Australia, the priorities differ from the US default in
three concrete ways:

1. **The spine is the ISM, and it is native OSCAL.** ASD ships the ISM in
   OSCAL, including per-classification resolved profiles (PROTECTED, etc.)
   and Essential Eight levels `[verified]`. Picking the artifact is picking
   the baseline — this is what makes the "one ISM spine, many overlays" model
   natural here.
2. **The regulator ecosystem is multi-framework.** An Australian regulated
   entity typically answers to ISM plus APRA CPS 234 + Essential Eight +
   SOCI CIRMP (+ increasingly AI obligations from chapter 8) at once. The
   control-mapping and one-spine patterns pay off disproportionately here,
   because no single vendor product covers all of them as natively as the
   ISM, and the cross-walk is exactly the kind of thing OSCAL makes
   maintainable.
3. **IRAP is an assessment, not an OSCAL certificate.** Reports stay in
   DOCX/XLSX and the authorising officer decides. OSCAL supports the
   assessment by keeping the assessed boundary honest against a moving ISM,
   but it does not replace the report or the decision `[verified]` `[view]`.
   What the tooling does is cut to a smaller, cheaper first draft of the
   same document. `oscal-cli matrix --irap --catalog` reads the resolved
   baseline and emits the control-matrix scaffold the assessor expects, with
   the control id, label, statement prose and classification already filled
   in and the implementation, evidence and assessor-finding cells left open
   for you and the assessor. It reuses the same command on every ISM release,
   so the scaffold you hand over stays aligned with the baseline they are
   assessing `[view]`. The honesty boundary does not move: the matrix
   describes the controls in scope, it never asserts they are implemented
   `[view]`.

The AU adoption path, concretely: borrow the open-source fetch/diff/apply
verbs, build the ISM-centred overlay (which is thin and high-value because
the ISM is native OSCAL), keep the cross-walk as a versioned analyst artefact
with a named owner, and let the quarterly ISM diff be the cadence that forces
the review. That is a smaller, sharper adoption than the US default, and it
is the one this pack recommends for an Australian deployment.

## 7.7 The net of the Green hat

The way through is: start small, borrow the core and build the 
jurisdiction-specific glue, keep the cross-walk as a governed artefact,
design for v2 rather than fearing it, and let the regulator's own OSCAL cadence
set your update rhythm. None of this removes the standing-up cost of chapter
5; it turns it from a cliff into a staircase, and it makes each step weakly
reversible so a wrong step costs a step, not the programme. Chapter 9 prices
the decision, and chapter 10 turns this into a concrete worksheet.

<!-- pack-nav -->
---
**Previous:** [← 6. The benefits](06-benefits.md) · **Next:** [8. OSCAL and AI security →](08-ai-security.md)
<!-- /pack-nav -->
