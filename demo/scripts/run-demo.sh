#!/usr/bin/env bash
# run-demo.sh — the OSCAL-cli end-to-end demo (Meridian Mutual).
#
# One system, the seven personas, the whole toolchain, fully offline.
# Every command runs against committed fixtures under ../docs and ../data
# and writes transient output under ../output (gitignored). The committed
# sample documents live in ../docs; this script reproduces them and more.
#
# Build once, then run:
#   cd ~/Projects/oscal-cli
#   go build -o bin/oscal-cli ./cmd/oscal-cli
#   bash demo/scripts/run-demo.sh
#
# FETCH NOTE: the `fetch` verb hits the live ASD ISM mirror (network), so it is
# NOT run by default. See "Online-only: fetch" near the end.

set -euo pipefail
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DEMO="$REPO_ROOT/demo"
BIN="${BIN:-$REPO_ROOT/bin/oscal-cli}"
OUT="$DEMO/output"
mkdir -p "$OUT"
if [[ ! -x "$BIN" ]]; then
  echo "==> oscal-cli not found at $BIN. Build it first:"
  echo "    cd $REPO_ROOT && go build -o bin/oscal-cli ./cmd/oscal-cli"
  exit 1
fi

step() { printf '\n\033[1m%s\033[0m\n' "$1"; }

cat <<'INTRO'
===================================================================
 OSCAL-cli end-to-end demo: Meridian Mutual
 One system. One catalogue. Seven personas.
===================================================================
 This demo walks Meridian's security programme through the whole
 OSCAL-cli toolchain: baseline, delta, matrix, overlay, SSP,
 component-definition, IRAP, drift, legacy adaptation, and the
 assessment-results round-trip — all offline against committed
 fixtures. The persona in each chapter's signpost tells you whose
 job the verbs are doing.
INTRO

step "1 · CATALOGUE (architect / training) — validate the ISM slice"
echo "  The base: an OSCAL catalogue of the ISM controls Meridian inherits."
$BIN validate --file "$DEMO/docs/ism.catalog.oscal.json"

step "2 · BASELINE (architect) — apply a classification + Essential Eight"
echo "  Select the PROTECTED / ML2 baseline from the catalogue."
$BIN apply --catalog "$DEMO/docs/ism.catalog.oscal.json" \
       --classification PROTECTED --essential-eight ML2 --format text

step "3 · DELTA (baseline owner / GRC) — what changed in the catalogue"
echo "  Earlier snapshot (demo/docs/ism.catalog-old.oscal.json) -> current:"
$BIN diff --old "$DEMO/docs/ism.catalog-old.oscal.json" \
       --new "$DEMO/docs/ism.catalog.oscal.json" --format text

step "4 · TRACEABILITY (GRC) — the plain control matrix"
$BIN matrix --controls "$DEMO/data/meridian-controls.json" --format text

step "5 · OVERLAY (architect / GRC) — every framework as rules over ONE catalogue"
$BIN map --controls "$DEMO/data/meridian-controls.json" \
       --policy "$REPO_ROOT/data/au_mapping.rego" --format text

step "6 · SYSTEM SECURITY PLAN (assessor / baseline owner) — the boundary, described"
$BIN ssp --controls "$DEMO/data/meridian-controls.json" --system meridian \
       --title "Meridian Mutual System Security Plan" --version 1 \
       --profile "./ism.catalog.oscal.json" \
       --format json > "$OUT/meridian.ssp.oscal.json"
echo "  Wrote $OUT/meridian.ssp.oscal.json"
echo "  (the committed sample is demo/docs/meridian.ssp.oscal.json)"

step "7 · COMPONENT-DEFINITION (assessor / devops) — what Meridian's estate can support"
echo "  A hardening component-definition with provenance on every control."
$BIN validate --file "$DEMO/docs/kubernetes-hardening.component-definition.json"

step "8 · INSTANCE ASSESSMENT (instance-assessor / devops) — from catalogue to scaffold"
$BIN assess --component-def "$DEMO/docs/kubernetes-hardening.component-definition.json" \
       --format text
