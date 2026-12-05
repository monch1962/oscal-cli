# Running oscal-cli in a container

`Dockerfile` builds a **scratch-with-certs** image: the static binary dropped
into an empty `scratch` base (~24 MB) with the CA certificate bundle copied
in so HTTPS still works. It is a pipe-friendly CLI (with an opt-in loopback
`serve` verb), so ingest
stdin with `-i` and read results from stdout. The same image is consumed by
both Podman and Docker (they share the OCI format).

## Build

```bash
podman build -t oscal-cli .
# (or `docker build -t oscal-cli .` — the Dockerfile is engine-agnostic)
```

## Use

```bash
# stdin -> stdout, straight through the container (no mount needed)
curl -sL <catalog-url> | podman run -i --rm oscal-cli validate --file -
podman run -i --rm oscal-cli matrix --irap --catalog - \
  < data/shield-ai-catalog.oscal.json

# a local file: mount it read-only, then reference the mount path
podman run -i --rm -v "$PWD/data/shield-ai-catalog.oscal.json:/catalog.json:ro" \
  oscal-cli apply --catalog /catalog.json --classification PROTECTED

# URL ingestion and fetch still work (CA certs are baked in)
podman run -i --rm oscal-cli validate --file https://example.com/catalog.json
podman run -i --rm oscal-cli apply --mirror --classification PROTECTED
```

## What the scratch image does and does not include

- **HTTPS works.** The CA bundle is copied from the build stage, so URL
  ingestion, `fetch` and `apply --mirror` trust standard issuers.
- **No shell, no package manager.** It cannot install anything at runtime
  and you cannot `exec` into it for debugging. `--entrypoint /oscal-cli` is
  the only way to name the binary differently.
- **The PDF connector (`legacy --connector pdf`) is not functional here.**
  The out-of-the-box path shells out to `mutool`, which is not shipped, so
  it fails with `mutool not on PATH`. PDF extraction is per-use-case anyway
  (adapt the connector to each client's layout), so ship a compiled-in
  extractor if you need PDF text in the image. Every other verb is pure Go
  and needs nothing beyond what is copied in.
