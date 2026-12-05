# 5. The honest trade-offs

**Hat: Black (caution, risk, critical judgement).**

OSCAL has real costs, and anyone who does not state them plainly is selling
something. This chapter is the devil's advocate, and it is deliberately
generous: it makes the case for not adopting OSCAL as well as it can be
made, because the decision framework in chapter 10 is only trustworthy if the
costs are fully on the table. Every charge is examined against the facts
gathered in chapter 2.

## 5.1 The charge sheet

Start with the charges, then test each one:

1. Adopting OSCAL changes nothing by itself, because the format ships no tool.
2. The flexibility that makes it powerful creates ambiguity.
3. It is genuinely complex, and the learning curve is real.
4. Tooling today is uneven, and the gaps are exactly where the payoff is.
5. Adoption in practice lags badly; the FedRAMP 2025 evidence is the proof.
6. OSCAL v2 will churn the models you build against today.

Each of these is true in its own way. The work of this chapter is to say
exactly how true, and where each stops being true.

## 5.2 "A language is not a tool" — the cost most people actually pay

This is the deepest charge and the one most often left unspoken. Adopting
OSCAL does not, of itself, automate anything. As the NIST page puts it, the
formats ship no automation capabilities of their own `[verified]`. So the
organisation that "adopts OSCAL" by converting a few documents and then
stopping has spent real money and gained nothing.

The honest framing: OSCAL is a **foundation** with a positive and a negative
side. Positive: any tool you build or buy on top of it (authoring, validation,
diffing, mapping) works against a stable, shared model. Negative: until you
build or buy that tooling, the foundation supports nothing. The cost is not
the format; the cost is the missing tooling layer, and whether you pay it
depends entirely on whether the automation is worth it to you.

This is why the pack keeps repeating the boundary. A compliance lead who
expects OSCAL to save time on its own will be disappointed, because time is
saved by tools that consume OSCAL, and those tools are what you must stand
up. The "OSCAL saves time" claim in vendor marketing is, viewed coldly, the
marketing of the ecosystem, not the format `[view]`.

## 5.3 "Flexibility creates ambiguity"

OSCAL is deliberately extensible: props, parts, and overlays let two
organisations represent the same thing differently. That is a genuine
benefit (chapter 6 leans on it), but it is also a genuine cost. Two OSCAL
SSPs from two teams can use different prop names, different part vocabularies,
different levels of granularity, and still both be schema-valid. To a tool,
their content is not interoperable in the way "it is both OSCAL" implies.

The real cost is this: **OSCAL buys interoperability at the model level, not
at the vocabulary level.** To interoperate at the vocabulary level, you must
adopt shared naming conventions, and those are a governance artefact you own,
not a property of the standard. FedRAMP's own community feedback names this
directly: "highly flexible creates ambiguity" is one of the listed downsides
`[verified]`. The mitigation is discipline, documented in chapter 7: standardise
your prop and part vocabulary up front, and treat it as versioned policy.

## 5.4 "It is genuinely complex"

Complexity is real. A Catalog nests groups inside groups; a Profile can alter
controls; an SSP has five interlocking subsystems; the assessment layer has
its own shared syntax. The OSCAL team does not dispute that the standard is
demanding, and the community feedback explicitly lists "too complex" among
the cons along with "very difficult to adopt" `[verified]`.

But be precise about what is complex:

- **Reading** an OSCAL document is not that hard: chapter 3 covers the whole
  of the reading skill. The spine (metadata, root, groups, controls, parts,
  props) is learnable in a day.
- **Authoring valid, well-governed content** is harder, because it is not
  just syntax; it is the discipline of consistent vocabulary and linking.
- **Tooling against the full model surface** is genuinely complex, because
  the models are broad. If you are writing your own validator or mapper, the
  complexity is real and must be budgeted.

The distinction matters for the cost answer: a team that merely needs to
*consume and emit* OSCAL pays the reading price, which is low. A team that
must *build the tooling layer* pays the full price, which is high. Most
adoption horror stories are horror stories because someone conflated the
two. This pack's own project built a small, honest slice of the tooling, and
the experience is that the tooling cost is real but bounded if you stay to
the verbs that matter (author, validate, diff, map, ssp, legacy-extract).

## 5.5 "Tooling is uneven, and the gaps are where the payoff is"

The tooling landscape is genuinely patchy. On one hand there is a real
ecosystem: Trestle (from IBM, now the oscal-compass project) provides
OSCAL object-management, validation, Git-friendly fragmenting, and
assessment-results transformation from results formats like XCCDF and
Tanium; the OSCAL project ships converters and a REST OpenAPI specification;
and there are foundation and vendor tools `[verified]`. On the other, the 
gaps are exactly where the value is supposed to be: there is no universal,
boring "turn on OSCAL and it saves time" product, and FedRAMP is explicit
that it will not build that tooling and industry must provide it `[view]`
`[verified]`.

