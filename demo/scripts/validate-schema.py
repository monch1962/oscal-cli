#!/usr/bin/env python3
"""Validate OSCAL documents against the published JSON Schema.

The reference implementation (Java oscal-cli) is the semantics authority, but it
does not implement every model — it reads a POA&M as an assessment plan and
rejects it. This script closes that gap for the JSON Schema tier: well-formedness
against the schema the release publishes, for the models we emit.

Two things make this less trivial than it looks:

  * the official schemas use ECMA-262 property escapes (\\p{...}), which Python's
    stdlib `re` rejects, so `pattern` is implemented with the `regex` package;
  * the release assets move, so the release is pinned by version *and* by the
    sha256 of each schema file.

Usage:
    validate-schema.py FILE [FILE ...]

Exit codes: 0 all valid, 1 any invalid, 2 usage or environment problem.
"""

import hashlib
import json
import os
import pathlib
import sys
import urllib.request

RELEASE = "1.2.3"
BASE = f"https://github.com/usnistgov/OSCAL/releases/download/v{RELEASE}"

# model key -> (schema asset, sha256 of that asset in this release)
MODELS = {
    "system-security-plan": ("oscal_ssp_schema.json", "99b1bee2df5604a7d4f1faeab43148e0bd4c4a1f513cd0d2d0c7896aa216a1e7"),
    "assessment-plan": ("oscal_assessment-plan_schema.json", "ea687b9d0ab1d84c9cb11ee0a5e22b17956fe892ee93f5acca937bef81d23ea2"),
    "assessment-results": ("oscal_assessment-results_schema.json", "4034e2032332dbf597e59e0646ec16c2c31df992962490371e91f47b219ff42c"),
    "plan-of-action-and-milestones": ("oscal_poam_schema.json", "f4fd94487408a9589954b5b92d88965c984d4f79b85365cc574b860898759437"),
    "component-definition": ("oscal_component_schema.json", "95e76881151ececd5cb1a93ff0f70ad74b8cc1aa58771626ac8b262bf2c8e001"),
    "catalog": ("oscal_catalog_schema.json", "ab95836e9e8dfeb6fde80007f6cc76fa3192f595d427c751a3f3923c3f474fc2"),
    "profile": ("oscal_profile_schema.json", "7c5ff5a92683b6a80ce6a3474dea04e0ea8680a4ecb60702ffa08ebfc677e6cb"),
}


def cache_dir() -> pathlib.Path:
    root = os.environ.get("OSCAL_SCHEMA_CACHE")
    if root:
        return pathlib.Path(root) / RELEASE
    return pathlib.Path.home() / ".cache" / "oscal-schemas" / RELEASE


def schema_path(asset: str, digest: str) -> pathlib.Path:
    d = cache_dir()
    d.mkdir(parents=True, exist_ok=True)
    path = d / asset
    if path.exists() and hashlib.sha256(path.read_bytes()).hexdigest() == digest:
        return path
    url = f"{BASE}/{asset}"
    try:
        req = urllib.request.Request(url, headers={"User-Agent": "oscal-cli-validate"})
        data = urllib.request.urlopen(req, timeout=60).read()
    except Exception as exc:  # noqa: BLE001 - report, do not guess
        sys.exit(f"cannot fetch {url}: {exc}")
    got = hashlib.sha256(data).hexdigest()
    if got != digest:
        sys.exit(f"{asset}: digest {got} does not match the pinned {digest} for v{RELEASE}")
    path.write_bytes(data)
    return path


def make_validator(schema: dict):
    import jsonschema
    import regex

    def pattern(validator, patrn, instance, _schema):
        if not validator.is_type(instance, "string"):
            return
        if not regex.search(patrn, instance):
            yield jsonschema.ValidationError(f"{instance!r} does not match {patrn!r}")

    base = jsonschema.Draft7Validator
    return jsonschema.validators.extend(base, {"pattern": pattern})(schema)


def model_of(doc: dict):
    keys = [k for k in doc if k in MODELS]
    if len(keys) != 1:
        return None, sorted(doc)[:5]
    return keys[0], None


def main(argv) -> int:
    if not argv:
        print(__doc__.strip().splitlines()[0], file=sys.stderr)
        print("usage: validate-schema.py FILE [FILE ...]", file=sys.stderr)
        return 2
    if not os.environ.get("OSCAL_SCHEMA_CACHE") and not cache_dir().parent.exists():
        pass  # created on demand by schema_path

    failures = 0
    for name in argv:
        try:
            doc = json.loads(pathlib.Path(name).read_text())
        except Exception as exc:  # noqa: BLE001
            print(f"INVALID {name}: not JSON: {exc}")
            failures += 1
            continue
        model, keys = model_of(doc)
        if model is None:
            print(f"INVALID {name}: not an OSCAL document (top-level keys {keys})")
            failures += 1
            continue
        asset, digest = MODELS[model]
        schema = json.loads(schema_path(asset, digest).read_text())
        validator = make_validator(schema)
        errors = sorted(validator.iter_errors(doc), key=lambda e: list(e.absolute_path))[:5]
        if errors:
            failures += 1
            print(f"INVALID {name} ({model}): {len(list(validator.iter_errors(doc)))} schema error(s)")
            for err in errors:
                where = "/".join(str(p) for p in err.absolute_path) or "(root)"
                print(f"  {where}: {err.message[:160]}")
        else:
            print(f"ok      {name} ({model}, schema {RELEASE})")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
