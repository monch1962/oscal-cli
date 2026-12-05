package ap

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// An assessment plan is what makes the results document's import-ap a reference
// rather than a dead URN: it names the system security plan being assessed and
// the controls in scope, before any workbook goes out.
func TestBuildEmitsAssessmentPlan(t *testing.T) {
	opts := Options{
		SystemID:   "meridian",
		SSPHref:    "./meridian.ssp.json",
		ControlIDs: []string{"ism-0043", "ism-0009"},
	}
	out, err := Build(opts)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var doc struct {
		Plan struct {
			UUID     string `json:"uuid"`
			SystemID string `json:"system-id"`
			Metadata struct {
				Title        string `json:"title"`
				OscalVersion string `json:"oscal-version"`
			} `json:"metadata"`
			ImportSSP struct {
				Href string `json:"href"`
			} `json:"import-ssp"`
			ReviewedControls struct {
				Description       string `json:"description"`
				ControlSelections []struct {
					IncludeControls []struct {
						ControlID string `json:"control-id"`
					} `json:"include-controls"`
				} `json:"control-selections"`
			} `json:"reviewed-controls"`
			Remarks string `json:"remarks"`
		} `json:"assessment-plan"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("emitted document is not JSON: %v", err)
	}
	p := doc.Plan
	if p.UUID == "" {
		t.Error("uuid is empty")
	}
	if p.Metadata.OscalVersion == "" {
		t.Error("metadata.oscal-version is empty")
	}
	if p.ImportSSP.Href != "./meridian.ssp.json" {
		t.Errorf("import-ssp href = %q, want the SSP path verbatim", p.ImportSSP.Href)
	}
	if len(p.ReviewedControls.ControlSelections) != 1 {
		t.Fatalf("control-selections = %d, want 1", len(p.ReviewedControls.ControlSelections))
	}
	var ids []string
	for _, c := range p.ReviewedControls.ControlSelections[0].IncludeControls {
		ids = append(ids, c.ControlID)
	}
	if strings.Join(ids, ",") != "ism-0009,ism-0043" {
		t.Errorf("include-controls = %v, want them sorted", ids)
	}
	if !strings.Contains(p.ReviewedControls.Description, "tasks") {
		t.Errorf("the plan does not disclose what it omits: %q", p.ReviewedControls.Description)
	}
}

// Same scope, same bytes: a plan is a document a pipeline diffs and commits.
func TestBuildIsDeterministic(t *testing.T) {
	o := Options{SystemID: "meridian", SSPHref: "./ssp.json", ControlIDs: []string{"ism-0009", "ism-0043"}}
	a, err := Build(o)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build(o)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("two builds of the same scope differ")
	}
}

// A plan with no scope, or with nothing to import, would be a document asserting
// an assessment that cannot happen.
func TestBuildRequiresSystemScopeAndSSP(t *testing.T) {
	cases := map[string]Options{
		"no system": {SSPHref: "./ssp.json", ControlIDs: []string{"ism-0009"}},
		"no ssp":    {SystemID: "meridian", ControlIDs: []string{"ism-0009"}},
		"no scope":  {SystemID: "meridian", SSPHref: "./ssp.json"},
	}
	for name, o := range cases {
		if _, err := Build(o); err == nil {
			t.Errorf("%s: Build accepted an incomplete plan", name)
		}
	}
}
