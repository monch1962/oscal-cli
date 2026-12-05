// Package report turns an assessment-results document into the model a report
// renderer consumes. The model is the authority: every format (Word, PDF, HTML,
// a Confluence page) is a view of it, so the summary, the exceptions and the
// appendix cannot disagree with each other.
//
// It carries what the assessor recorded and nothing else. No opinion, no
// certification language: a rendered sentence is still the tool speaking.
package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/digest"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// Notice is the fixed sentence every rendered report carries. It is the only
// place in the model where a claim about the assessment is made, and it is a
// disclaimer rather than an assertion.
const Notice = "This report records what an assessor observed from the evidence reviewed. " +
	"It does not certify that the system satisfies the controls, and it is not an accreditation."

// Options is what the caller knows that the document does not.
type Options struct {
	AR       []byte // the assessment-results document
	ARName   string // for error messages
	POAM     []byte // optional plan of action and milestones
	POAMName string
	// Identity, from the engagement. Empty values are omitted from the model
	// rather than invented.
	Client   string
	Marking  string
	Title    string
	Template string // template id, once templates exist
	TplSHA   string // template digest, so a report can name what produced it
}

// Model is the report's data. SchemaVersion lets a renderer refuse a model it
// does not understand instead of rendering half of it.
type Model struct {
	SchemaVersion int  `json:"schema-version"`
	Report        Body `json:"report"`
}

// Body is the report itself.
type Body struct {
	Title      string     `json:"title"`
	Client     string     `json:"client,omitempty"`
	System     string     `json:"system,omitempty"`
	Marking    string     `json:"marking,omitempty"`
	Summary    Summary    `json:"summary"`
	Exceptions []Control  `json:"exceptions"`
	Appendix   []Control  `json:"appendix"`
	Provenance Provenance `json:"provenance"`
	Notice     string     `json:"notice"`
}

// Summary is the counts at the top of the report. Undetermined is scope the
// assessor did not reach — not a pass, and not an omission: it is the column a
// reader should look at when the number is not zero.
type Summary struct {
	Scope        int `json:"scope"`
	Satisfied    int `json:"satisfied"`
	NotSatisfied int `json:"not-satisfied"`
	Undetermined int `json:"undetermined"`
}

// Control is one row of the exceptions table or the appendix.
type Control struct {
	ControlID string   `json:"control-id"`
	Status    string   `json:"status"` // satisfied | not-satisfied | undetermined
	Text      string   `json:"text,omitempty"`
	Remarks   string   `json:"remarks,omitempty"`
	Evidence  []string `json:"evidence,omitempty"`
}

// Provenance records what the report was computed from.
type Provenance struct {
	Generator string    `json:"generator"`
	Renderer  string    `json:"renderer,omitempty"`
	Inputs    []Input   `json:"inputs"`
	Template  *Template `json:"template,omitempty"`
}

// Input is one source document, by digest.
type Input struct {
	Label  string `json:"label"`
	SHA256 string `json:"sha256"`
}

// Template names the layout that produced a rendered document.
type Template struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256,omitempty"`
}

// Build reads the assessment-results document and produces the model.
func Build(o Options) (Model, error) {
	var doc struct {
		AR struct {
			Metadata struct {
				Props []oscal.Prop `json:"props"`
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
					Description string       `json:"description"`
					Props       []oscal.Prop `json:"props"`
					Target      struct {
						TargetID string `json:"target-id"`
						Status   struct {
							State   string `json:"state"`
							Remarks string `json:"remarks"`
						} `json:"status"`
					} `json:"target"`
				} `json:"findings"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(o.AR, &doc); err != nil {
		return Model{}, fmt.Errorf("%s: not an OSCAL document: %w", o.ARName, err)
	}
	if doc.AR.Results == nil {
		return Model{}, fmt.Errorf("%s: not an assessment-results document", o.ARName)
	}

	// Scope first: the appendix is the scope, whatever the findings say.
	scope := map[string]bool{}
	var order []string
	for _, r := range doc.AR.Results {
		for _, sel := range r.ReviewedControls.ControlSelections {
			for _, inc := range sel.IncludeControls {
				if inc.ControlID == "" || scope[inc.ControlID] {
					continue
				}
				scope[inc.ControlID] = true
				order = append(order, inc.ControlID)
			}
		}
	}
	if len(scope) == 0 {
		return Model{}, fmt.Errorf("%s: assessment-results records no reviewed controls, so there is nothing to report", o.ARName)
	}

	// One determination per control. A second finding for the same control is a
	// document defect; take the first and let validate have opinions about it.
	determined := map[string]Control{}
	for _, r := range doc.AR.Results {
		for _, f := range r.Findings {
			id := f.Target.TargetID
			if id == "" || !scope[id] {
				continue
			}
			if _, seen := determined[id]; seen {
				continue
			}
			determined[id] = Control{
				ControlID: id,
				Status:    f.Target.Status.State,
				Text:      firstNonEmpty(oscal.PropValue(f.Props, "au:implementation"), f.Description),
				Remarks:   f.Target.Status.Remarks,
				Evidence:  propValues(f.Props, "au:evidence"),
			}
		}
	}

	sort.Strings(order)
	m := Model{SchemaVersion: 1}
	m.Report = Body{
		Title:   o.Title,
		Client:  o.Client,
		System:  firstNonEmpty(oscal.PropValue(doc.AR.Metadata.Props, "au:system-id"), oscal.PropValue(doc.AR.Metadata.Props, "system-id")),
		Marking: o.Marking,
		Notice:  Notice,
		Provenance: Provenance{
			Generator: oscalmeta.ToolVersion,
			Inputs:    []Input{{Label: "assessment-results", SHA256: digest.Bytes(o.AR)}},
		},
	}
	if o.Template != "" {
		m.Report.Provenance.Template = &Template{ID: o.Template, SHA256: o.TplSHA}
	}
	if len(o.POAM) > 0 {
		m.Report.Provenance.Inputs = append(m.Report.Provenance.Inputs,
			Input{Label: "plan-of-action-and-milestones", SHA256: digest.Bytes(o.POAM)})
	}
	if m.Report.Title == "" {
		if m.Report.System != "" {
			m.Report.Title = "Security assessment — " + m.Report.System
		} else {
			m.Report.Title = "Security assessment report"
		}
	}

	for _, id := range order {
		c, ok := determined[id]
		if !ok {
			c = Control{ControlID: id, Status: "undetermined"}
		}
		m.Report.Appendix = append(m.Report.Appendix, c)
		switch c.Status {
		case "satisfied":
			m.Report.Summary.Satisfied++
		case "not-satisfied":
			m.Report.Summary.NotSatisfied++
		default:
			m.Report.Summary.Undetermined++
		}
		// Only a determination the assessor actually recorded can be an
		// exception. "Undetermined" is counted and listed in the appendix, never
		// presented as a failure: nobody said it failed.
		if c.Status == "not-satisfied" {
			m.Report.Exceptions = append(m.Report.Exceptions, c)
		}
	}
	m.Report.Summary.Scope = len(order)
	return m, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func propValues(props []oscal.Prop, name string) []string {
	var out []string
	for _, p := range props {
		if p.Name == name && strings.TrimSpace(p.Value) != "" {
			out = append(out, p.Value)
		}
	}
	return out
}
