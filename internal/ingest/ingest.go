// Package ingest loads an ISM OSCAL catalog from a JSON file on disk or a URL.
package ingest

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Catalog reads an OSCAL catalog JSON file and returns the parsed catalog.
func Catalog(path string) (oscal.Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return oscal.Catalog{}, fmt.Errorf("read %s: %w", path, err)
	}
	var c oscal.Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return oscal.Catalog{}, fmt.Errorf("parse %s as OSCAL catalog: %w", path, err)
	}
	return c, nil
}
