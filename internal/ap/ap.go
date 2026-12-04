// Package ap emits an OSCAL assessment plan: the scope an assessor is asked to
// work to, issued before the workbook goes out.
//
// It deliberately carries only what this toolchain knows: the system, the
// controls in scope, and the security plan being assessed. Tasks, assessment
// platforms and evidence expectations are absent, and the document says so —
// inventing them would assert an assessment design nobody wrote.
package ap

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// Options is everything the plan needs.
type Options struct {
	SystemID   string
	SSPHref    string   // path/URI of the system security plan being assessed
	ControlIDs []string // the assessment scope
	Title      string
	Version    string
	// LastModified is the metadata stamp; empty means the deterministic sentinel.
	LastModified string
}

type document struct {
	Plan plan `json:"assessment-plan"`
}

type plan struct {
	UUID             string             `json:"uuid"`
	Metadata         oscalmeta.Metadata `json:"metadata"`
	ImportSSP        link               `json:"import-ssp"`
	ReviewedControls reviewedControls   `json:"reviewed-controls"`
}

type link struct {
	Href string `json:"href"`
}

type reviewedControls struct {
	Description       string             `json:"description,omitempty"`
	ControlSelections []controlSelection `json:"control-selections"`
}

type controlSelection struct {
	IncludeControls []selectControl `json:"include-controls"`
}

type selectControl struct {
	ControlID string `json:"control-id"`
}

// Build renders the assessment plan. The scope is sorted and de-duplicated so
// the same set of controls is always the same document.
func Build(o Options) ([]byte, error) {
	if strings.TrimSpace(o.SystemID) == "" {
		return nil, errors.New("ap: a plan needs a system id")
	}
	if strings.TrimSpace(o.SSPHref) == "" {
		return nil, errors.New("ap: a plan needs the system security plan it assesses (import-ssp)")
	}
	seen := map[string]bool{}
	ids := make([]string, 0, len(o.ControlIDs))
	for _, id := range o.ControlIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, errors.New("ap: a plan needs at least one control in scope")
	}
	sort.Strings(ids)

	title := o.Title
	if title == "" {
		title = "Assessment plan"
	}
	version := o.Version
	if version == "" {
		version = "1"
	}

	includes := make([]selectControl, 0, len(ids))
	for _, id := range ids {
		includes = append(includes, selectControl{ControlID: id})
	}

	p := plan{
		UUID:      oscal.DeriveUUID("AP", o.SystemID, strings.Join(ids, ",")),
		Metadata:  oscalmeta.NewMetadata(title, version, o.LastModified),
		ImportSSP: link{Href: o.SSPHref},
		ReviewedControls: reviewedControls{
			// The model puts no remarks on the plan itself, and no system-id: the
			// system arrives through import-ssp. The disclosure goes where the
			// model allows prose.
			Description: "Scope only: the controls this assessment covers. No tasks, " +
				"assessment platforms or evidence expectations are recorded, because " +
				"this toolchain does not hold those facts.",
			ControlSelections: []controlSelection{{IncludeControls: includes}},
		},
	}

	return json.MarshalIndent(document{Plan: p}, "", "  ")
}
