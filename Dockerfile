# oscal-cli — container image
#
# Multi-stage: build a static Go binary in the golang builder, then copy it
# into a slim Alpine runtime. mutool (from mupdf-tools) is included so the
# `legacy --connector pdf` path keeps working; every other verb is pure Go and
# needs no runtime packages.
#
# The image isn't a server; oscal-cli is a pipe-friendly CLI. Run it with the
# container's stdin/stdout so it can read "-" (stdin) and write to stdout:
#
#   curl -s <catalog-url> | podman run -i --rm oscal-cli validate --file -
#   podman run -i --rm oscal-cli matrix --irap --catalog - \
#     < data/shield-ai-catalog.oscal.json
#
# Build locally:
#   podman build -t oscal-cli .
#
# Only the binary, mutool and their libs are in the final image; the build
# toolchain and the Go module cache live only in the throwaway builder stage.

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

# ---- runtime stage ---------------------------------------------------------
FROM alpine:3.20
# CA certs so `fetch` (HTTPS to the ASD mirror) and URL ingestion work; mupdf
# provides mutool for the PDF connector.
RUN apk add --no-cache ca-certificates mupdf-tools

COPY --from=build /out/oscal-cli /usr/local/bin/oscal-cli

# stdin/stdout only; no ports, no volumes, no tty.
ENTRYPOINT ["/usr/local/bin/oscal-cli"]