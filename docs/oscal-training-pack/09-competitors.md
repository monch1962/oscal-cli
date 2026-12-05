# 9. Competing products

**Hat: all (a comparative assessment).**

"Competing products" needs a frame before a list. OSCAL is a data format and
a standard; it does not sit in the same product category as a GRC suite. So
this chapter compares OSCAL against the things an architect actually has as
alternatives: the legacy SCAP stack it grew out of, complementary
compliance-as-code tooling, proprietary GRC platforms, and the unadorned
spreadsheet-and-Word baseline that most organisations live in. Each is
scored against OSCAL on the dimensions that decide real choices, and the
verdicts are honest about where the "competitor" wins.

## 9.1 The comparison frame

Before the table, agree on the criteria, because they are the argument. An
architect choosing a compliance data approach cares about, at minimum:

- **Machine readability.** Can a tool walk the data reliably?
- **Linkage.** Can a change be traced from control to system to evidence?
- **Openness and portability.** Are you locked in, or can you leave?
- **Cost of standing up.** Effort to adopt and maintain.
- **Regulator acceptance.** Will the regime accept the artefacts?
- **Tooling maturity.** Is there ecosystem support where you are?
- **Future-proofing.** Will it survive a framework or version churn?

OSCAL scores high on the first three and low on the last three in most
contexts; the competitors each invert some of that. That is the honest map.

## 9.2 The alternatives, named

What the alternatives actually are, without straw-manning:

1. **The legacy SCAP stack (XCCDF, OVAL, OpenSCAP) + the old compliance tooling.**
   The US government's earlier security-content automation effort. It checks
   for the presence of common vulnerabilities and secure configurations, and
   outputs results in a machine format. It is complementary to OSCAL by its
   own design: SCAP checks systems, OSCAL models control information; the
   gap SCAP never closed was mapping automated results to the actual
   compliance documentation, which was always a human re-entry into static
   documents `[verified]`.
2. **Compliance-as-code and control-management tooling.** OpenControl
   (compliance as code focused on FedRAMP/800-53 definition), Trestle /
   oscal-compass (OSCAL object management, validation, Git-friendly
   fragmenting, XCCDF/Tanium-to-results transforms), C2P (compliance to
   policy bridging), and assessment engines like InSpec/cnspec-style
   tooling. These are mostly OSCAL-aligned rather than competitors; they
   consume OSCAL. The "competition" is only over which format they work on.
3. **Proprietary GRC platforms.** ServiceNow IRM/GRC, Archer, MetricStream,
   and the modern automation-first suites (Vanta, Drata, Secureframe).
   These are end-to-end products: inventory, evidence, assessments,
   reporting, against their own schema. Some now offer OSCAL import/export,
   meaning they are less a pure competitor and more a hosting choice.
4. **The spreadsheet-and-document baseline.** The current reality:
   Word SSPs, Excel control registers, SharePoint evidence. Not a product,
   but the default alternative, and the benchmark every "is it worth it"
   question is really about.

## 9.3 The scorecard

A 1-5 scale per dimension, where 5 is best for the architect's goals. This is
an architect-facing judgement, marked `[view]`, not a vendor benchmark.

| Dimension | OSCAL | SCAP stack | GRC platform | Spreadsheet/doc |
|---|---|---|---|---|
| Machine readability | 5 | 4 | 3 (proprietary schema) | 1 |
| Linkage / traceability | 5 | 2 | 4 (in-platform) | 1 |
| Openness / portability | 5 | 3 | 1 (lock-in) | 5 (you own the files) |
| Cost of standing up | 2 (tooling gap) | 4 | 1 (expensive, heavy) | 5 (trivial to start) |
| Regulator acceptance | 2-3 `[view]` | 2 | 3-4 (vendor attestation) | 4-5 (everyone accepts) |
| Tooling maturity | 3 (fragmented) | 3 (legacy, shrinking) | 4 (you pay for it) | 5 (universal) |
| Future-proofing | 4-5 (v2 risk) | 1 (legacy) | 3 (vendor roadmap) | 1 (rots, manual) |

The pattern is not subtle: **OSCAL wins everything that is structural and
portable, and loses everything that is tooling and acceptance.** GRC wins on
regulator acceptance and tooling because you are paying for those. The
spreadsheet wins on standing-up ease and universal acceptance, and loses
catastrophically on machine readability, linkage, and future-proofing.

## 9.4 OSCAL vs the SCAP stack

This is the most direct inheritance and the fairest "legacy" comparison. The
SCAP stack was the federal attempt to automate security content, and it did
not close the loop: "SCAP systems still required humans to manually enter
information into static documentation", the exact quote from OpenControl's
own FAQ explaining why a complementary approach was needed `[verified]`.
OSCAL's answer to that hole is the linkage property of chapters 3 and 6:
the mapping of results to compliance documentation is the very thing the
models are for.

