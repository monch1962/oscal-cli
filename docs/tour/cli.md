# The CLI tour

Every verb, in the order a compliance year uses them, with the flags that
matter and a sample of what comes out. This is the long form of the
[README](../README.md); `oscal-cli help <verb>` is the authoritative flag list.

```bash
# List ISM controls in scope for a baseline (from a local catalog)
./bin/oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED
./bin/oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED --essential-eight ML2

# LIVE: fetch a resolved ISM baseline from the ASD GitHub mirror and list its controls
./bin/oscal-cli apply --mirror --classification PROTECTED
./bin/oscal-cli apply --mirror --essential-eight ML1

# Quarterly ISM delta (track releases without re-keying PDFs)
./bin/oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json

# LIVE: diff two real ISM releases (track the quarterly churn against ASD's tags)
./bin/oscal-cli fetch --classification PROTECTED --version v2026.06.18
./bin/oscal-cli fetch --classification PROTECTED   # latest (v2026.09.4)
./bin/oscal-cli diff --old build/ism/v2026.06.18/ISM_PROTECTED-baseline-resolved-profile_catalog.json \
  --new build/ism/ISM_PROTECTED-baseline-resolved-profile_catalog.json

# Author-facing traceability matrix (one control satisfying several frameworks)
./bin/oscal-cli matrix --controls testdata/controls-protected.json

# Evaluate the Rego cross-framework overlay (one ISM control satisfying several frameworks)
./bin/oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego

# Emit an OSCAL System Security Plan from a control inventory
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-prod --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED" \
  --last-modified 2026-12-04T09:00:00Z     # omit it for the deterministic sentinel

# Structural conformance check on a catalog or plan (missing/duplicate elements -> non-zero exit)
./bin/oscal-cli validate --file testdata/ism-catalog.json
./bin/oscal-cli validate --file testdata/ism-catalog-irap.json

# ...or validate an SSP straight from a pipe (ssp --format json | validate --file -)
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system core-banking --profile "#ISM_PROTECTED" --format json \
  | ./bin/oscal-cli validate --file -

# Migrate a legacy compliance store (PDF/Word/Excel/Confluence) into the spine:
# normalize adapter rows -> accepted vs review-queue by confidence, then hand
# accepted rows to ssp. See docs/legacy-extraction-schema.md.
./bin/oscal-cli legacy --input data/work/adapter_rows.json            # text summary
./bin/oscal-cli legacy --input data/work/adapter_rows.json --format json
./bin/oscal-cli legacy --input data/work/adapter_rows.json --format controls \
  | ./bin/oscal-cli ssp --controls - --system core-banking --profile "#ISM_PROTECTED" --format json

# Machine-readable output (pipe into GRC tooling, CI, dashboards)
./bin/oscal-cli apply  --catalog testdata/ism-catalog.json --classification PROTECTED --format json
./bin/oscal-cli diff   --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json --format json
./bin/oscal-cli matrix --controls testdata/controls-protected.json --format json
./bin/oscal-cli matrix --controls testdata/controls-protected.json --format csv
./bin/oscal-cli map    --controls testdata/controls-protected.json --policy data/au_mapping.rego --format json
./bin/oscal-cli map    --controls testdata/controls-protected.json --policy data/au_mapping.rego --format csv
```

Inputs are a local path, `-` for stdin, or an `http(s)://` URL, and `fetch`
prints where it wrote what it downloaded.
