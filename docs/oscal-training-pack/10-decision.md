# 10. Decision framework

**Hat: Blue (synthesis).**

This is the chapter that turns the whole pack into a decision you can defend.
It weighs the facts, the benefits, the costs, the adoption path and the
competition into a structured answer to the question "should we adopt OSCAL,
where, and how much", and it gives you a worksheet and a verdict so it is
usable in a meeting rather than only in a reading chair.

## 10.1 The case in one page

Recall the six hats' conclusions, stated as the inputs to this decision:

- **White (facts):** OSCAL is a maintained, standards-body standard, v1.2.x
  current, eight models, three serialisations, substantial regulator-shipped
  content, real adoption friction, and a v2 on the way. (Chapter 2)
- **Red (feeling):** the honest gut is neither "inevitable" nor "dead end"
  but "real, useful at specific seams, costly to stand up, worth it only for
  those seams." (Chapter 4)
- **Black (costs):** no tool by itself, flexibility creates ambiguity,
  genuine complexity, uneven tooling, the FedRAMP non-adoption number, and
  v2 churn. (Chapter 5)
- **Yellow (value):** typed, linked, versioned, portable control data; diff,
  one-spine-many-overlays, component reuse, evidence attached to control.
  (Chapter 6)
- **Green (path):** start small, borrow core and build AU glue, own the
  cross-walk, design for v2, let the ISM cadence drive it. (Chapter 7)
- **Competition:** GRC hosts, SCAP checks, compliance-as-code consumes, the
  spreadsheet is the only true rival, and the threshold is scale. (Chapter 9)

Strip the margin and the single determining variable left is **scale** — how
many systems, how many frameworks in parallel, how demanding an assessment
cadence, how much a moving baseline already costs you.

## 10.2 The decision matrix

Answer these six questions honestly. Each maps to a hat's evidence so you are
not improvising.

| # | Question | If yes (score 2) | If maybe (score 1) | If no (score 0) |
|---|---|---|---|---|
| 1 | Do you operate more than a handful of systems with distinct control postures? | Estate is multi-system | A few systems | One system |
| 2 | Do you answer to more than one security framework at once (e.g. ISM + APRA + SOCI + EE)? | Yes, 3+ in parallel | Two | One |
| 3 | Does your baseline move on a cadence you currently track by hand (e.g. quarterly ISM)? | Yes, and it is painful | Occasionally | No, static |
| 4 | Do you need evidence attached to controls that survives a change (assessor / continuous monitoring)? | Yes, frequent | Some | No |
| 5 | Would you value leaving a GRC vendor, or not being locked to one? | Strongly | Aware | No |
| 6 | Do you have an engineering / platform resource to run a small toolchain (not a big one)? | Yes | Shared | No |

**Scoring:** 9-12 points, OSCAL is a clear yes at the scale of steps 1-3 of
the chapter 7 path. 5-8, adopt only where a specific seam (AI governance,
multi-framework cross-walk, moving baseline) justifies it, and prove it with
a single bounded pilot first. 0-4, do not adopt now; keep the spreadsheet,
and revisit when the scale changes. Every answer is `[view]` by nature, but
the criteria are not arbitrary — they are the scale variable that chapter 9
isolated as the deciding factor.

## 10.3 If the answer is yes: a defensible plan

A "yes" or "yes at a seam" does not mean convert everything. It means run the
chapter 7 staircase, in this shape, with explicit exit criteria so it is
reversible:

1. **Bound one system and one baseline.** Pick the system where a moving
   baseline or a cross-framework answer hurts most today.
2. **Stand up the borrow stack.** Fetch the real catalog, apply the baseline,
   validate, and diff two releases. Prove "what changed" in minutes. Exit:
   you can diff a release and name the affected controls.
3. **Produce one real SSP.** One system, against the resolved profile, valid
   and conformant. Exit: a validated SSP that reflects the real system.
4. **Own the cross-walk.** Name the owner, put the map in a versioned
   analyst file, gate the quarterly ISM diff on a review. This is the work
   item that never stops (chapter 7.4).
5. **Only then widen.** Expand boundaries and systems one at a time, letting
   each step's diff and mapping value justify the next. Do not expand on
   momentum.

Or the AU-sharpened version of the same steps: step 1 chooses an ISM
baseline because the ISM is native OSCAL, and the borrow stack is the fetch
and diff and apply and validate verbs against the ISM resolved profile.

```mermaid
flowchart LR
    B["Bound one<br/>system +<br/>baseline"] --> D["Stand up<br/>borrow stack<br/>(fetch, apply,<br/>validate,<br/>diff)"]
    D --> S["Produce one<br/>real SSP"]
    S --> X["Own the cross-<br/>walk<br/>(named owner)"]
    X --> W["Widen one<br/>system at a<br/>time"]
    style S fill:#afc,stroke:#0a0
    style X fill:#ffd,stroke:#aa0
```

## 10.4 If the answer is no

"No" is a legitimate conclusion and this chapter defends it. If you answer
0-4, the sensible action is not to leave OSCAL unexamined but to: keep your
current documents, sample one OSCAL catalog's structure (an afternoon) so you
recognise it when vendor content or a regulator arrives in that shape, and set
a trigger to revisit: a new system, a second framework on the register, a
regulator asking for machine-readable evidence, or an AI obligation from
chapter 8 landing. Every one of those is a change of scale that flips the box.
Do not schedule a review; the triggers are events you will feel.

## 10.5 The seam that justifies a pilot quickly: AI security

The pack's own strongest recommendation for a first pilot `[view]` is the AI
governance seam of chapter 8, because it offers the best ratio of benefit to
cash. The AI RMF ships in OSCAL `[verified]`, an AI system is naturally a
component definition (chapter 8.3), and the cross-walk to ISM AI controls
(chapter 8.5) is the kind of thing OSCAL makes maintainable. A pilot that
models one AI workload as a component, selects an AI RMF subset, and maps it
to the ISM AI controls, is small, produces a visible diffable artefact, and
answers a question (how do AI and existing ISM obligations relate) that the
organisation has no good current answer to. If a pilot is where you start,
start there.

## 10.6 The verdict, and what could make it wrong

The pack's own conclusion, stated plainly: **OSCAL is worth adopting where
the scale variable is high — multiple systems, multiple frameworks in
parallel, a moving baseline, active assessment — and not worth it where that
scale is absent.** The mechanism that earns it (typed, linked, versioned,
portable control data) is genuinely delivered by the standard; the costs
(tooling gap, vocabulary discipline, v2 churn) are real but bounded and,
with the chapter 7 staircase, reversible. It does not replace your GRC
platform or your scanner; it is the data language underneath them.

Per the synthesis-falsification rule this pack applies to its own
recommendations, name what would make this conclusion wrong: **(1)** if the
ISM and the key frameworks were to abandon OSCAL adoption or the tooling
ecosystem were to stall so badly that the standing-up cost never comes down,
the "adopt at scale" answer erodes toward "it stays a niche"; **(2)** if OSCAL
v2 were to break the linking model in a way that made the ecosystem
fragmented again, the future-proofing score drops; and **(3)** if a GRC
platform you already own delivers an OSCAL spine transparently enough that
you get the linkage without the adoption cost, then "build the spine" becomes
"let the platform do it". Any of these should be re-examined at the cadence
you already run (quarterly, with the ISM diff). That is the honest closing
position: a defensible yes-at-scale now, held lightly enough to re-test when
the evidence moves.

<!-- pack-nav -->
---
**Previous:** [← 9. Competing products](09-competitors.md) · **Next:** [Appendix: Glossary and sources →](appendix-glossary.md)
<!-- /pack-nav -->
