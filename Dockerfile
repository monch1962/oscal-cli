# oscal-cli — container image (scratch-with-certs variant)
#
# Multi-stage: build a static Go binary in the golang builder, then drop it
# into a `scratch` image — no shell, no package manager, ~24 MB — with the
# CA certificate bundle copied in so HTTPS works (URL ingestion, `fetch`).
#
# Deliberate tradeoffs of `scratch`:
#   - URL ingestion and `fetch`/`apply --mirror` work (CA bundle is copied in).
#   - The generic `legacy --connector pdf` verb does NOT ship its mutool
#     subprocess here, so the out-of-the-box PDF path errors with
#     "mutool not on PATH". PDF extraction is per-use-case anyway (you adapt
#     the connector to each client's layout), so bring a compiled-in
#     extractor if you need PDF in the image; a `scratch` image cannot
#     install mutool at runtime.
#   - No shell: you cannot exec in or debug with tools. `--entrypoint /oscal-cli`
#     is the only way to reach the binary under a different name.
#
# The image isn't a server; oscal-cli reads "-" (stdin) and writes stdout.
# Run it with the container's stdin/stdout piped:
#
#   podman build -t oscal-cli .
#   curl -sL <catalog-url> | podman run -i --rm oscal-cli validate --file -
#   podman run -i --rm oscal-cli matrix --irap --catalog - \
#     < data/shield-ai-catalog.oscal.json
#
# The build toolchain and Go module cache live only in the throwaway builder
# stage; only the binary + CA bundle end up in the final image.

# ---- build stage ----------------------------------------------------------
FROM golang:1.26-alpine AS build
WORKDIR /src

# Resolve dependencies first so a go.mod/go.sum change is the only thing that
# invalidates the module-cache layer.
COPY go.mod go.sum ./
RUN go mod download

# Copy the source and build a small, static, stripped binary.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/oscal-cli \
    ./cmd/oscal-cli

# ---- runtime stage (scratch + CA certs) ------------------------------------
FROM scratch

# The CA bundle comes from the builder image (golang:alpine ships it); copy it
# in so Go's HTTPS client / TLS verifier trusts standard issuers.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/oscal-cli /oscal-cli

# stdin/stdout only; no ports, no volumes, no tty, no shell.
ENTRYPOINT ["/oscal-cli"]