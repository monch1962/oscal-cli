# Using it: formats, streams and surfaces

Every input and output, the exit codes a pipeline can branch on, the prop namespace, and the two ways to run the tool other than the CLI.

## Formats, inputs and streams

Every verb except `fetch` takes `--format`; an unrecognised value is a usage
error, never a silent fallback.

| Verb | Default | Also |
|---|---|---|
| `apply` `diff` `matrix` `map` `summarise` `pack` `components` `legacy` `validate` `stale` `rollup` | `text` | `json`; `matrix`/`map`/`pack` add `csv`; `matrix --irap`/`pack` add `xlsx` |
| `ssp` `plan` `findings` `component-def` | `json` | `text` (a human summary); `component-def --dir` adds `jsonl` |
| `assess` | `xlsx` | `text`, `json` |
| `report` | `json` | `text`; `md`, `html`, `docx`, `pdf` need `--brand` (pdf also an engine) |

Every document the tool authors carries the four metadata keys OSCAL requires —
`title`, `last-modified`, `version`, `oscal-version` — with `last-modified`
resolved in this order: `--last-modified` (RFC 3339 with a timezone), then
`SOURCE_DATE_EPOCH`, then a fixed sentinel (`1970-01-01T00:00:00Z`) that keeps
output byte-identical across runs. When the sentinel lands in a document the CLI
says so on stderr, so a placeholder is never mistaken for the date it was
written. `oscal-version` is stamped `1.2.3`, the model the fixtures and the ISM
catalogs declare.

Every input flag accepts a local path, `-` (stdin), or an `http(s)://` URL —
catalogue, controls, policy, file, old/new and input alike — so a remote
catalogue needs no download step and the verbs pipe together. The two URL
forms are interchangeable: hand the URL straight to the flag (the tool fetches
it), or pipe `curl` output into `-`. Use whichever fits the pipeline; a URL
that needs auth headers (private repos, token-gated mirrors) has to go through
`curl -H … |` because the tool sends no headers of its own:

```bash
# direct URL — the flag fetches it, no download step
./bin/oscal-cli validate --file https://example.com/catalog.json
./bin/oscal-cli summarise --catalog https://example.com/catalog.json

# curl piped to stdin — same document, same verdict
curl -s https://example.com/catalog.json | ./bin/oscal-cli validate --file -
curl -s https://example.com/catalog.json | ./bin/oscal-cli summarise --catalog -

# worked example: summarise the published SHIELD-AI catalogue in the
# oscal-control-layer-registry without cloning it
./bin/oscal-cli summarise --catalog \
  https://raw.githubusercontent.com/monch1962/oscal-control-layer-registry/main/oscal/shield-ai.catalog.oscal.json
# ...or through curl, e.g. when the registry moves behind auth later
curl -sL https://raw.githubusercontent.com/monch1962/oscal-control-layer-registry/main/oscal/shield-ai.catalog.oscal.json \
  | ./bin/oscal-cli summarise --catalog - --format json
```

A fetched document is cached nowhere: every URL is read over the wire on each
invocation, so a pipeline that re-runs against the same URL always sees the
current catalogue. `fetch` is the exception that *does* cache — it downloads a
resolved ISM baseline into `build/ism` deliberately, so repeated `apply
--mirror` runs do not re-download the same tag.

## Exit codes

Every verb uses the same three codes, so a pipeline can branch on the result:

| Code | Meaning | Typical cause |
|---|---|---|
| 0 | the verb did what was asked | a document written, a check passed |
| 1 | the input was unusable | an invalid document, a fetch that failed, no controls in scope |
| 2 | the invocation was wrong | unknown verb, missing required flag, unknown `--format` or `--version` |

A 2 means fix the job; a 1 means look at the data.

## Namespaced props

Every prop this toolchain invents is namespaced. That is not decoration: a bare
`props[].name` is constrained by the model it sits in, and a name outside the
allowed set invalidates the whole document. Measured against OSCAL 1.2.3, the
constraints we have hit are:

