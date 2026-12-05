// Package poam emits an OSCAL plan of action and milestones from the findings
// an assessor recorded: one item per control that needs remediation, carrying
// who owns it and when it is due.
package poam

import (
	"encoding/json"
	"fmt"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// Item is one remediation: a control the assessor did not find satisfied.
type Item struct {
	ControlID      string // e.g. ism-0043
	ControlTitle   string // the control's own title, for context
	AssessorStatus string // the assessor's wording, e.g. "Not Satisfied"
	Finding        string // what the assessor recorded as wrong
	Evidence       string // the artefact the finding rests on
	Owner          string // who is expected to fix it (may be empty)
	Due            string // when it is due, ISO date (may be empty)
}

// Options is everything Build needs.
type Options struct {
	SystemID              string
	Title                 string
	Version               string
	LastModified          string
	AssessmentResultsUUID string // the AR these items came from, for traceability
	Items                 []Item
}

type document struct {
	Plan plan `json:"plan-of-action-and-milestones"`
}

type plan struct {
	UUID      string             `json:"uuid"`
	Metadata  oscalmeta.Metadata `json:"metadata"`
	SystemID  string             `json:"system-id,omitempty"`
	PoamItems []poamItem         `json:"poam-items"`
}

type poamItem struct {
	UUID        string       `json:"uuid"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Props       []oscal.Prop `json:"props,omitempty"`
	Remarks     string       `json:"remarks,omitempty"`
}

// Build renders the plan of action and milestones document. The item set is the
// caller's: this package does not decide what needs remediation, it records what
// the assessor found and who is expected to act on it.
func Build(o Options) ([]byte, error) {
	title := o.Title
	if title == "" {
		title = "Plan of action and milestones"
	}
	version := o.Version
	if version == "" {
		version = "1"
	}

	p := plan{
		UUID:     oscal.DeriveUUID("poam", o.SystemID),
		Metadata: oscalmeta.NewMetadata(title, version, o.LastModified),
		SystemID: o.SystemID,
	}
	// No import-ssp: this toolchain does not author the SSP artefact a href
	// would point at, and a pointer to a URN nobody serves makes a document that
	// cannot be validated or followed. system-id carries the identity instead.

	for _, it := range o.Items {
		desc := it.Finding
		if desc == "" {
			// A remediation item with no description would be a ticket with no
			// content. Say what is known rather than leaving the field empty.
			desc = fmt.Sprintf("Remediation required for %s (assessor recorded %q).", it.ControlID, it.AssessorStatus)
		}
		props := make([]oscal.Prop, 0, 6)
		add := func(name, value string) {
			if value != "" {
				props = append(props, oscal.Prop{Name: name, Value: value})
			}
		}
		// Namespaced for the same reason as the finding props: these are ours, and
		// an un-namespaced prop name is constrained by the model.
		add("au:control-id", it.ControlID)
		add("au:assessor-status", it.AssessorStatus)
		add("au:owner", it.Owner)
		add("au:due", it.Due)
		add("au:evidence", it.Evidence)
		add("au:assessment-results-uuid", o.AssessmentResultsUUID)

		p.PoamItems = append(p.PoamItems, poamItem{
			UUID:        oscal.DeriveUUID("poam-item", o.SystemID, it.ControlID),
			Title:       "Remediate " + it.ControlID,
			Description: desc,
			Props:       props,
			Remarks:     it.ControlTitle,
		})
	}

	return json.MarshalIndent(document{Plan: p}, "", "  ")
}
