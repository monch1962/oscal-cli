// Package trend compares two assessment-results documents for the same system.
//
// It answers the only question a client asks second: what changed since last
// time? A control that closed is the evidence an annual reassessment is worth
// paying for; one that reopened is the evidence the fix did not hold. Both are
// invisible in a single document, and invisible again in a portfolio rollup.
package trend

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Row is one control's position across the two snapshots.
type Row struct {
	ControlID string `json:"control-id"`
	// Was and Now are "satisfied", "not-satisfied", or empty when the control was
	// not in that document's scope.
	Was    string `json:"was,omitempty"`
	Now    string `json:"now,omitempty"`
	Change string `json:"change"` // new | dropped | closed | reopened | still-open | still-satisfied
	// Carried from the newer document where it records one, so a reader can see
	// that what closed was serious and that what is still open is still serious.
	Severity string `json:"severity,omitempty"`
	Owner    string `json:"owner,omitempty"`
}

// Summary is the counts a trend report leads with.
type Summary struct {
	Closed         int `json:"closed"`
	Reopened       int `json:"reopened"`
	StillOpen      int `json:"still-open"`
	StillSatisfied int `json:"still-satisfied"`
	New            int `json:"new"`
	Dropped        int `json:"dropped"`
}

// Result is the comparison.
type Result struct {
	Rows    []Row   `json:"rows"`
	Summary Summary `json:"summary"`
}

type snapshot struct {
	state  map[string]string // control-id -> state
	props  map[string]findingProps
	scope  map[string]bool
	counts map[string]int // control-id -> findings seen, to catch duplicates
}

type findingProps struct {
	severity string
	owner    string
}

// Compare reads both documents and classifies every control in either scope.
func Compare(oldDoc, newDoc []byte) (Result, error) {
	before, err := read(oldDoc, "old")
	if err != nil {
		return Result{}, err
	}
	after, err := read(newDoc, "new")
	if err != nil {
		return Result{}, err
	}

	union := map[string]bool{}
	for id := range before.scope {
		union[id] = true
	}
	for id := range after.scope {
		union[id] = true
	}
	ids := make([]string, 0, len(union))
	for id := range union {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	res := Result{Rows: make([]Row, 0, len(ids))}
	for _, id := range ids {
		row := Row{ControlID: id, Was: before.state[id], Now: after.state[id]}
		switch {
		case row.Was == "" && row.Now != "":
			row.Change = "new"
			res.Summary.New++
		case row.Was != "" && row.Now == "":
			row.Change = "dropped"
			res.Summary.Dropped++
		case row.Was == "not-satisfied" && row.Now == "satisfied":
			row.Change = "closed"
			res.Summary.Closed++
		case row.Was == "satisfied" && row.Now == "not-satisfied":
			row.Change = "reopened"
			res.Summary.Reopened++
		case row.Now == "not-satisfied":
			row.Change = "still-open"
			res.Summary.StillOpen++
		case row.Now == "satisfied":
			row.Change = "still-satisfied"
			res.Summary.StillSatisfied++
		default:
			row.Change = "changed"
		}
		if p, ok := after.props[id]; ok {
			row.Severity, row.Owner = p.severity, p.owner
		} else if p, ok := before.props[id]; ok {
			row.Severity, row.Owner = p.severity, p.owner
		}
		res.Rows = append(res.Rows, row)
	}
	return res, nil
}

func read(data []byte, which string) (snapshot, error) {
	var doc struct {
		AR struct {
			Results []struct {
				ReviewedControls struct {
					ControlSelections []struct {
						IncludeControls []struct {
							ControlID string `json:"control-id"`
						} `json:"include-controls"`
					} `json:"control-selections"`
				} `json:"reviewed-controls"`
				Findings []struct {
					Props  []oscal.Prop `json:"props"`
					Target struct {
						TargetID string `json:"target-id"`
						Status   struct {
							State string `json:"state"`
						} `json:"status"`
					} `json:"target"`
				} `json:"findings"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return snapshot{}, fmt.Errorf("%s: not an OSCAL document: %w", which, err)
	}
	if doc.AR.Results == nil {
		return snapshot{}, fmt.Errorf("%s: not an assessment-results document", which)
	}

	s := snapshot{
		state:  map[string]string{},
		props:  map[string]findingProps{},
		scope:  map[string]bool{},
		counts: map[string]int{},
	}
	for _, r := range doc.AR.Results {
		for _, sel := range r.ReviewedControls.ControlSelections {
			for _, inc := range sel.IncludeControls {
				if inc.ControlID != "" {
					s.scope[inc.ControlID] = true
				}
			}
		}
		for _, f := range r.Findings {
			id := f.Target.TargetID
			if id == "" {
				continue
			}
			s.counts[id]++
			if s.counts[id] > 1 {
				return snapshot{}, fmt.Errorf("%s: %s has %d findings; a trend needs one determination per control", which, id, s.counts[id])
			}
			s.state[id] = f.Target.Status.State
			s.props[id] = findingProps{
				severity: oscal.PropValue(f.Props, "au:severity"),
				owner:    oscal.PropValue(f.Props, "au:owner"),
			}
		}
	}
	if len(s.scope) == 0 {
		return snapshot{}, fmt.Errorf("%s: assessment-results records no reviewed controls", which)
	}
	return s, nil
}
