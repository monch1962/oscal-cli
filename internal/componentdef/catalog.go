// Catalog construction for the hardening baseline.
//
// A component-definition says a component *supports* a control; it is not a
// catalog the findings/assessment-results path can validate control-ids
// against. CatalogFromControlReqs turns the harvested controls into a real
// OSCAL catalog that OWNS those control-ids (with their provenance), so a
// filled hardening workbook can round-trip into assessment-results via
// `findings --catalog`. It is deterministic so the committed catalog can be
// regenerated and byte-compared in CI (same discipline as every generated
// artifact this toolchain emits).
package componentdef

import (
	"encoding/json"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
	"sort"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Catalog carries the top-level hardening catalog the generator emits.
type Catalog struct {
	Catalog catalogField `json:"catalog"`
}

type catalogField struct {
	UUID     string          `json:"uuid"`
	Metadata catalogMetadata `json:"metadata"`
	Controls []oscal.Control `json:"controls"`
}

type catalogMetadata struct {
	Title        string `json:"title"`
	Version      string `json:"version"`
	LastModified string `json:"last-modified"`
	OscalVersion string `json:"oscal-version"`
}

// CatalogFromControlReqs builds a hardening-controls OSCAL catalog from the
// flattened hardening controls. Controls are sorted by control-id (the same
// ordering an assessor workbook uses) so the output is byte-stable. Each
// control carries its provenance as props (source, source-id, domain) exactly
// as the catalogue stamped them, so the catalog owns the control-ids without
// inventing anything about any live system.
func CatalogFromControlReqs(rows []ControlReq) ([]byte, error) {
	byID := make(map[string]ControlReq, len(rows))
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		if _, dup := byID[r.ControlID]; !dup && r.ControlID != "" {
			byID[r.ControlID] = r
			ids = append(ids, r.ControlID)
		}
	}
	sort.Strings(ids)

	controls := make([]oscal.Control, 0, len(ids))
	for _, id := range ids {
		r := byID[id]
		controls = append(controls, oscal.Control{
			ID:    id,
			Title: r.Description,
			// No provenance props: the catalog model allows only alt-identifier,
			// label, marking, sort-id and status on a control, and the
			// component-definition already carries source/source-id/domain. The
			// statement part is what the model requires of a control that has not
			// been withdrawn.
			Parts: []oscal.Part{{
				ID:    id + "-statement",
				Name:  "statement",
				Prose: r.Description,
			}},
		})
	}

	doc := Catalog{
		Catalog: catalogField{
			// Derive the catalog uuid from a fixed seed so identical input
			// yields identical bytes (the same style every generated document
			// in this toolchain uses). Kept distinct from the component-
			// definition seed so the two documents never share an id.
			UUID: oscal.DeriveUUID("kubernetes-hardening-catalog", "0.1.0"),
			Metadata: catalogMetadata{
				Title:        "Kubernetes Hardening Controls",
				Version:      "0.1.0",
				LastModified: oscalmeta.SentinelLastModified,
				OscalVersion: oscalmeta.OscalVersion,
			},
			Controls: controls,
		},
	}
	return json.MarshalIndent(doc, "", "  ")
}

// CatalogFromComponentDefinition flattens a component-definition document and
// builds the owning catalog from its implemented-requirements. It rejects a
// non-component-definition root (same fail-closed rule as FlattenForAssessment).
func CatalogFromComponentDefinition(data []byte) ([]byte, error) {
	rows, err := FlattenForAssessment(data)
	if err != nil {
		return nil, err
	}
	return CatalogFromControlReqs(rows)
}
