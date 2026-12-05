# The Australian compliance spine

*External-facing narrative. Plain voice, no jargon.*

## The problem

An Australian organisation doing government or critical-infrastructure work does
not answer to one rulebook. There is the ISM. There is the Essential Eight. If you
are a bank or an insurer, there is APRA CPS 234 and CPS 230. If you are in energy,
water, freight or health, there is the SOCI Act and its CIRMP. If you touch
Commonwealth data, the PSPF sits on top of it all.

Today that means the same control gets implemented once and then evidence for it is
collected, documented and re-keyed separately into each framework's tools. And when
the ISM changes every quarter, someone reads the PDF again.

## The one-catalogue answer

What if there were one machine-readable list of controls — the ISM — and every
framework was just a *view over that same list*?

That is what OSCAL makes possible. ASD already publishes the ISM as an OSCAL
catalogue, with a profile for every classification and every Essential Eight
maturity level. Choose the profile for a PROTECTED workload and you have the exact
control set, ready to load into your GRC tooling.

From there, APRA CPS 234 and SOCI CIRMP are not new spreadsheets. They are rules on
top of the same controls. One ISM control can satisfy an APRA obligation and a SOCI
CIRMP obligation at once, and a single report shows that. When the ISM updates
quarterly, it is a diff, not a re-read.

## Why this matters now

- The regulator ships the catalogue in OSCAL. Adopting it costs nothing and carries
  no licence risk.
- Baseline selection stops being manual. The PROTECTED profile *is* the baseline.
- Cross-framework traceability becomes computed. One implementation, evidenced for
  several frameworks.
- The quarterly ISM is tracked as a change-set, not as pages.

## What it does not claim

This is not a tool that automates your audit. OSCAL keeps the control baseline
machine-readable and current; it does not run your controls, prove their
effectiveness, or replace the IRAP authorising officer's judgement. It makes the
inputs reliable. A person still makes the call.

## The ask

Bring this to you ISM control owners and your security architects. Run a PROTECTED
workload's control set through it. Ask two questions: *which single control can I
evidence once and satisfy several frameworks?* and *what changed in the ISM since my
last assessment?* Those two answers are what the spine is for.

<!-- pack-nav -->
---
**Previous:** [← ADR: OSCAL as the Australian compliance backbone](03-architecture-decision-record.md) · **Next:** [Questions for the architect review →](05-architect-questions.md)
<!-- /pack-nav -->
