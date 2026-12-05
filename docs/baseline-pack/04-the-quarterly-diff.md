# 4. The quarterly diff: when the ISM changes

**Hat:** White (the facts — what a release change looks like, and how you absorb it).

The ISM ships on a regular cadence. Each new release is a new set of controls
and changed props. Your job is to absorb that delta before anyone builds or
assesses against the stale baseline. The `diff` verb is the tool that turns a
whole release into a short list of what actually moved.

## What "a release moved" means

There are exactly three ways a control can change between two ISM releases:

- **Added** — a new control appears.
- **Removed** — a control disappears.
- **Changed** — a control's statement or props changed (its id stayed the same).

Everything else is noise the diff filters out for you.

```mermaid
flowchart LR
    O[Old<br/>release] --> D{Diff}
    N[New<br/>release] --> D
    D --> A["+ added"]
    D --> R["- removed"]
    D --> C["~ changed"]
```

## The command

```text
$ oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json
added: 0, removed: 0, changed: 1
  ~ ism-1637
```

The text form is a one-line summary: how many added, removed, changed, then the
changed controls listed with `~`. That is the whole release, reduced to the
handful of controls you actually need to review.

## The JSON form, and a gotcha the owner must know

When you want the machine-readable change set — to feed a report or a
monitoring check — use `--format json`:

```json
{
  "added": null,
  "removed": null,
  "changed": ["ism-1637"],
  "added_count": 0,
  "removed_count": 0,
  "changed_count": 1,
  "total": 1
}
```

The gotcha: when a list is empty, `diff --format json` emits **`null`, not `[]`**
— and when the two releases are identical, *every* list is `null`:

```json
{
  "added": null,
  "removed": null,
  "changed": null,
  "added_count": 0,
  "removed_count": 0,
  "changed_count": 0,
  "total": 0
}
```

This matters if you wire the diff into a reporting cron: a naive `for k in
doc[k]` crashes on `null`. Treat empty as empty (`doc[k] or []`), and know that
an all-null result simply means **the baseline snapshot is current** — the
normal state until the regulator ships a new release.

## What the owner does with a change

A `~ ism-1637` line is not an answer; it is a queue. You open the control in
the new release, read its new statement, and decide for each of your
cross-walk links whether the mapping still holds:

```mermaid
flowchart LR
    C["~ ism-1637"] --> R{"Did the<br/>control's<br/>meaning<br/>change?"}
    R -->|no| K[Keep the map]
    R -->|yes| MW{Still maps<br/>to same<br/>frameworks?}
    MW -->|yes| N[Note + re-map]
    MW -->|no| E[Re-assess basis]
```

This is the heart of the job. The tool tells you a control changed; you decide
what that means for the map. Nobody automates that judgement — and anyone who
claims to is cutting the corner that an assessment will find later.

## Anchored to a release

The reason the baseline and the cross-walk must be **anchored to a specific ISM
release** is so that "the map is current" means something testable. The anchor
is the release tag the map was validated against. When the next release ships,
the diff runs from the anchor to the new release; the review moves the anchor
**only when an actual review happened** — never as a side effect of running a
report. That is what lets you point an auditor at a concrete release and say:
"the baseline and cross-walk were validated against this."

## The one sentence to hold onto

`diff` reduces a whole ISM release to a short added / removed / changed list
(and an all-empty list means your baseline is current, no crash). Your job is
to turn each changed control into a deliberate decision about the map, anchored
to the release you reviewed — not to let a stale baseline silently become the
thing everyone builds and assesses against.

<!-- pack-nav -->
---
**Previous:** [← 3. The cross-walk: one spine, many frameworks](03-the-cross-walk.md) · **Next:** [5. Ownership and cadence: the review loop →](05-ownership-and-cadence.md)
<!-- /pack-nav -->
