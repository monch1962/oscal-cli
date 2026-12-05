// Package remediate merges a client's remediation response into a plan of action
// and milestones.
//
// The assessment is evidence and does not change; the POA&M is the living record
// and does. Every merge appends a risk-log entry rather than editing history, so
// the document says what happened and when, not just what is true now.
//
// This is not a general OSCAL editor: it reads and rewrites the members this
// toolchain emits, and refuses a document it did not produce.
package remediate

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/poam"
)

// Row is one line of the client's response.
type Row struct {
	ControlID   string
	Status      string // one of the model's six risk statuses
	CompletedOn string // ISO date, required when the status is closed
	Evidence    string // required when the status is closed
	Note        string // what was done; required to reopen
}

// Options is the merge.
type Options struct {
	POAM  []byte
	Stamp string // the merge timestamp (date-time with timezone)
	By    string // who recorded the response, if known
	Rows  []Row
}

// Result says what the merge did, in the order a reader asks.
type Result struct {
	Advanced  []string `json:"advanced,omitempty"`
	Closed    []string `json:"closed,omitempty"`
	Reopened  []string `json:"reopened,omitempty"`
	Unchanged []string `json:"unchanged,omitempty"`
}

// statuses are the model's risk statuses, in the order they progress.
var statuses = []string{"open", "investigating", "remediating", "deviation-requested", "deviation-approved", "closed"}

func rank(s string) (int, bool) {
	for i, v := range statuses {
		if v == s {
			return i, true
		}
	}
	return 0, false
}

// Merge applies the rows and returns the updated document.
func Merge(o Options) ([]byte, Result, error) {
	var res Result

	var doc poam.Document
	if err := json.Unmarshal(o.POAM, &doc); err != nil {
		return nil, res, fmt.Errorf("not an OSCAL document: %w", err)
	}
	p := &doc.Plan
	if len(p.PoamItems) == 0 && len(p.Risks) == 0 {
		return nil, res, fmt.Errorf("not a plan of action and milestones")
	}
	if !oscal.HasProp(p.Metadata.Props, "au:generator") && !oscal.HasProp(p.Metadata.Props, "generator") {
		return nil, res, fmt.Errorf("this plan has no generator record; refusing to merge into a document this tool did not produce")
	}

	byControl, err := riskIndex(p)
	if err != nil {
		return nil, res, err
	}

	changed := false
	for _, row := range o.Rows {
		idx, ok := byControl[row.ControlID]
		if !ok {
			return nil, res, fmt.Errorf("row for %s: the plan carries no risk for that control", row.ControlID)
		}
		r := &p.Risks[idx]
		from := r.Status
		to := strings.TrimSpace(row.Status)
		if _, ok := rank(to); !ok {
			return nil, res, fmt.Errorf("row for %s: unknown status %q (allowed: %s)", row.ControlID, row.Status, strings.Join(statuses, ", "))
		}
		if err := checkTransition(row.ControlID, from, to, row); err != nil {
			return nil, res, err
		}

		end := ""
		if to == "closed" {
			end = poam.ISODate(row.CompletedOn) // required, and checked in checkTransition
		}
		desc := strings.TrimSpace(row.Note)
		if desc == "" {
			desc = "Status changed to " + to + "."
		}
		if last := lastEntry(r); last != nil && last.StatusChange == to && last.Description == desc && last.End == end {
			res.Unchanged = append(res.Unchanged, row.ControlID)
			continue
		}

		entry := poam.RiskLogEntry{
			UUID:         oscal.DeriveUUID("risk-log", r.UUID, to, end, desc),
			Title:        "Status: " + to,
			Description:  desc,
			Start:        o.Stamp,
			End:          end,
			StatusChange: to,
		}
		if row.Evidence != "" {
			entry.Props = append(entry.Props, oscal.Prop{Name: "au:evidence", Value: row.Evidence})
		}
		// logged-by is an array of party uuids in the model, and this toolchain
		// has no parties to point at; the name goes in a prop rather than into a
		// field that means something else.
		if o.By != "" {
			entry.Props = append(entry.Props, oscal.Prop{Name: "au:recorded-by", Value: o.By})
		}
		if r.RiskLog == nil {
			r.RiskLog = &poam.RiskLog{}
		}
		r.RiskLog.Entries = append(r.RiskLog.Entries, entry)
		r.Status = to

		if to == "closed" {
			r.Remediations = append(r.Remediations, poam.Response{
				UUID:        oscal.DeriveUUID("response", r.UUID, "completed", end),
				Lifecycle:   "completed",
				Title:       "Completed " + row.CompletedOn,
				Description: desc,
			})
			res.Closed = append(res.Closed, row.ControlID)
		} else if from == "closed" {
			res.Reopened = append(res.Reopened, row.ControlID)
		} else {
			res.Advanced = append(res.Advanced, row.ControlID)
		}
		changed = true
	}

	if !changed {
		return o.POAM, res, nil
	}
	p.Metadata.LastModified = o.Stamp
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, res, err
	}
	return out, res, nil
}

