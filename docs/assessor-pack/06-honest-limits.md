# Ch. 6 — What feels wrong, and the honest limits

**Hats: Red (feelings) then Black (trade-offs).**

Before the benefits in the next chapter, let this chapter name what an
experienced assessor actually feels on first contact with OSCAL, and then the
genuine limits — separated from mere discomfort with the new medium. Being
honest about limits up front is what makes the benefits defensible.

## Red: the gut reactions an assessor has first

Five reactions surface within minutes of seeing the pipeline. They are
normal, they are nearly all wrong *about the medium*, and naming them stops
them from silently steering you:

- **"So I'm supposed to trust a machine to assess for me?"** That is the
  single most common fear, and the one with the least basis. Nothing here
  assesses. The machine records and renders; you judge. Chapter 4's whole
  point is that your Excel cells are filled by *you*.
- **"My findings are being turned into someone else's JSON I can't control."**
  The inverse of the real situation: you *never* write or control JSON; the
  conversion is deterministic and the output is yours to read. You control
  the inputs (the workbook), which is more direct than controlling a prose
  memo.
- **"This is GRC-vendor lock-in wearing a NIST coat."** OSCAL is a published
  NIST format, not a vendor. The whole structure is plain JSON you can open
  in any editor. The "lock" that exists is that once teams adopt the format,
  switching *tooling* is cheap because the data is portable — the opposite of
  vendor lock.
- **"It will double my paperwork."** It does not remove the report you must
  produce, but the generation in chapter 5 means the report is *derived* from
  your data, not re-typed from it. The paperwork you touch shrinks; the data
  you fill is the same volume.
- **"Another quarterly format churn to learn."** OSCAL is a file format with
  stable schemas, not a quarterly UI refresh. Once you can read the root keys
  from chapter 1, the format does not keep moving underneath you.

The pattern in each: the fear is about *control being taken away*, and the
reality is that OSCAL returns more control, differently exercised. That is
what the guts are reacting to, and it is a reaction to the idea of the thing,
not the thing.

The trap that sits beneath all five reactions is one diagram's worth of truth:
**validation proves shape, not substance**, and it is the findable limit of
everything OSCAL touches.

```mermaid
flowchart LR
    JSON["a payload<br/>(catalog / SSP /<br/>AR)"] --> V["oscal- cli<br/>validate"]
    V -- "structure OK" --> WELL["well- formed,<br/>conformant"]
    WELL --> STILL["still just a<br/>CLAIM<br/>about reality"]
    STILL --> TEST["your<br/>assessment:<br/>the only thing<br/>that verifies it"]
    style WELL fill:#fb8,stroke:#c44
    style TEST fill:#afc,stroke:#0a0
```

A conformant claim is still a claim. Every OSCAL document is a statement made
by somebody (chapter 2); validation confirms the statement is *well-shaped*,
never that it is *true*. That is the honest limit hard-coded into the format,
and it is the reason an assessor still matters.

## Black: the honest limits

With the feelings named, here are the real costs and caveats. These are
genuine, and an assessor should carry them into any engagement.

- **OSCAL is a structure, not a guarantee of truth.** A conformant
  `system-security-plan` or a well-formed `assessment-results` document says
  nothing about whether the controls are actually effective. `validate` proves
  shape, never substance. The dangerous failure mode is *assuming* that data
  that validates is data that holds up. It is not: every payload is a claim
  about reality, and claims are what you test.
- **The data is only as good as the people who populated it.** The SSP is the
  system owner's self-statement; the component register is the governing
  team's record; your assessment-results are yours. OSCAL exposes and links
  these, but it does not make any of them true. A misleading SSP is not
  detected by the format — only by you.
- **Cell protection is a convention, not cryptography.** The Excel template's
  locked cells stop accidental structural damage in Excel; a determined editor
  can bypass them, and non-Excel readers may ignore them entirely. The
  ingester fails closed on an unrecognised structure, but you should not
  mistake the workbook protection for a tamper seal. It is a shape guard, not
  a signature.
- **Determinism cuts both ways.** Re-ingesting an unchanged workbook gives
  identical bytes — good for diffing. But it also means two different assessors
  filling the same scaffold in the same way produce *different* uuids, which
  is fine; and it means the diff is only meaningful between results that used
  the same control set and status vocabulary. A baseline change between
  assessments makes the diff harder, not automatic.
- **The toolchain does not cover every format.** PDF/text legacy extraction is
  per-use-case and lower confidence than a columnar spreadsheet; DOCX and
  Confluence connectors are per-client work, not shipped. If a client's
  material is messy legacy documents, do not expect OSCAL to have already
  structured it — that extraction step has real, inspection-worthy
  assumptions in it.
- **Standing it up is the real cost, not the format.** Teams have to *write*
  the SSP and the component register and keep them current. OSCAL makes that
  a build-and-diff discipline rather than a filing chore, but it still
  requires someone to govern the data. OSCAL is not free of process; it makes
  the process visible and actionable.

## The refutation read, so this does not read as doom

- The "control taken away" fears are about the medium and are largely false
  (Red section).
- The genuine limits — data only as good as its authors, protection is not
  cryptography, legacy extraction per-use-case, standing-up cost — are true
  of *any* assessment process. OSCAL does not introduce them; it surfaces
  them and gives you a machine handle on them (source on every row, a
  deterministic diff, an honest note in the AR).
- What is NOT a real cost: writing JSON by hand (you never do), learning to
  program (you do not need to), and a quarterly format churn (the schemas are
  stable). None of those are things you pay.

## What you actually remember from this chapter

1. **The gut fears are about control** — and OSCAL returns control, differently.
2. **Validation proves shape, not truth** — every payload is a claim you test.
3. **Protection is a shape guard, not a tamper seal.**
4. **The data is only as good as its authors** — SSP included.
5. **Actual limits (legacy extraction, standing-up cost) exist but are the
   same costs the old medium had** — OSCAL just makes them visible.

<!-- pack-nav -->
---
**Previous:** [← Ch. 5 — Artefact generation: one set of JSONs, many tellings](05-artefact-generation.md) · **Next:** [Ch. 7 — What this buys you →](07-benefits.md)
<!-- /pack-nav -->