| Where | Allowed bare names | Our props |
|---|---|---|
| `metadata.props` | `keywords`, `marking` | `generator`, `system-id`, `baseline-version`, `input-*` |
| finding `props` | `marking` | `implementation`, `evidence`, `assessor-status`, `assessor-finding` |
| component `props` | a fixed asset list (`inherited-uuid`, `label`, `asset-id`, …) | `capability` |
| catalog control `props` | `alt-identifier`, `label`, `marking`, `sort-id`, `status` | (none — provenance lives on the component-definition) |
| `poam-item.props` | `marking` | `control-id`, `owner`, `due`, `assessor-status`, `evidence`, `assessment-results-uuid` |
| `by-component.props` | `marking` | `inheritance` |

All of those are emitted as `{"name": "<local>", "ns": "https://github.com/monch1962/oscal-cli/ns/au"}`
and read back as `au:<local>` internally, because OSCAL prop names are tokens and
a colon is not allowed in one. Six separate defects came from getting this wrong;
treat the rule as a load-bearing invariant, not a style choice.

## REST API (`serve`)

Every verb is also exposed over HTTP by `oscal-cli serve`, so a pipeline can
drive the same toolchain without a shell. It binds to `127.0.0.1:8080` by
default; binding beyond loopback **requires** `--token`, because the token is
the only access control it has. Inputs are documents, not paths: catalogs,
control arrays and policies travel as JSON in the request body (workbooks as
base64). A workbook is a zip, so the reader bounds it: 64 MiB per part and
64 MiB in total across the parts it reads, and a cell reference must name a
column Excel has (up to `XFD`) — an over-budget workbook or a reference past
that is a 400, not an allocation.

```bash
./bin/oscal-cli serve -addr 127.0.0.1:8080                          # loopback, no token needed
./bin/oscal-cli serve -addr 0.0.0.0:8080 --token "$SERVE_TOKEN"     # beyond loopback: token required
curl -s -H "Authorization: Bearer $SERVE_TOKEN" localhost:8080/validate -d '{"document": {...}}

# POST JSON to any endpoint; the document is the body, the format is a field.
curl -s localhost:8080/validate -d '{"document": {"catalog": {...}}}'
curl -s localhost:8080/ssp -d '{"controls": [...], "system": "core-banking", "profile": "#ISM_PROTECTED"}'
curl -s localhost:8080/plan -d '{"controls": [...], "system": "core-banking", "ssp": "meridian.ssp.oscal.json"}'
curl -s localhost:8080/rollup -d '{"ars": [{"name": "a.json", "data": {...}}]}'
curl -s localhost:8080/stale -d '{"ssp": {...}, "latest": "v2026.09.4"}'
curl -s localhost:8080/fetch?classification=PROTECTED      # GET, returns the catalog JSON
curl -s localhost:8080/version                             # GET, names the build
open http://127.0.0.1:8080/                                # GET / serves the web UI
```

The web UI is a single static page served at `GET /`: a persona launcher
(Architect, Assessor, Authorising Officer, Baseline owner, DevOps engineer,
Instance assessor) where each persona is a wizard of outcome-named steps over
the same verbs, every step shows the exact command being built, and
OSCAL-emitting steps auto-gate the result with `validate --full`. The
**All verbs** tab lists every endpoint for power users.

Endpoints: `/apply` `/diff` `/matrix` `/matrix/irap` `/map` `/profile` `/ssp`
`/findings` `/report` `/publish` `/trend` `/remediate` `/components`
`/component-def` `/assess` `/legacy` `/validate` `/resolve` `/overdue`
`/plan` `/rollup` `/stale` `/version` `/fetch` — each mirrors the CLI verb of
the same name, with a `format` field selecting `text|csv|jsonl|xlsx|oscal`
(default `json`). A request body is capped at 64 MB and an unrecognised
`format` is a 400, never a silent fallback.

