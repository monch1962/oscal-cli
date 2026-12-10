package main

// shared resolve-catalog emission. The CLI (`resolve --format json`) and the
// API (`POST /resolve`) both author the same OSCAL catalog document, so the
// construction lives here once. The catalog carries the NIST-mandatory metadata
// fields (title, version, last-modified, oscal-version) — what the NIST catalog
// JSON Schema requires — and a deterministic uuid, so emitting the same
// assessed list twice is byte-identical.

import (
	"encoding/json"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// resolvedCatalogVersion is the assessed-list baseline version stamped into
// the emitted catalog metadata and uuid. It is part of the deterministic
// identity: bumping it changes the resolved list's identity.
const resolvedCatalogVersion = "2026-12"

// resolvedCatalog builds the OSCAL catalog document wrapping a resolved
// assessed control list. seed is the stable identity for the resolution (the
// profile path on the CLI, the profile document over the API).
func resolvedCatalog(seed string, controls []oscal.Control) oscal.Catalog {
	stamp, err := oscalmeta.Resolve("")
	var lastModified string
	if err == nil {
		lastModified = stamp.LastModified
	} else {
		lastModified = oscalmeta.SentinelLastModified
	}
	return oscal.Catalog{
		Catalog: oscal.CatalogField{
			UUID: oscal.DeriveUUID("resolve", seed, resolvedCatalogVersion),
			Metadata: oscal.Metadata{
				Title:        "Resolved assessed control list",
				Version:      resolvedCatalogVersion,
				LastModified: lastModified,
				OscalVersion: oscalmeta.OscalVersion,
			},
			Controls: controls,
		},
	}
}

// resolvedCatalogJSON renders the resolved catalog as indented JSON.
func resolvedCatalogJSON(seed string, controls []oscal.Control) ([]byte, error) {
	return json.MarshalIndent(resolvedCatalog(seed, controls), "", "  ")
}