The way to read this is not "no tooling exists". That is untrue; what is true is "the
tooling is fragmented and domain-specific, and you will likely assemble
several tools plus some in-house glue." For an Australian context, the vendor
tooling specifically for the ISM is thinner than for NIST 800-53, because
the ISM's OSCAL adoption is younger `[view]`. So the tooling gap cost is
highest where an Australian architect feels it most. This is a real, tactical
cost, and chapter 7 and 8 give it airtime.

## 5.6 The FedRAMP evidence — the uncomfortable number

The charge that carries the most visceral weight: adoption is genuinely
lagging. In 2025 FedRAMP processed more than one hundred Rev5 authorizations
without a single OSCAL submission, and no formal participant in the FedRAMP
20x Phase 1 pilot used OSCAL for their structured machine-readable materials
`[verified]`. For a standard that has existed for years and is widely called
"the future of fed compliance", that is a striking gap.

Treat this number as evidence about effort, not about merit, and the chapter
will be honest about both readings:

- **The pessimistic reading** is that even the programme that co-created
  OSCAL has seen almost no adoption of it by the companies it regulates.
  which suggests the cost of converting outweighs the perceived benefit for
  the people paying to convert. That is a real signal about the effort
  profile and the weak tooling.
- **The neutral reading** is that FedRAMP specifically said it will not build
  the tooling, has partnered with industry groups (the OSCAL Foundation) to
  lower the barrier `[verified]`, and is moving deliberately. Adoption of any
  format-based standard follows the tooling, and the tooling is only now
  maturing.
- **The charge stands, regardless of reading:** OSCAL adoption in the 
  strongest possible use case has been far slower than the hype. Any internal
  business case you write should be built on the realistic effort this implies,
  not on an assumed smooth glide-path. This is the single most honest fact in
  this chapter, and chapter 10 forces the decision framework to absorb it.

## 5.7 "OSCAL v2 will churn your models"

There is an inherent forward cost. OSCAL v1.2.x is current, but OSCAL v2 is
under development as a series of milestone releases, to be delivered in
parallel with continued v1 support `[verified]`. NIST is explicit that
syntax changes will only happen for compelling reasons and that content will
be broadly forward-compatible `[verified]`; but v2 is a *major version*, and
major versions by definition carry breaking change.

The charge for an architect: if you build your tooling and your document
corpus on v1.2 today, you will eventually face a v2 migration, and the cost
of that migration is currently unknowable. The mitigation is to keep v1 and
v2 coexistence in mind when you design your data layer, adopt the migration-
minded posture of chapter 7, and not over-invest in hand-written schema
tooling that will need rework. The honest headline: OSCAL adoption has a
version-churn tax, and you should price it into the decision.

## 5.8 What is NOT a real cost (the refutations)

To keep the case honest, name the things that look like costs but are not:

- **"It's another framework to learn" is largely a mis-frame.** OSCAL
  serialises the frameworks you already know. The reading cost is the schema
  shape, not new security doctrine (chapter 4 nerves this). A day's reading
  retires most of this charge.
- **"It can't be secure because it's more data" is false.** OSCAL is control
  metadata, not secrets or signals; carefully handled, it does not expand
  your attack surface beyond any structured data you already keep. The
  relevant risk is data-integrity and change-control (uuid/version), which
  the standard's own rules already handle.
- **"JSON/XML/YAML is a compatibility mess" is partly false.** The three
  formats express one information model and convert losslessly; this
  chapter's own section 2.6 shows the conversion is a feature, not a cost.
  The real friction is vocabulary drift (5.3), which is a governance cost,
  not a format cost.

## 5.9 The net of the Black hat

The true cost profile of OSCAL, stated without bluster, is threefold:

1. **A one-time standing-up cost.** Authoring discipline, vocabulary
   standardisation, and (often) gluing together several tools plus in-house
   glue. This is bounded if you limit your verb set.
2. **A tooling-gap cost** specific to your jurisdiction: highest for the
   ISM, lower for 800-53, and to be priced, not hand-waved.
3. **A forward-cost.** v2 churn, to be designed for.

And sitting under all three is the hard truth from section 5.6: you are
adopting a foundation in a market where even its home programme shows
widespread non-adoption. That is not a reason not to adopt it, any more than
being an early standard adopter usually is. It is a reason to be clear that
the payoff is strategic and structural: it is the alignment of your control
data, rather than an immediate automation windfall. The Yellow hat in
chapter 6 shows the exact shape of that payoff, and chapter 10 weighs the two
against each other.

<!-- pack-nav -->
---
**Previous:** [← 4. What security architects feel](04-perception.md) · **Next:** [6. The benefits →](06-benefits.md)
<!-- /pack-nav -->