The honest cons of OSCAL against SCAP: SCAP is battle-tested for system
checking (vulnerability and configuration scans), and OSCAL does not do that
at all: it models the control information, not the scan itself. The
complementary relationship is the right one: SCAP (or modern equivalents)
checks the systems, OSCAL carries the control status and evidence. The
correct architecture is not OSCAL *or* SCAP; it is SCAP-style results feeding
an OSCAL Assessment Result, which is exactly what tooling like Trestle now
automates `[verified]`.

## 9.5 OSCAL vs the compliance-as-code tooling

This comparison mostly dissolves, because the leading compliance-as-code
tooling is OSCAL-consuming rather than OSCAL-competing. Trestle exists to
make OSCAL manageable; C2P bridges OSCAL-style compliance to policy; these
are the tooling layer chapter 5 says you need and chapter 7 says to borrow.
The real competition is only over format loyalty. A team already invested in
a custom YAML or SQL schema for controls may feel OSCAL is an unnecessary
redirection. The counterargument is chapter 6: OSCAL buys the linking that a
bespoke schema does not, and it is the shared standard, so tooling and
content follow it. The genuine losers in this comparison are not OSCAL; they
are the home-grown control schemas that reinvent a poor approximation of it,
without the ecosystem.

## 9.6 OSCAL vs proprietary GRC platforms

This is the closest to a real product head-to-head, and the fairest thing
this chapter does is concede the GRC platform's strong hand on its home
terrain. A mature GRC platform gives you inventory, evidence collection,
workflows, reporting and assessor hand-off out of the box, against your
data, and it is accepted by the regime because the vendor has done the
compliance legwork. On regulator acceptance and tooling maturity, a good GRC
deployment beats a hand-assembled OSCAL stack; the scorecard shows the
scores `[view]`.

But the GRC weakness is exactly OSCAL's strength, and it is structural, not
fixable with a better vendor: **lock-in.** Your posture lives in the
platform's proprietary schema, and leaving means exporting a mess. OSCAL's
answer is twofold: (a) an increasing number of GRC platforms support OSCAL
import/export, meaning OSCAL is becoming the escape hatch and the
interchange, not the enemy; and (b) adopting the OSCAL-shaped spine inside
your estate (even if a GRC platform hosts it) preserves your portability.
The mature read `[view]`: OSCAL and GRC are not really one-or-the-other for
most organisations. The pragmatic architecture is a GRC platform for the
workflow and reporting, with an OSCAL spine as the portable, diffable, linked
data underneath that you could move if you had to. Chapter 10 turns this into
a decision.

## 9.7 OSCAL vs the spreadsheet-and-document baseline

Against the current reality, the comparison is the most honest of all,
because the spreadsheet wins the "why it persists" arguments completely
(standing-up ease, universal acceptance) and loses the "why it fails" ones
just as completely (no linkage, manual re-entry, rot, no diff). The real
question is not whether a spreadsheet is worse than OSCAL; it is whether the
organisation's compliance problem is big enough that the spreadsheet's
failures are already costing more than OSCAL's standing-up cost.

This is the decision threshold, and it is worth stating plainly: **if you
have one system, one framework, no assessor pressure, and the register is a
few dozen controls you keep current, the spreadsheet is the rational
choice** `[view]`. OSCAL's benefits only begin to pay for its costs when the
compliance problem has scale: multiple systems, multiple frameworks in
parallel (the common case for an Australian regulated entity), a moving
baseline, an active assessment cadence. Below that scale, the spreadsheet is
not a competitor to beat; it is the correct answer, and a mature architect
says so out loud.

## 9.8 The synthesis of the competition

The honest competitive verdict, stated flatly:

- **OSCAL does not compete with GRC platforms; it is the portable data layer
  they increasingly host.**
- **It does not compete with SCAP; it is the control-information model that
  SCAP-style results feed.**
- **It does not compete with compliance-as-code tools; those consume it.**
- **Its only true competitor is the status quo: the spreadsheet and the
  Word document. And there it wins on structure and loses on ease of
  starting.**

So the real decision, which chapter 10 formalises, is not "OSCAL or product
X". It is "do I keep my compliance reality as hand-maintained documents, or
do I pay OSCAL's standing-up cost to get the linked, diffable, portable spine
chapter 6 describes". Once that is the framing, the products largely fall
into their roles: GRC hosts the workflow, SCAP-style tools check the systems,
compliance-as-code tools do the OSCAL plumbing, and OSCAL is the data
language underneath all of it.

<!-- pack-nav -->
---
**Previous:** [← 8. OSCAL and AI security](08-ai-security.md) · **Next:** [10. Decision framework →](10-decision.md)
<!-- /pack-nav -->
