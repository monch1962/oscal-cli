// Machine-readable rendering: JSON and CSV variants of the traceability
// matrix and control listings, so the CLI can be piped into GRC tooling,
// CI checks, and dashboards rather than only shown to a person.
package render

import (
	"encoding/csv"
	"encoding/json"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Row is one machine-readable traceability row: an ISM control plus its AU
// props and the frameworks it maps to.
type Row struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Classification   string   `json:"classification"`
	EssentialEight   string   `json:"essential_eight"`
	Sector           string   `json:"sector"`
	Regulators       []string `json:"regulators"`
	MappedFrameworks []string `json:"mapped_frameworks"`
}

// ControlsJSON renders a control array as a JSON list of {id, title} pairs,
// for the apply verb piped into tooling.
func ControlsJSON(controls []oscal.Control) ([]byte, error) {
	type row struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	rows := make([]row, 0, len(controls))
	for _, c := range controls {
		rows = append(rows, row{c.ID, c.Title})
	}
	return json.MarshalIndent(rows, "", "  ")
}

// MatrixJSON renders traceability rows (sorted by control ID) as JSON. The
// frameworks map is control ID -> mapped framework tags; missing controls
// yield an empty mapped_frameworks slice.
func MatrixJSON(controls []oscal.Control, frameworks map[string][]string) ([]byte, error) {
	return json.MarshalIndent(matrixRows(controls, frameworks), "", "  ")
}

// MatrixCSV renders traceability rows as RFC-4180 CSV, one row per control,
// with a quoted list column for regulators and mapped frameworks.
func MatrixCSV(controls []oscal.Control, frameworks map[string][]string) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"id", "title", "classification", "essential_eight", "sector", "regulators", "mapped_frameworks"})
	for _, r := range matrixRows(controls, frameworks) {
		_ = w.Write([]string{
			r.ID,
			r.Title,
			r.Classification,
			r.EssentialEight,
			r.Sector,
			strings.Join(r.Regulators, "; "),
			strings.Join(r.MappedFrameworks, "; "),
		})
	}
	w.Flush()
	return b.String()
}

func matrixRows(controls []oscal.Control, frameworks map[string][]string) []Row {
	sorted := append([]oscal.Control(nil), controls...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	rows := make([]Row, 0, len(sorted))
	for _, c := range sorted {
		fw := frameworks[c.ID]
		if fw == nil {
			fw = []string{}
		}
		rows = append(rows, Row{
			ID:               c.ID,
			Title:            c.Title,
			Classification:   c.Prop("au:classification"),
			EssentialEight:   c.Prop("au:essential-eight"),
			Sector:           c.Prop("au:sector"),
			Regulators:       splitValues(c, "au:regulator"),
			MappedFrameworks: fw,
		})
	}
	return rows
}

// splitValues returns the individual values of a comma-joined multi-valued
// prop (e.g. au:regulator = "asd, apra" -> ["asd", "apra"]), deduplicated and
// in stable order.
func splitValues(c oscal.Control, name string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range c.PropsValues(name) {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part != "" && !seen[part] {
				seen[part] = true
				out = append(out, part)
			}
		}
	}
	sort.Strings(out)
	return out
}
