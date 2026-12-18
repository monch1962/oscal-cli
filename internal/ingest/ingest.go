// Package ingest loads an ISM OSCAL catalog from a JSON file on disk or a URL.
// It supports both the flat control shape and the real ISM's deeply nested
// groups shape (which it flattens into a single control list).
package ingest

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Catalog reads an OSCAL catalog JSON file and returns the parsed catalog with
// its controls flattened to a single slice, regardless of whether the source
// used a flat `controls` array or nested `groups` (the real ISM).
func Catalog(path string) (oscal.Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return oscal.Catalog{}, fmt.Errorf("read %s: %w", path, err)
	}
	return CatalogFromBytes(data)
}

// convertGroups maps the repo's nested ingest.Group representation onto the
// public oscal.Group model, flattening child groups so the public model (a
// single-level group container) still carries every named group the catalog
// declared. Group-shape consumers (the evidence pack) see the group titles
// the profile emitted; deep-nesting consumers keep using FlattenControls.
func convertGroups(groups []Group) []oscal.Group {
	var out []oscal.Group
	var walk func([]Group)
	walk = func(gs []Group) {
		for _, g := range gs {
			out = append(out, oscal.Group{ID: g.ID, Title: g.Title, Controls: g.Controls})
			walk(g.Groups)
		}
	}
	walk(groups)
	return out
}

// CatalogFromBytes parses an OSCAL catalog document from raw JSON and flattens
// nested groups into a single control list.
func CatalogFromBytes(data []byte) (oscal.Catalog, error) {
	var repr catalogRepr
	if err := json.Unmarshal(data, &repr); err != nil {
		return oscal.Catalog{}, fmt.Errorf("parse OSCAL catalog: %w", err)
	}
	return oscal.Catalog{Catalog: oscal.CatalogField{
		UUID:     repr.Catalog.UUID,
		Metadata: repr.Catalog.Metadata,
		Controls: repr.FlattenControls(),
		Groups:   convertGroups(repr.Catalog.Groups),
	}}, nil
}