$BIN assess --component-def "$DEMO/docs/kubernetes-hardening.component-definition.json" \
       --format xlsx --out "$OUT/kubernetes-scaffold.xlsx"
echo "  Wrote $OUT/kubernetes-scaffold.xlsx (locked facts + blank judgement)"

step "9 · IRAP MATRIX (assessor) — the protected workbook"
$BIN matrix --irap --controls "$DEMO/data/meridian-controls.json" \
       --format xlsx --out "$OUT/meridian-irap.xlsx"
echo "  Wrote $OUT/meridian-irap.xlsx (protected IRAP scaffold)"

step "10 · DRIFT (devops) — register vs infrastructure-as-code"
$BIN components --register "$DEMO/data/meridian-components.json" \
       --state "$DEMO/data/meridian-iac-state.json" --format text

step "11 · LEGACY ADAPTATION (devops) — normalise an extractor's rows"
$BIN legacy --input "$DEMO/data/adapter-rows.json" --format text

step "12 · ASSESSMENT-PLAN + RESULTS (assessor) — issue the scope, then answer it"
echo "  The plan records the system and the controls in scope, before the workbook:"
( cd "$OUT" && "$BIN" plan --controls "$DEMO/data/meridian-controls.json" \
       --system meridian --ssp "./meridian.ssp.oscal.json" \
       --format json > meridian.assessment-plan.json )
echo "  Wrote $OUT/meridian.assessment-plan.json"
echo "  (committed sample is demo/docs/meridian.assessment-plan.json)"
echo "  The filled IRAP workbook lands in assessment-results, importing that plan:"
( cd "$OUT" && "$BIN" findings --catalog "$DEMO/docs/ism.catalog.oscal.json" \
       --system meridian --input "$DEMO/data/meridian-irap-filled.xlsx" \
       --plan "./meridian.assessment-plan.json" \
       --format json > meridian.assessment-results.oscal.json )
echo "  Wrote $OUT/meridian.assessment-results.oscal.json"
echo "  (committed sample is demo/docs/meridian.assessment-results.oscal.json)"

step "13 · VALIDATE THE ARTEFACTS (authorising-officer) — every document is conformant"
for f in ism.catalog.oscal.json ism.catalog-old.oscal.json \
         meridian.ssp.oscal.json \
         kubernetes-hardening.component-definition.json \
         kubernetes-hardening.catalog.oscal.json \
         meridian.assessment-plan.json \
         meridian.assessment-results.oscal.json; do
  printf '  %-45s ' "$f"
  $BIN validate --file "$DEMO/docs/$f"
done

step "14 · DETERMINISM (everyone) — the run reproduces the committed samples"
echo "  The committed sample documents must be byte-identical to what this run"
echo "  produces (same inputs -> same bytes). Any diff here means a committed"
echo "  sample is stale and the demo would be teaching a phantom state."
checked=0
samples="meridian.ssp.oscal.json meridian.assessment-plan.json meridian.assessment-results.oscal.json"
total=0
for pair in $samples; do
  total=$((total+1))
  if cmp -s "$OUT/$pair" "$DEMO/docs/$pair"; then
    printf '  %-42s reproduce->commit: OK\n' "$pair"
    checked=$((checked+1))
  else
    printf '  %-42s reproduce->commit: STALE (rerun + commit the new sample)\n' "$pair"
    exit 1
  fi
done
echo "  $checked/$total committed sample documents verified byte-identical."

cat <<'ONLINE'
-------------------------------------------------------------------
 Online-only (NOT run by default): fetch the live resolved ISM from
 the Australian Cyber Security Centre's OSCAL mirror. Requires network.
-------------------------------------------------------------------

  oscal-cli fetch --classification PROTECTED --essential-eight ML2 \
      --version v2026.09.4 --out ./build/ism

  This is the only verb in the demo that leaves the machine.
ONLINE

cat <<'CLOSE'
===================================================================
 END — Meridian Mutual assessed end-to-end.
 The toolchain rendered a baseline, matrix, overlay, plan, scaffold,
 drift signal, and assessment-results. Not one command claimed a
 live system is certified: the fixtures support, you judge.
===================================================================
CLOSE