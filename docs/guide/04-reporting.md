# Reporting and portfolios

One model, several views: Word, PDF, HTML, Markdown, Confluence — plus the portfolio and trend views across assessments.

## Reports (`report`)

`report` builds the model a client document is rendered from: title, client,
marking, a summary (scope, satisfied, not-satisfied, undetermined), the
exceptions the assessor actually recorded, and the whole scope as an appendix.

```bash
./bin/oscal-cli report --ar meridian.assessment-results.json \
  --client "Example Client Pty Ltd" --marking PROTECTED --format json
```

Undetermined is counted, never listed as a failure: nobody said it failed. The
model carries the assessment-results' own vocabulary and a fixed notice — it
does not assert compliance, because a rendered sentence is still the tool
speaking. Every output format is a view of this model, so the summary, the
appendix and the wiki page cannot disagree.

`--format docx` renders it through a **brand pack** — three files in
[report/brand/](report/brand/README.md), not compiled into the binary:

```bash
./bin/oscal-cli report --ar meridian.assessment-results.json \
  --client "Example Client Pty Ltd" --marking PROTECTED --format docx \
  --brand report/brand/standard/brand.json --out meridian-report.docx
```

The pack's `reference.docx` supplies Word styles, fonts, colours and
header/footer; its `layout.md.tmpl` supplies structure. A client pack is a copy
of the directory with its own branding — a commit, not a build. Rendering uses
**pandoc** (a runtime dependency, never vendored); `report --doctor` says whether
the machine can render, and the output is byte-identical across runs because the
renderer sets `SOURCE_DATE_EPOCH`. A pack is checked before it is used —
`report --check-template --brand PACK` fails on a layout that does not render,
a missing notice, a reference document that is not a `.docx`, or an image the
document would fetch from the internet.

`--format md` gives that same layout as Markdown, `--format html` as a standalone
page, and `--format pdf` renders it
through whichever engine the machine has — LibreOffice converting the DOCX (best
fidelity) or a Chromium browser printing the HTML:

```bash
./bin/oscal-cli report --ar ar.json --format md \
  --brand report/brand/standard/brand.json > report.md

./bin/oscal-cli report --ar ar.json --format pdf --pdf-engine auto \
  --brand report/brand/standard/brand.json --out report.pdf
```

PDF is reproducible too, and by a measured route rather than luck: the browser
stamps `/CreationDate` and `/ModDate` with the clock, those strings are a fixed
length, so they are replaced in place — no offset moves, and two runs are
byte-identical.

## Publishing to Confluence (`publish`)

The same report model becomes a wiki page:

```bash
./bin/oscal-cli publish --ar meridian.assessment-results.json \
  --brand report/brand/standard/brand.json \
  --space SEC --base https://acme.atlassian.net --dry-run
```

`--dry-run` says what would be sent — title, space, body size, digest, record
path — without a token or a request. A real publish takes the API token from
`CONFLUENCE_TOKEN` and the account email from `--email` or `CONFLUENCE_EMAIL`.

The safety rule is narrow on purpose: **the tool updates only pages it created.**
A record (`<ar>.confluence.json`, or `--state`) stores the space, title, page id
and content digest. On the next publish, identical content is a no-op; changed
content updates that page and bumps its version; and a page with the same title
that has no record is refused rather than overwritten, because a title collision
is how one client's findings end up in another client's wiki.

## Portfolio view (`rollup`)

One assessment-results document answers for one system. `rollup` puts several
side by side:

```bash
./bin/oscal-cli rollup --ar meridian.json --ar core-banking.json --format text

system        scope  satisfied  not-satisfied  undetermined  last-modified
core-banking  12     10         1              1             1970-01-01T00:00:00Z
meridian      13     9          2              2             1970-01-01T00:00:00Z
```

`undetermined` is scope minus the findings the assessor actually recorded, so the
column an officer reads last is the one that says how much nobody looked at. A
document with no `system-id` still appears — as `(unidentified)` — because a
portfolio that refuses to load because of one old file helps nobody; a file that
is not assessment-results is an error, named, because silently skipping it would
make the view look complete.

## Trend (`trend`)

One document says where a system stands. Two say whether the assessment was
worth doing:

```bash
./bin/oscal-cli trend --old meridian-2025.assessment-results.json \
  --new meridian-2026.assessment-results.json
```

```text
control      was             now             change           severity  owner
ism-0043     not-satisfied   satisfied       closed           high      alice
ism-1405     not-satisfied   not-satisfied   still-open       high
ism-0009     satisfied       not-satisfied   reopened         medium    bob
```

Six transitions, because they are six different conversations: **closed**
(the fix held), **reopened** (it did not), **still-open** (nobody acted),
**still-satisfied**, **new** (scope arrived), **dropped** (scope left — which may
be good, or may be a system quietly going out of scope). `--format json` gives
the same rows for a dashboard.

Back to the [README](../../README.md).
