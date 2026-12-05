# Worked example: Meridian Mutual Bank

The single best way to test the one-spine, N-overlay model is to see it against
a concrete entity. This is that example: Meridian Mutual Bank, a plausible
mid-sized Australian mutual lender that answers to several regulators at once.
The controls below are real ISM controls (verified against the ASD-published
OSCAL catalog in this repo). The overlay mapping is illustrative of the
approach and is not regulator-verified, exactly as the `data/au_mapping.rego`
boundary states.

## The entity and its obligations

Meridian Mutual is an authorised deposit-taking institution (ADI) with:

- **~$4B in deposits**, 400 staff, and core systems hosting customer and
  payment data.
- Data classified up to **PROTECTED** (it holds some government-sector
  accounts and high-sensitivity customer data).
- A stated target of **Essential Eight ML2** across its internet-facing and
  higher-value systems.
- Obligations under **four frameworks at once**:
  - the **ISM** (ASD), because it holds PROTECTED data,
  - **APRA CPS 234** (information security), because it is an ADI,
  - the **SOCI Act / CIRMP** (Home Affairs, cisc), because banking is a SOCI
    sector and Meridian is an asset of national significance,
  - the **PSPF** (protective security), for the government-related data it
    holds under contract.

Two working assumptions shape how this example is written:

- **Meridian has a substantial and growing AI presence.** Fraud-detection
  models sit on its payment flows, a customer-facing assistant handles
  service queries, credit-decisioning models inform lending, and internal
  copilots support staff. The portfolio is expected to grow on a yearly
  cadence.
- **That AI presence is included in Meridian's OSCAL documentation, not
  appended to it.** Each AI workload is a component definition in the same
  spine the rest of this pack builds: a named thing that implements
  controls, carrying its model version and lineage. The ISM's AI controls
  (ism-2072, AI models stored in a non-executable file format; ism-2091,
  resource limits enforced for AI models) sit in the same catalog as every
  other control. Agentic concepts that map to no single ISM control are
  recorded as having no direct anchor rather than forced onto a
  nearest-guess link, and the absence is defensible in an assessment where
  a forced link is not. The walkthrough (`09`) carries these assumptions
  through the boundary, the quarterly diff, and the assessor scaffold.

The compliance problem Meridian faces is precisely the one OSCAL is meant to
solve: its control owners re-key the same requirements into four separate
tracking and reporting exercises, and a single system change re-opens four
reviews.

## The traceability matrix

The machine-readable inventory lives at
[`data/work/meridian-mutual-controls.json`](../../data/work/meridian-mutual-controls.json).
Rendered through the existing overlay policy
(`data/au_mapping.rego`), it shows each ISM control satisfying obligations
under several frameworks at once:

```text
id,title,classification,essential_eight,sector,regulators,mapped_frameworks
ism-0009,Supplementary security controls,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-0043,Incident response plan,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-0141,Service providers report incidents,PROTECTED,,finance,apra,apra-cps234; pspf; soci-cirmp
ism-0718,CISO reports to the board,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-1405,Centralised event logging,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-1507,Privileged access validated,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-1508,Privileged access limited to duties,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-1634,Security controls selected and tailored,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-1784,Incident plan exercised annually,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-1984,Event logs encrypted in transit,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-2000,Board seeks regular cyber briefings,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-2072,AI models stored non-executably,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-2091,Resource limits enforced for AI,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
```

Run it yourself:

```bash
./bin/oscal-cli map \
  --controls data/work/meridian-mutual-controls.json \
  --policy data/au_mapping.rego --format csv
```

## What the matrix is saying

Read the row for `ism-1405` (centralised event logging). Meridian must
implement a central logging facility under the ISM; APRA CPS 234 requires
security event logging for an ADI's information assets; the Essential Eight
ML2 target includes centralised logging as a detection control; SOCI's CIRMP
and the PSPF both expect monitoring and detection evidence. One control, four
obligations, one implementation, one piece of evidence. That is the payoff of
the spine.

## The boundary, kept honest

This example is deliberately scoped and it does not oversell itself:

- **The mapping is illustrative, not certified.** The rows are tagged by an
  analyst using the AU prop namespaces; an APRA or Home Affairs determination
  of CPS 234 or CIRMP "satisfaction" is a regulatory judgement, not a Rego
  rule. The tool makes the mapping visible and versioned; it does not write it.
- **It shows intent, not operational evidence.** `ism-1984` here records that
  Meridian's event logs must be encrypted in transit; it says nothing about
  whether Meridian's actual SIEM-pipeline certificates are valid. An OSCAL SSP
  carries the statement; assessment shows whether it is true.
- **It is a sample, not Meridian's full inventory.** A real ADI has hundreds
  of in-scope ISM controls across its systems; thirteen are shown for legibility.
  The mechanism scales; the table stops at thirteen so a person can read it.
- **The AI assumption is carried, not proved.** Meridian's AI workloads are
  part of the boundary this example assumes; the matrix shows the two AI
  controls (ism-2072, ism-2091) as ordinary rows because they are ordinary
  ISM controls in the same catalog. The walkthrough (`09`) shows where the
  AI components and the no-direct-anchor agentic concepts sit in the OSCAL
  artifacts.

## What it is for

This is the artifact to put in front of security architects. It is the
difference between asking them to reason about an abstract "one catalog, N
overlays" and asking them to look at Meridian Mutual and say whether it is a
sound model for a real bank. If it survives that scrutiny, the approach is
worth building out; if it does not, this example is where the flaw shows up
cheaply.

<!-- pack-nav -->
---
**Previous:** [← Questions for the architect review](05-architect-questions.md) · **Next:** [Who owns the ISM to PSPF/APRA/SOCI cross-walk →](07-crosswalk-ownership.md)
<!-- /pack-nav -->
