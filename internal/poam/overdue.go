package poam

// Reading a POA&M back: which risks are past their deadline, and by how much.

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// OverdueRisk is one late risk, with the facts a client meeting needs.
type OverdueRisk struct {
	ControlID string `json:"control"`
	Owner     string `json:"owner,omitempty"`
	Status    string `json:"status"`
	Severity  string `json:"severity,omitempty"`
	Deadline  string `json:"deadline"` // the date the plan carries, YYYY-MM-DD
	DaysLate  int    `json:"days_late"`
}

// Overdue lists the risks whose deadline has passed and which are not closed,
// most late first. It reads the document rather than an index, because the
// POA&M is the record.
func Overdue(doc []byte, asOf time.Time) ([]OverdueRisk, error) {
	var d struct {
		Plan struct {
			Risks []struct {
				Status   string       `json:"status"`
				Deadline string       `json:"deadline"`
				Props    []oscal.Prop `json:"props"`
			} `json:"risks"`
		} `json:"plan-of-action-and-milestones"`
	}
	if err := json.Unmarshal(doc, &d); err != nil {
		return nil, fmt.Errorf("not an OSCAL document: %w", err)
	}
	if len(d.Plan.Risks) == 0 {
		return nil, fmt.Errorf("not a plan of action and milestones (no risks)")
	}

	var out []OverdueRisk
	day := time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)
	for _, r := range d.Plan.Risks {
		if r.Status == "closed" || r.Deadline == "" {
			continue
		}
		due, ok := parseDeadline(r.Deadline)
		if !ok || !due.Before(day) {
			continue
		}
		control := oscal.PropValue(r.Props, "au:control-id")
		if control == "" {
			// The control id is what the reader acts on; a risk without one is a
			// document this tool did not write, or one edited by hand.
			return nil, fmt.Errorf("a risk has no au:control-id prop, so an overdue one could not be named")
		}
		out = append(out, OverdueRisk{
			ControlID: control,
			Owner:     oscal.PropValue(r.Props, "au:owner"),
			Status:    r.Status,
			Severity:  oscal.PropValue(r.Props, "au:severity"),
			Deadline:  due.Format("2006-01-02"),
			DaysLate:  int(day.Sub(due).Hours() / 24),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].DaysLate != out[j].DaysLate {
			return out[i].DaysLate > out[j].DaysLate
		}
		return out[i].ControlID < out[j].ControlID
	})
	return out, nil
}

func parseDeadline(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
		}
	}
	return time.Time{}, false
}