`POST /resolve` is the NIST resolution engine: a profile plus the documents it
imports (catalogues or nested profiles, keyed by href) travel in the body, and
the assessed control list comes back — the same nested-profile, merge/alter/
set-parameter engine the CLI gets from disk. `POST /overdue` reads a POA&M and
answers with the risks past their deadline (there is no exit code over HTTP, so
the verdict is in the body). `POST /profile` authors an OSCAL profile from a
catalogue document in the body (the import href is your workspace catalogue
id). `POST /report` returns the report model, or with a `brand` pack and
`format: md|html|docx|pdf` the rendered document.

`POST /publish` is gated: a `dry_run` builds the page and arms its content
sha256 (nothing written, no token needed); a confirm (`dry_run: false`) of
content that was not dry-run first, or without a `CONFLUENCE_TOKEN` in the
serve process's environment, is a 403 before any network call. The credential
never travels in the request body — it comes from the server's environment, so
a token cannot land in browser history or autocomplete. The publish *target* is
server configuration too: `CONFLUENCE_BASE` names the Confluence site, a
`base` in the body is only a claim checked against it (a mismatch is a 403),
and the target must be `https` (plain `http` to loopback only, for a local
stand-in). The publish record is written under the server's cache directory —
the body has no say in the path — and is keyed on the exact title, so two
titles that sanitise alike are two pages, not one. A title is limited to 250
characters (the dry-run refuses a longer one). `brand` is a pack *name* under
`report/brand/` (`standard`, `meridian`, …), never a filesystem path: an HTTP
caller does not get to point the server at a JSON file of their choosing.
`POST /map` with
`format: oscal` emits the OSCAL Mapping model, interchangeable with the CLI's
`--format oscal`. The `policy` field is Rego evaluated by the server, so it is
evaluated with the local, deterministic builtins only — `http.send`,
`net.lookup_ip_addr`, `opa.runtime`, `time.now_ns`, `rand.intn` and
`uuid.rfc4122` are refused (a policy that calls one is a 400 at compile time).
CSV output from `/map`, `/matrix`, `/matrix/irap` and `/rollup` prefixes a cell
that begins with `=`, `+`, `-`, `@`, TAB or CR with `'`, so a control title or
document name from an untrusted catalogue cannot be a spreadsheet formula when
the file is opened.

`POST /summarise` renders a catalogue (or a flat control array) as the same
human framework summary the CLI's `summarise` verb prints — one of `catalog` /
`controls` in the body (not both, not neither), `format: text|json`. It is the
wizard's "view the imported catalogue as a page" step, so the whole workflow is
reachable from the browser from the first artefact onwards. Every wizard step
shows an instruction card first — what the step does, its inputs, its output
and any human documents its artefact can render ("View as document"). A
render's request is built from what the step actually holds (its form fields,
a named field, or the document the step just produced), never from pipeline
logic the step did not run — so the affordance degrades to no-button rather than
a dead-end.

When `--token` is set, every request needs `Authorization: Bearer <token>`
(compared in constant time); a missing or wrong token is a 401 with
`WWW-Authenticate`. A 4xx body quotes your own error so you can fix the request;
a 5xx body is a stable message (`upstream fetch failed`, `internal error`) and the
detail goes to the server's stderr, so internal paths never reach a client.
Browser-initiated requests from a FOREIGN origin are refused (the
DNS-rebinding protection); a page this server itself served comes from a
loopback origin and is the web UI, so it is admitted. While bound to loopback a
non-loopback `Host` is refused too.

The API and the CLI share one findings pipeline, so the API enforces the same
plan-scope and inheritance rules — a document is not more trustworthy for having
arrived over HTTP. `POST /report` returns the report model or the rendered
document; `POST /publish` exists but is gated (dry-run then confirm, token from
the server environment), so publishing to a system the firm does not own stays
a deliberate act, not a side effect of building the report.


## Run it in a container

The image is a scratch build with the binary and CA certificates, no shell; the
Dockerfile is engine-agnostic. [Build and use it](../tour/container.md) —
including what the image deliberately does not carry.

Back to the [README](../../README.md).
