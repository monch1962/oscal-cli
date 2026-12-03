# OSCAL-cli talk track: Meridian Mutual

This is the spoken companion to the [walkthrough](README.md). The walkthrough
is a reference you can run from a chair. This is the script you present from a
stage, timed, with the honest-failure beat and the determinism gate as the
climax.

Two lengths, one story:

- **Specialist track (12 min + questions).** A technical room that already
  knows OSCAL or IRAP. More of the verb surface, the fail-closed guard on
  purpose, and the byte-determinism as the closing case for why assessment
  results travel safely beside a project.
- **General track (5 min).** A security or conference room that mostly does
  not know OSCAL. Same spine, less surface, the authorising officer's decision
  as the frame, one punchline.

Everything below is spoken around the *real* terminal. Commands run against
the committed fixtures; output is whatever `oscal-cli` prints. Nothing is
staged or pre-filmed, because the one thing this demo has that a video does
not is that it can fail and recover in front of you.

## Ground rules before you start

- Build once, then never re-run the fetch verb. `go build -o bin/oscal-cli
  ./cmd/oscal-cli` then run `bash demo/scripts/run-demo.sh` once to confirm
  exit 0 and `reproduce->commit: OK` on both samples. After that, every command
  below is offline and deterministic.
- Work from the repo root. `export PATH="$PWD/bin:$PATH"` so commands read
  `oscal-cli` and the paths resolve.
- Every command that matters for timing is marked. Nothing in TALK.md touches
  the network except the `fetch` box, which you do not run on stage.
- If a sentence reads mechanical when you say it aloud, drop it. The script is
  an outline with substance, not a teleprompter.

---

## Specialist track (12 minutes)

### Act 1 — One catalogue is the spine (0:00–2:00)

Open with the claim, not the tool. The whole argument fits in one sentence:
every framework Meridian answers to is an overlay on a single ISM catalogue.

> Meridian Mutual is a mutual bank holding PROTECTED data. It answers to ASD,
> APRA, SOCI and the PSPF at once. The common way to do that is four registers
> that drift apart. I am going to show you one catalogue and a toolchain that
> maps every obligation onto it, so a single ISM control carries the load.

```bash
oscal-cli validate --file demo/docs/ism.catalog.oscal.json
```

Expect `ok: ... is a conformant catalog document`.

### Act 2 — A baseline, not a guess (2:00–4:30)

The catalogue is the source of truth. Selection is a verb, not a spreadsheet.

```bash
oscal-cli apply --catalog demo/docs/ism.catalog.oscal.json \
  --classification PROTECTED --essential-eight ML2 --format text
```

The output is six controls. Point at that: of thirteen in the catalogue, six
apply at PROTECTED / ML2. That number came out of the tool, unchanged.

Then the delta, to show the baseline is not static:

```bash
oscal-cli diff --old demo/docs/ism.catalog-old.oscal.json \
  --new demo/docs/ism.catalog.oscal.json --format text
```

> `added: 1, removed: 0, changed: 1`. A new AI control arrived, `ism-2091`,
> and the wording of `ism-0043` moved. The catalogue describes the change in
> the rules. It does not yet say anything about Meridian.

### Act 3 — Every framework as rules over one catalogue (4:30–6:30)

This is the architectural idea, live:

```bash
oscal-cli map --controls demo/data/meridian-controls.json \
  --policy demo/data/au_mapping.rego --format text
```

> Four obligations on one spine. `ism-0009` maps to APRA CPS 234, the
> Essential Eight, the PSPF and SOCI at once. One control satisfies several
> frameworks because the framework is an overlay expressed as a rule, not a
> second catalogue.

Do not read the whole table. Read two rows and close the act.

### Act 4 — The boundary is described, and the instance is assessed (6:30–9:00)

Emit the SSP, then show what happens next:

```bash
oscal-cli ssp --controls demo/data/meridian-controls.json --system meridian \
  --title "Meridian Mutual System Security Plan" --version 1 \
  --profile "./demo/docs/ism.catalog.oscal.json" --format json \
  > demo/output/meridian.ssp.oscal.json
```

> A described boundary. Nothing asserts a control is satisfied.

```bash
oscal-cli assess --component-def demo/docs/kubernetes-hardening.component-definition.json \
  --format text
```

> Four hardening controls harvested from the component definition, with the
> domain they belong to. The human fills the judgement against the live
> system. No tool in this room does that for you.

### Act 5 — The honest-failure beat (9:00–10:30)

Deliberate, and say what you are about to do before you do it:

> This one is supposed to fail. I am going to point the findings verb at a
> catalogue that does not own the control IDs in the workbook. A lazier tool
> would silently carry the row through. This one refuses.

```bash
oscal-cli findings --catalog testdata/ism-catalog.json \
  --system meridian --input demo/data/meridian-irap-filled.xlsx --format json
```

Expect `error: ar: finding references unknown control "ism-0009"`.

> That message is the product. The tool fails closed on a control ID it cannot
> back with a catalogue. If the fixture cannot vouch for a finding, the
> finding does not get made.

