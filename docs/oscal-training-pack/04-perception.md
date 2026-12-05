# 4. What security architects feel

**Hat: Red (emotions, intuition, gut feelings).**

Before the balance sheet, the gut. This chapter names the emotional reactions
experienced architects have on first contact with OSCAL, without justifying
or dismissing them. The point of wearing the Red hat is to bring the feelings
into the open so they stop steering you silently. If a reaction here echoes
your own, that is the method working, not a diagnosis.

## 4.1 Why emotions belong in a technical discussion

You may be tempted to skip this chapter as soft. It is not. In every adoption
of a platform standard, the technical merits are rarely what determine the
outcome; what determines the outcome is how the people who must live with it
feel about it. A CISO who senses OSCAL is a vanity project will block it at
the capex gate. A team that feels OSCAL is a threat to their tooling will
sabotage it softly. An architect who feels OSCAL is inevitable will absorb
its costs without complaint. So the emotional map is a risk register in its
own right, and this chapter draws it.

## 4.2 The first-contact reactions

Put a group of experienced architects in a room, show them an OSCAL Catalog
and SSP for the first time, and the room usually splits into a small handful
of gut responses. Here they are, named.

**"This is another compliance framework I have to learn."** The most common,
and the most corrosive. It is almost always wrong on the frame and right on
the effort. OSCAL is not a framework of good practices; it is a serialisation
of the frameworks you already know. But the gut does not doctor nuance. The
feeling is "more overhead", and it is the loudest reason adoption stalls.

**"Great, yet another XML."** A veteran who lived through XCCDF, OVAL and a
decade of security-content XML feels the familiar twitch: a standard that
promises interoperability and delivers a schema to maintain. The emotion is
weariness, and it is understandable, because the SCAP stack really did
promise this and really did disappoint (chapter 8 scores that history
honestly).

**"So where's the tool?"** The frustration when you open OSCAL and discover
it is formats, not software. This responds to the false promise — whether
from a vendor's marketing or your own hope — that adopting OSCAL is adopting
automation. The gut insists there must be a product, and there is not, not
from NIST. This is the single biggest emotional driver of the "OSCAL is
disappointing" reaction in chapter 5, and it is worth feeling now, fully, so
it does not masquerade as an objective complaint later.

**"This will not work in my organisation."** The private, often unspoken
feeling that, whatever the merits, the local reality — a GRC product already
installed, a compliance team that lives in spreadsheets, an assessor who
wants Word documents — makes OSCAL a non-starter. Sometimes this is 
defeat, sometimes it is clear-eyed truth about the local tooling gap. The Red
hat's job is to hold the feeling, not adjudicate it here.

**"This may actually be where everything is heading."** A smaller, quieter
group feels the standard's gravity. They have watched NIST content ship in
OSCAL, seen the ISM arrive as JSON, and sensed that a decade of "compliance
as documents" is genuinely ending. This feeling is the seed of the pro-adoption
case, and it is worth honouring as much as the scepticism.

## 4.3 How the feelings map onto distinct stakeholders

The same OSCAL file stirs different people differently. Map them, because
the adoption battle is fought across these seats, not in a single architect.

| Stakeholder | Gut reaction | What drives it |
|---|---|---|
| Security architect | "More overhead / another standard" | Time already stretched, schema churn fatigue |
| CISO | "Is this strategic or a detour?" | Capex risk, no visible tool to justify the ask |
| Compliance/GRC team | "Our product already does this" | Vendor lock-in, sunk cost, comfort with current tooling |
| SOC/threat team | "Irrelevant to detections" | OSCAL is control data, not signals; feels off-mission |
| Assessor | "I still need Word and Excel to do my job" | Deliverable formats fixed by the assessment regime |
| Engineering team | "Give me the schema, fine" | Neutral-to-positive if APIs and diffs are in reach |
| Junior/cloud-native architect | "This is just infrastructure-as-code for compliance" | Feels natural, hopeful |

The emotional chasm is real: the people who do compliance daily (GRC, the
assessor) often feel most threatened, because OSCAL at full adoption changes
their day-to-day artefacts; the people closest to code (SRE, platform,
cloud-native) feel most at home, because OSCAL looks like the code they
already write. An adoption that ignores this split will fail regardless of
the diagrams.

## 4.4 The whiplash between hope and weariness

Sit the optimistic voice next to the weary one and the tension is
uncomfortable. The optimist says: "The ISM arrives as JSON, the AI RMF has an
OSCAL catalog, diffs are minutes." The weary voice answers: "And yet FedRAMP
processed a hundred authorizations last year without a single OSCAL
submission" (a fact this pack verifies in chapter 5). Both statements are
true, and holding both of them without collapsing into cynicism or hype is
exactly the emotional discipline this pack is trying to instil.

The honest feeling to land on is neither "this is inevitable" nor "this is
a dead end". It is closer to: **this is a real, maintained, standards-body
standard that is genuinely useful at specific seams, and genuinely costly to
stand up, and whether it is worth it depends on your seams and your budget.** 
That is a nuanced gut. It does not make headlines, but it is the one that
survives contact with a real deployment.

## 4.5 What the feelings should do to your process

Having named the feelings, use them:

- When you feel "more overhead", translate it into the concrete question
  "what is the actual effort to stand one OSCAL artifact up against my
  current process?" and let chapter 7 answer it with numbers, not vibes.
- When you feel "where's the tool", translate it into "which of my verbs
  (author, validate, diff, map, assess) can I automate with what tooling?"
  Chapter 5 and 7 name the actual tools and the actual gaps.
- When you feel "won't work here", translate it into "what exactly is the
  friction: the GRC import, the assessor's format, the team's skill, or the
  regulator's acceptance?" and list them as risks to mitigate rather than
  reasons to stop.
- When you feel "this is where it's heading", translate it into a reason to
  build the underlying control spine once, now, so you are not re-platforming
  a decade of spreadsheets later.

The method of this chapter, and of the Red hat generally, is not to decide
anything. It is to make sure that when you write the balance sheet in
chapters 5 and 6, the balance sheet is not secretly being written by a
feeling you refused to name.

<!-- pack-nav -->
---
**Previous:** [← 3. The data formats](03-data-formats.md) · **Next:** [5. The honest trade-offs →](05-tradeoffs.md)
<!-- /pack-nav -->
