package main

// The findings pipeline, shared by the CLI and the HTTP surface.
//
// It lives here rather than inside either caller because the two must agree
// about what an assessment-results document may contain. They did not: the CLI
// rejected workbook rows outside the plan's scope and the API accepted them, so
// the same workbook produced a compliant document through one door and a scope
// breach through the other.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/ar"
	"github.com/monch1962/oscal-cli/internal/findingsxlsx"
	"github.com/monch1962/oscal-cli/internal/ingest"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/poam"
)

// findingsInput is everything the pipeline needs, as bytes: both callers have
// already resolved their own transport (paths, URLs, stdin, base64).
type findingsInput struct {
	Catalog  []byte // raw OSCAL catalogue, or
	Controls []byte // a control array
	Workbook []byte
	// WorkbookName names the workbook in errors; it is not a path here.
	WorkbookName string

	System  string
	Title   string
	Version string
	Stamp   string

	// Plan is the assessment plan the workbook answers. It sets import-ap (via
	// PlanHref) and constrains the rows; SSP is only needed when ExcludeInherited
	// is set.
	Plan             []byte
	PlanHref         string
	SSP              []byte
	ExcludeInherited bool

	// EvidenceDir is a CLI-only affordance: the API has no filesystem to read.
	EvidenceDir string

	// Inputs are the digests the results record of what they were computed from.
	Inputs []ar.InputDigest

	POAM bool
}

// findingsResult is what both callers render: the document, a text summary, and
// the notes the CLI prints to stderr.
type findingsResult struct {
	Document []byte
	Text     string
	Notes    []string
}

// runFindings is the one implementation of workbook -> assessment-results (or
// plan of action and milestones).
func runFindings(in findingsInput) (findingsResult, error) {
	mu, err := inventoryFrom(in.Catalog, in.Controls)
	if err != nil {
		return findingsResult{}, err
	}
	rows, err := findingsxlsx.Extract(in.Workbook, in.WorkbookName)
	if err != nil {
		return findingsResult{}, err
	}

	var res findingsResult
	if in.ExcludeInherited {
		if len(in.SSP) == 0 {
			return findingsResult{}, fmt.Errorf("--exclude-inherited needs the system security plan that records inheritance")
		}
		inherited, err := inheritedControlsBytes(in.SSP)
		if err != nil {
			return findingsResult{}, err
		}
		kept := rows[:0]
		var dropped []string
		for _, f := range rows {
			if inherited[f.ControlID] {
				dropped = append(dropped, f.ControlID)
				continue
			}
			kept = append(kept, f)
		}
		rows = kept
		if len(dropped) > 0 {
			res.Notes = append(res.Notes,
				fmt.Sprintf("excluded %d inherited control(s): %s", len(dropped), strings.Join(dropped, ", ")))
		}
	}

	if len(in.Plan) > 0 {
		scope, err := planScopeBytes(in.Plan, in.PlanHref)
		if err != nil {
			return findingsResult{}, err
		}
		var outside []string
		for _, f := range rows {
			if !scope[f.ControlID] {
				outside = append(outside, f.ControlID)
			}
		}
		if len(outside) > 0 {
			sort.Strings(outside)
			return findingsResult{}, fmt.Errorf("workbook rows outside the plan's scope: %s", strings.Join(outside, ", "))
		}
	}

	var hashes map[string]ar.EvidenceHash
	if in.EvidenceDir != "" {
		if hashes, err = hashEvidence(in.EvidenceDir, rows); err != nil {
			return findingsResult{}, err
		}
	}

	opts := ar.Options{
		SystemUUID:     in.System,
		ControlUUIDs:   mu,
		ControlIDs:     idsOf(mu),
		Title:          in.Title,
		Version:        in.Version,
		ImportAP:       in.PlanHref,
		Findings:       rows,
		LastModified:   in.Stamp,
		Start:          in.Stamp,
		EvidenceHashes: hashes,
		Inputs:         in.Inputs,
	}
	var text strings.Builder
	writeFindingsText(&text, rows)
	res.Text = text.String()

	if in.POAM {
		doc, err := poam.Build(poam.Options{
			SystemID:              in.System,
			Title:                 in.Title,
			Version:               in.Version,
			LastModified:          in.Stamp,
			AssessmentResultsUUID: ar.UUID(opts),
			Items:                 remediationItems(rows),
		})
		if err != nil {
			return findingsResult{}, err
		}
		res.Document = doc
		return res, nil
	}

	doc, err := ar.Assemble(opts)
	if err != nil {
		return findingsResult{}, err
	}
	res.Document = doc
	return res, nil
}

// inventoryFrom builds the id set Assemble validates against, from either form
// of inventory.
func inventoryFrom(catalog, controls []byte) (map[string]string, error) {
	mu := map[string]string{}
	switch {
	case len(catalog) > 0:
		cat, err := ingest.CatalogFromBytes(catalog)
		if err != nil {
			return nil, err
		}
		for _, c := range cat.Catalog.Controls {
			mu[c.ID] = c.ID
		}
	case len(controls) > 0:
		var cs []oscal.Control
		if err := json.Unmarshal(controls, &cs); err != nil {
			return nil, fmt.Errorf("controls are not a JSON array: %w", err)
		}
		for _, c := range cs {
			mu[c.ID] = c.ID
		}
	default:
		return nil, fmt.Errorf("need a catalogue or a control list")
	}
	return mu, nil
}

// planScopeBytes reads the controls an assessment plan puts in scope.
func planScopeBytes(data []byte, name string) (map[string]bool, error) {
	var doc struct {
		Plan struct {
			ReviewedControls struct {
				ControlSelections []struct {
					IncludeControls []struct {
						ControlID string `json:"control-id"`
					} `json:"include-controls"`
				} `json:"control-selections"`
			} `json:"reviewed-controls"`
		} `json:"assessment-plan"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("plan is not JSON: %w", err)
	}
	scope := map[string]bool{}
	for _, sel := range doc.Plan.ReviewedControls.ControlSelections {
		for _, c := range sel.IncludeControls {
			if c.ControlID != "" {
				scope[c.ControlID] = true
			}
		}
	}
	if len(scope) == 0 {
		return nil, fmt.Errorf("plan %s carries no controls in scope", name)
	}
	return scope, nil
}

// inheritedControlsBytes reads the controls an SSP records as inherited.
func inheritedControlsBytes(data []byte) (map[string]bool, error) {
	var doc struct {
		SSP struct {
			CI struct {
				ImplementedRequirements []struct {
					ControlID    string `json:"control-id"`
					ByComponents []struct {
						Props []oscal.Prop `json:"props"`
					} `json:"by-components"`
				} `json:"implemented-requirements"`
			} `json:"control-implementation"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("ssp is not JSON: %w", err)
	}
	out := map[string]bool{}
	for _, r := range doc.SSP.CI.ImplementedRequirements {
		for _, bc := range r.ByComponents {
			if oscal.HasProp(bc.Props, "au:inheritance") {
				out[r.ControlID] = true
			}
		}
	}
	return out, nil
}