Do not belabour it. The failure is the message, then move on.

### Act 6 — Assessment results land beside the assessed project (10:30–12:00)

Now the owning catalogue:

```bash
oscal-cli findings --catalog demo/docs/ism.catalog.oscal.json \
  --system meridian --input demo/data/meridian-irap-filled.xlsx \
  --format json > demo/output/meridian.assessment-results.oscal.json
```

Then the honesty note inside the document counts for the point, not the
schema:

> The assessment-results document opens with the assessor's recorded statuses
> and a note that travels inside it: "records the assessor's recorded view of
> each control; it does not assert implementation or certification." That note
> can never be separated from the document, so wherever the AR lands it cannot
> be mistaken for a certification.

Close on determinism, as hard a claim as the demo makes:

> Everything you just saw is deterministic. Run the script again and the
> committed samples reproduce byte-for-byte. That is what makes it safe to
> commit the results beside the assessed project and diff them against next
> quarter's re-run.

```bash
bash demo/scripts/run-demo.sh 2>/dev/null | grep "reproduce->commit"
```

Expect `... reproduce->commit: OK` twice.

Final line, plain:

> One catalogue. Every obligation mapped onto it. Assessment results that sit
> with the project and diff cleanly. And a tool that fails loudly before it
> lets a finding through it cannot back. That is the whole argument.

---

## General track (5 minutes)

Cut to four acts. The spine is the same; the verbs stay grounded; the frame is
the authorising officer's decision, not the architecture.

### 1 — The decision (0:00–1:00)

> A mutual bank holds PROTECTED data. It must answer to four regulators, and an
> authorising officer has to sign something that says the controls on that
> data are in place. I want to show you the one catalogue that makes that
> possible, and why you would trust the output.

### 2 — One catalogue, four obligations (1:00–2:30)

```bash
oscal-cli map --controls demo/data/meridian-controls.json \
  --policy demo/data/au_mapping.rego --format text
```

> Four frameworks, one spine. The map is computed, not hand-written.

```bash
oscal-cli assess --component-def demo/docs/kubernetes-hardening.component-definition.json \
  --format text
```

> The tool turns the component definition into a scaffold a real assessor
> fills. Locked facts, blank judgement, a human in the loop.

### 3 — The tool is honest by construction (2:30–4:00)

> Here is the part I wanted you to see. The tool refuses to write a finding it
> cannot back with a catalogue. Watch:

```bash
oscal-cli findings --catalog testdata/ism-catalog.json \
  --system meridian --input demo/data/meridian-irap-filled.xlsx --format json
```

Expect the `unknown control` error. Then:

> That is not a bug. That is the product.

```bash
oscal-cli findings --catalog demo/docs/ism.catalog.oscal.json \
  --system meridian --input demo/data/meridian-irap-filled.xlsx \
  --format json > demo/output/meridian.assessment-results.oscal.json
```

### 4 — Why you trust it (4:00–5:00)

> The result carries a note inside the document: it records the assessor's
> view, it does not assert certification. And the whole demo is deterministic:
> run it twice, the bytes match. That is what an authorising officer can point
> at next quarter and say: this is what we assessed, and here is what changed
> since.

```bash
bash demo/scripts/run-demo.sh 2>/dev/null | grep "reproduce->commit"
```

Punchline, one line, no mic-drop comma:

> The fixtures describe what a component can support. The assessor decides
> what is satisfied. The tool keeps those two honest.

---

## Escape hatches (when it goes sideways)

- **The terminal is stale.** Never trust a build older than the last commit.
  `go build -o bin/oscal-cli ./cmd/oscal-cli` before you present, and verify
  `run-demo.sh` exits 0 once the night before. If a command prints
  `no such file or directory` on something `wget` fetched, the binary predates
  the URL resolver: rebuild.
- **A fixture looks moved.** Everything reads from `demo/docs/` and
  `demo/data/` and writes to `demo/output/`, which is gitignored. If a path
  fails, the committed file moved; re-run `git status` and put it back. The
  demo never touches the network, so a connectivity error is a script bug, not
  the room's Wi-Fi.
- **The honest-failure beat does not fire.** If the non-owning catalogue
  suddenly produces findings instead of the `unknown control` error, the
  fail-closed guard regressed. Do not explain around it: show the real error
  or skip the beat. The determinism gate (`cmp` in step 14) is your tripwire;
  trust it not to Lie.
- **Step over a chapter.** Both tracks are modular. If the room is past Act 3,
  jump to Act 5; there is no dependency that forces you forward.
- **Do not improvise output.** If a shown block is ever in doubt, run it, do
  not narrate it. A pasted line that is not the real binary output is the one
  failure the audience cannot forgive a demo for.

## What you are promising

Every command above runs from the repo root against committed fixtures and
produces exactly the output quoted. The claim you make at the end is the one
the demo can prove: one catalogue, every obligation an overlay on it, and
assessment-results that reproduce byte-for-byte and close cleanly beside the
project that was assessed. Nothing here says a live system is certified. The
tool supports; the assessor decides.