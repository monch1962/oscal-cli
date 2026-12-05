#!/usr/bin/env bash
# Validate the committed documents against the reference OSCAL implementation.
#
#   demo/scripts/reference-validate.sh /path/to/reference/bin/oscal-cli [extra.json ...]
#
# The toolchain's own `validate` verb is a structural check: it does not run the
# Metaschema constraint tier, and that tier is where real bugs hid (an
# implemented-requirement with no by-component, a prop name carrying a colon).
# This script runs the documents through the reference implementation, which
# does. It is deliberately not part of the per-push CI: it needs a JVM and a
# 18 MB download, so it runs weekly (.github/workflows/reference.yml).
#
# Every document is checked with constraints on. The SSP, plan and results form
# a chain of relative imports (catalogue <- SSP <- plan <- results) that resolve
# from where they are committed, which is why they can be checked fully.
#
# Extra paths given on the command line are checked with the same schema-level
# settings, which is how the script is proved to have teeth.
set -euo pipefail

REF="${1:?usage: reference-validate.sh /path/to/oscal-cli [extra.json ...]}"
shift || true

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO_ROOT"

if [ ! -x "$REF" ]; then
  echo "reference validator not executable: $REF" >&2
  exit 2
fi

failed=0

check() { # usage: check [--shape] FILE
  local shape=0
  if [ "$1" = "--shape" ]; then
    shape=1
    shift
  fi
  local f="$1"
  if [ ! -f "$f" ]; then
    echo "MISSING $f"
    failed=1
    return
  fi
  local args=(validate)
  [ "$shape" = 1 ] && args+=(--disable-constraint-validation)
  local out
  if out=$("$REF" "${args[@]}" "$f" 2>&1); then
    echo "ok   $f"
  else
    echo "FAIL $f"
    echo "$out" | grep -E "FATAL|error|ERROR" | head -4 | sed 's/^/       /' || echo "$out" | head -4 | sed 's/^/       /'
    failed=1
  fi
}

# Fully conformant: the ISM slices are hand-authored and now meet the model.
check demo/docs/ism.catalog.oscal.json
check demo/docs/ism.catalog-old.oscal.json

# Generated hardening artefacts: the catalogue and the component-definition the
# assessor flow reads. These were the repo's last non-conformant documents.
check demo/docs/kubernetes-hardening.catalog.oscal.json
check demo/docs/kubernetes-hardening.component-definition.json

# The committed chain: the SSP imports the catalogue, the plan imports the SSP,
# and the results import the plan — all by relative path, so they resolve from
# where they are committed and validate with constraints on.
check demo/docs/meridian.ssp.oscal.json
check demo/docs/meridian.assessment-plan.json
check demo/docs/meridian.assessment-results.oscal.json

for f in "$@"; do
  check --shape "$f"
done

if [ "$failed" -ne 0 ]; then
  echo
  echo "one or more documents are not valid against the reference implementation"
  exit 1
fi
echo
echo "all checked documents are valid against the reference implementation"