// checkTransition enforces the rules that make the log trustworthy.
func checkTransition(control, from, to string, row Row) error {
	fromRank, _ := rank(from)
	toRank, _ := rank(to)

	switch to {
	case "open":
		if from == "closed" {
			return fmt.Errorf("row for %s: closed -> open is not a transition; a reopened risk is %q, because somebody is working on it", control, "remediating")
		}
	}
	if from == "closed" && to != "closed" && strings.TrimSpace(row.Note) == "" {
		return fmt.Errorf("row for %s: reopening a closed risk needs a note saying why", control)
	}
	if to == "closed" {
		var missing []string
		if poam.ISODate(row.CompletedOn) == "" {
			missing = append(missing, "completed_on (an ISO date)")
		}
		if strings.TrimSpace(row.Evidence) == "" {
			missing = append(missing, "evidence")
		}
		if len(missing) > 0 {
			return fmt.Errorf("row for %s: closing a risk needs %s", control, strings.Join(missing, " and "))
		}
	}
	if (to == "deviation-requested" || to == "deviation-approved") && strings.TrimSpace(row.Note) == "" {
		return fmt.Errorf("row for %s: %s needs a note; a deviation without a reason is an audit finding of its own", control, to)
	}
	if toRank < fromRank && from != "closed" && !(to == "investigating" || to == "remediating") {
		// Only reopening (from closed) or a deliberate step back to investigating
		// is allowed; the rest would silently downgrade a tracker.
		return fmt.Errorf("row for %s: %s -> %s goes backwards without a reopen", control, from, to)
	}
	return nil
}

func riskIndex(p *poam.Plan) (map[string]int, error) {
	out := map[string]int{}
	byUUID := map[string]int{}
	for i, r := range p.Risks {
		byUUID[r.UUID] = i
	}
	for _, it := range p.PoamItems {
		control := oscal.PropValue(it.Props, "au:control-id")
		if control == "" || len(it.RelatedRisks) == 0 {
			continue
		}
		i, ok := byUUID[it.RelatedRisks[0].RiskUUID]
		if !ok {
			return nil, fmt.Errorf("item for %s points at risk %s, which the plan does not carry", control, it.RelatedRisks[0].RiskUUID)
		}
		out[control] = i
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the plan's items do not identify their controls")
	}
	return out, nil
}

func lastEntry(r *poam.Risk) *poam.RiskLogEntry {
	if r.RiskLog == nil || len(r.RiskLog.Entries) == 0 {
		return nil
	}
	return &r.RiskLog.Entries[len(r.RiskLog.Entries)-1]
}

// ---- the members this package rounds trips ----

// sortedControls keeps result slices in the order the rows arrived, which is the
// workbook's order; it exists so tests can assert without sorting twice.
func sortedControls(rows []Row) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.ControlID)
	}
	sort.Strings(out)
	return out
}
