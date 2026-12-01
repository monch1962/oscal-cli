# OSCAL for security architects

This pack takes an experienced security architect who has never met OSCAL from
zero to a working mental model, then to a repeatable toolchain, then to an
honest decision about whether to adopt it. It is the driver's manual for the
OSCAL-for-Australia approach implemented in this repo.

Everything is grounded in this repo and runs offline. Build the tool once
(`go build -o bin/oscal-cli ./cmd/oscal-cli`) and every command below is the
real binary against committed fixtures.

---

## What this pack is for

You design how a regulated Australian enterprise will ingest and act on the
ISM as machine-readable data. The audit-driven world of spreadsheets and
against a single spine is a real change. This pack structures that change so
you can critique it rather than be sold on it.

Three hats, used as three reading lenses rather than as a strict sequence:

- **The facts (White hat).** What OSCAL is, what fits, what each model
  carries, what can be expressed now and what cannot.
- **The trade-offs and the decision (Black, Yellow, Green, then a verdict).**
  An honest comparison against the alternatives, the benefits, the creative
  adoption paths, and a `decide` chapter with a narrow choice and a full
  360-degree answer, not just the happy path.
- **A worked example throughout.** A fictional mutual bank (Meridian Mutual),
  an ADI holding PROTECTED data at Essential Eight ML2, answering to ISM +
  CPS 234 + SOCI + PSPF at once. Every sample row is tagged with the AU props
  this toolchain actually reads; every `ism-XXXX` cited exists in the real
  ASD catalogue. The mapping is illustrative, never regulator-verified.

## Reading path

1. **01 — Why OSCAL for Australian banks** (framing).
2. **02 — The facts** (what OSCAL is; the five models; the idioms).
3. **03 — Data formats** (OSCAL is plain JSON; what a shared model buys).
4. **04 — Reference architecture** (one spine, N overlays).
5. **05 — Adoption paths** (three paths, one decision).
6. **06 — A worked example** (Meridian Mutual's inventory).
7. **07 — AI in OSCAL** (the AI RMF, agentic gaps).
8. **08 — Benefits** (the payoff, made mechanism-level).
9. **09 — Pitfalls and quotas** (what bites a real adopter).
10. **10 — Decision** (a narrow choice; a full answer).

Each chapter has a **Job** section — what an architect should be able to
decide or do afterwards — and every diagram is mermaid so it renders on GitHub.

## Two design rules for reading this

- Leads with a believable worked example, not the abstraction.
- Never asserts satisfaction. OSCAL describes; people assess.