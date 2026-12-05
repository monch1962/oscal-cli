// Package poam emits an OSCAL Plan of action and milestones from the findings
// an assessor recorded: one item per control that needs remediation, carrying
// who owns it and when it is due.
package poam

import (
	"encoding/json"
	"fmt"
	"strings"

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
	Severity       string // the client's own rating (may be empty)
	Likelihood     string
	Impact         string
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

type Document struct {
	Plan Plan `json:"plan-of-action-and-milestones"`
}

type Plan struct {
	UUID      string             `json:"uuid"`
	Metadata  oscalmeta.Metadata `json:"metadata"`
	SystemID  *SystemID          `json:"system-id,omitempty"`
	Risks     []Risk             `json:"risks,omitempty"`
	PoamItems []PoamItem         `json:"poam-items"`
}

// Risk is the model's remediation tracker. Emitting it is what makes the POA&M
// a tracker rather than a to-do list: status, deadline, the remediation and —
// once a merge happens — the risk log all live here.
// SystemID is the model's system identification: an object, not a bare string.
type SystemID struct {
	ID string `json:"id"`
}

type Risk struct {
	UUID         string       `json:"uuid"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Statement    string       `json:"statement"`
	Status       string       `json:"status"`
	Deadline     string       `json:"deadline,omitempty"`
	Props        []oscal.Prop `json:"props,omitempty"`
	RiskLog      *RiskLog     `json:"risk-log,omitempty"`
	Remediations []Response   `json:"remediations,omitempty"`
}

type Response struct {
	UUID        string       `json:"uuid"`
	Lifecycle   string       `json:"lifecycle"`
	Title       string       `json:"title"`
	Description string       `json:"description,omitempty"`
	Props       []oscal.Prop `json:"props,omitempty"`
}

type AssociatedRisk struct {
	RiskUUID string `json:"risk-uuid"`
}

type PoamItem struct {
	UUID         string           `json:"uuid"`
	Title        string           `json:"title"`
	Description  string           `json:"description"`
	Props        []oscal.Prop     `json:"props,omitempty"`
	RelatedRisks []AssociatedRisk `json:"related-risks,omitempty"`
	Remarks      string           `json:"remarks,omitempty"`
}

// Build renders the Plan of action and milestones Document. The item set is the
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

	p := Plan{
		UUID:     oscal.DeriveUUID("poam", o.SystemID),
		Metadata: oscalmeta.NewMetadata(title, version, o.LastModified),
	}
	if o.SystemID != "" {
		p.SystemID = &SystemID{ID: o.SystemID}
	}
	// No import-ssp: this toolchain does not author the SSP artefact a href
	// would point at, and a pointer to a URN nobody serves makes a Document that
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

		// The rating is the client's, not ours: it goes on the risk so the
		// Document the client works from can rank its own risks.
		var riskProps []oscal.Prop
		for _, rp := range [][2]string{
			{"au:control-id", it.ControlID},
			{"au:owner", it.Owner},
			{"au:severity", it.Severity},
			{"au:likelihood", it.Likelihood},
			{"au:impact", it.Impact},
		} {
			if rp[1] != "" {
				riskProps = append(riskProps, oscal.Prop{Name: rp[0], Value: rp[1]})
			}
		}

		riskUUID := oscal.DeriveUUID("risk", o.SystemID, it.ControlID)
		var remediationProps []oscal.Prop
		if it.Owner != "" {
			remediationProps = append(remediationProps, oscal.Prop{Name: "au:owner", Value: it.Owner})
		}
		p.Risks = append(p.Risks, Risk{
			UUID:        riskUUID,
			Title:       "Risk: " + it.ControlID,
			Description: desc,
			Statement:   fmt.Sprintf("%s was recorded as %q, which stays a risk to this system until it is remediated. %s", it.ControlID, it.AssessorStatus, it.Finding),
			Status:      "open",
			// A deadline is a date-time with a timezone in the model. Only an ISO
			// date can be promoted to one; "next quarter" stays a prop, because a
			// fabricated instant would be worse than no deadline.
			Deadline: ISODate(it.Due),
			Props:    riskProps,
			Remediations: []Response{{
				UUID:        oscal.DeriveUUID("remediation", o.SystemID, it.ControlID),
				Lifecycle:   "planned",
				Title:       "Remediate " + it.ControlID,
				Description: desc,
				Props:       remediationProps,
			}},
		})

		p.PoamItems = append(p.PoamItems, PoamItem{
			UUID:         oscal.DeriveUUID("poam-item", o.SystemID, it.ControlID),
			Title:        "Remediate " + it.ControlID,
			Description:  desc,
			Props:        props,
			RelatedRisks: []AssociatedRisk{{RiskUUID: riskUUID}},
			Remarks:      it.ControlTitle,
		})
	}

	return json.MarshalIndent(Document{Plan: p}, "", "  ")
}

// ISODate promotes a plain ISO date to the model's date-time, and leaves
// anything else alone: a deadline nobody can parse is a prop, not an instant.
func ISODate(due string) string {
	due = strings.TrimSpace(due)
	if due == "" {
		return ""
	}
	if len(due) == 10 && due[4] == '-' && due[7] == '-' {
		for i, c := range due {
			if i == 4 || i == 7 {
				continue
			}
			if c < '0' || c > '9' {
				return ""
			}
		}
		return due + "T00:00:00Z"
	}
	if strings.Contains(due, "T") {
		return due
	}
	return ""
}

// RiskLog is the append-only history on a risk: who changed it, when, and to
// what. It is written by a merge, never by Build, but it lives on the shared
// type so a document survives a round trip without losing its history.
type RiskLog struct {
	Entries []RiskLogEntry `json:"entries"`
}

// RiskLogEntry is one recorded change to a risk's status.
type RiskLogEntry struct {
	UUID         string       `json:"uuid"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Start        string       `json:"start,omitempty"`
	End          string       `json:"end,omitempty"`
	Props        []oscal.Prop `json:"props,omitempty"`
	StatusChange string       `json:"status-change"`
}
