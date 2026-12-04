package rollup

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Document is one assessment-results file to summarise.
type Document struct {
	Name string // for error messages and as a tie-break
	Data []byte
}

// Row is one system's position, as far as its assessment-results document says.
type Row struct {
	System       string
	Scope        int // controls the assessment covered
	Satisfied    int
	NotSatisfied int
	Undetermined int // in scope, no determination recorded
	LastModified string
}

// Summarize reads the documents and returns one row per system, sorted. A
// document with no system-id is still summarised — under "(unidentified)" —
// because a portfolio view that refuses to load is worse than one that shows a
// gap. Invalid JSON is an error: that is a broken file, not a missing label.
func Summarize(docs []Document) ([]Row, error) {
	rows := make([]Row, 0, len(docs))
	for _, d := range docs {
		var doc struct {
			AR struct {
				Metadata struct {
					LastModified string                         `json:"last-modified"`
					Props        []struct{ Name, Value string } `json:"props"`
				} `json:"metadata"`
				Results []struct {
					ReviewedControls struct {
						ControlSelections []struct {
							IncludeControls []struct {
								ControlID string `json:"control-id"`
							} `json:"include-controls"`
						} `json:"control-selections"`
					} `json:"reviewed-controls"`
					Findings []struct {
						Target struct {
							Status struct {
								State string `json:"state"`
							} `json:"status"`
						} `json:"target"`
					} `json:"findings"`
				} `json:"results"`
			} `json:"assessment-results"`
		}
		if err := json.Unmarshal(d.Data, &doc); err != nil {
			return nil, fmt.Errorf("%s: not an OSCAL document: %w", d.Name, err)
		}
		if doc.AR.Results == nil {
			return nil, fmt.Errorf("%s: not an assessment-results document", d.Name)
		}

		row := Row{System: "(unidentified)", LastModified: doc.AR.Metadata.LastModified}
		for _, p := range doc.AR.Metadata.Props {
			if p.Name == "system-id" && p.Value != "" {
				row.System = p.Value
			}
		}

		scope := map[string]bool{}
		for _, r := range doc.AR.Results {
			for _, sel := range r.ReviewedControls.ControlSelections {
				for _, c := range sel.IncludeControls {
					if c.ControlID != "" {
						scope[c.ControlID] = true
					}
				}
			}
			for _, f := range r.Findings {
				switch f.Target.Status.State {
				case "satisfied":
					row.Satisfied++
				case "not-satisfied":
					row.NotSatisfied++
				}
			}
		}
		row.Scope = len(scope)
		if n := row.Satisfied + row.NotSatisfied; n <= row.Scope {
			row.Undetermined = row.Scope - n
		}
		rows = append(rows, row)
	}

	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].System != rows[j].System {
			return rows[i].System < rows[j].System
		}
		return strings.TrimSpace(rows[i].System) < strings.TrimSpace(rows[j].System)
	})
	return rows, nil
}
