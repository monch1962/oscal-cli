# 2. The JSON you own

**Hat:** White (the facts — what the baseline JSON actually looks like).

This chapter shows the exact shape of the records you own. Do not let the word
"JSON" intimidate you: it is a filing format, not a programming language. You
will read it, not write it. Every snippet below is substantially real output
from the tool against committed fixtures — paste the commands in chapter 8 and
you will see the same shapes.

## The whole shape: one catalog, nested like a book

A resolved-profile catalog is JSON that opens with a single `catalog` object,
whose controls are organised into **groups nested like chapters** — not a flat
list. This mirrors the structure of the ISM itself:

```txt
catalog
  └─ metadata          (title, version, a UUID)
  └─ groups[]          (guidelines...)
       └─ groups[]     (nested sub-groups)
            └─ controls[]   (the actual controls)
```

The top of a real baseline looks like this (the PROTECTED baseline at release
v2026.09.4):

```json
{
  "catalog": {
    "uuid": "...",
    "metadata": { "title": "Information security manual PROTECTED Baseline" },
    "groups": [
      { "title": "Cyber security principles" },
      { "title": "Guidelines for cyber security roles" },
      { "title": "Guidelines for cyber security incidents" }
    ]
  }
}
```

You do not need to navigate this by hand. The tool's `apply` verb turns it into
a plain list for you.

## One control, up close

This is one real control from the baseline. Notice it is mostly **props**
(attribute/value pairs) and a **statement** of what is required:

```json
{
  "id": "ism-1997",
  "class": "ISM-control",
  "title": "Control: ism-1997",
  "props": [
    { "name": "sort-id", "value": "catalog[1].group[03].group[1].group[1].control[1]" },
    { "name": "revision", "value": "1" },
    { "name": "updated", "value": "Dec-25" },
    { "name": "applicability", "value": "NC" },
    { "name": "applicability", "value": "OS" }
  ],
  "parts": [
    { "name": "statement",
      "prose": "The board of directors or executive committee defines clear roles and responsibilities for cyber security..." }
  ]
}
```

Important facts for you, the owner:

- **`applicability`** is how a *resolved* profile marks what a control applies
  to (`NC`, `OS`, `P`, `S`, `TS`). This is the classification mechanism in the
  resolved catalogue. The full ISM catalogue uses a different prop family
  (`au:classification`); the resolved baseline is already filtered, so you read
  `applicability` here, not `au:*`.
- **`title` says "Control: ism-1997"** — in the resolved catalogue the numbered
  controls carry a bare placeholder title; the descriptive sentence lives in
  `parts[].prose`. Do not try to match on titles in the resolved baseline.

## The list view you actually read

When you run a baseline, the tool hands you a plain tab-separated list you can
scan — control ID, then the requirement in one line:

```text
$ oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED
ism-1637	An outsourced cloud service register is developed, implemented and maintained
ism-1570	Outsourced cloud service providers undergo an IRAP assessment at least every 24 months
ism-2112	Disable direct external data access for AI applications handling classified data
```

That is the baseline as you will actually consume it: control ID and the
requirement together, ready to paste into a spreadsheet or compare against a
previous pass.

## The `map` shape: where the cross-walk shows up

Two facts about the JSON this reads:

1. The **control array** carries AU props as key/value pairs (`au:classification`,
   `au:regulator`, `au:essential-eight`, `au:sector`, `apra:notification-hours`).
2. The **cross-walk is a Rego policy**, not a JSON tree. It is a set of rules over
   those props. The `map` verb evaluates it and tells you which frameworks each
   control satisfies.

```json
{
  "id": "ism-1570",
  "title": "Outsourced cloud service providers undergo an IRAP assessment...",
  "classification": "PROTECTED",
  "essential_eight": "ML2",
  "sector": "finance",
  "regulators": ["apra", "asd"],
  "mapped_frameworks": ["apra-cps234", "essential-eight", "pspf", "soci-cirmp"]
}
```

## What you should take from this chapter

- Your baseline is a **nested catalog** + a set of **props** + a **statement
  prose** per control. You read it through `apply` / `map`, not by eye.
- The **props are the cross-walk's fuel**: the regulator and applicability tags
  are exactly what the mapping rules test.
- When you re-fetch a new ISM release, the shape is identical — only the
  **set of controls and their props** change. That stability is what makes the
  quarterly diff readable at all.

<!-- pack-nav -->
---
**Previous:** [← 1. The OSCAL documents you own](01-oscal-documents.md) · **Next:** [3. The cross-walk: one spine, many frameworks →](03-the-cross-walk.md)
<!-- /pack-nav -->
