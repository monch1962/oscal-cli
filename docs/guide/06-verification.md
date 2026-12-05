# Checking the output

How the emitted documents are held to the reference implementation and to the published schema.

## Checking against the reference implementation

`validate` here is structural: it does not run the Metaschema constraint tier, and
that tier is where real defects have hidden (an implemented-requirement with no
`by-component`, a prop name carrying a colon, a control with no `statement`). A
weekly workflow runs the committed documents through the reference
implementation instead:

```bash
demo/scripts/reference-validate.sh /path/to/reference/bin/oscal-cli
```

It pins the reference build by version *and* digest and validates every
committed document **with constraints on**. The SSP, the assessment plan and the
assessment results form a chain of relative imports (catalogue ← SSP ← plan ←
results) that resolve from where they are committed, so the weekly job checks
the chain end to end rather than one file at a time.

Back to the [README](../../README.md).
