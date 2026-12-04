// Test-first for the oscal-cli ssp verb: emit an OSCAL System Security Plan
// from a control inventory, closing the catalog -> profile -> SSP spine.
package ssp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

func testControls() []oscal.Control {
	return []oscal.Control{
		{ID: "ism-1405", Title: "A centralised event logging facility is implemented",
			Props: []oscal.Prop{{Name: "au:classification", Value: "PROTECTED"}}},
		{ID: "ism-1508", Title: "Privileged access is limited to duties",
			Props: []oscal.Prop{{Name: "au:regulator", Value: "asd, apra"}}},
	}
}

func TestBuildProducesValidSSPJSON(t *testing.T) {
	got, err := Build(testControls(), Options{SystemID: "meridian-prod", Title: "Meridian Core Banking", Version: "1.0", Profile: "#ISM_PROTECTED"})
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	var d Document
	if err := json.Unmarshal(got, &d); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if d.SystemSecurityPlan.UUID == "" {
		t.Error("missing system-security-plan.uuid")
	}
	if d.SystemSecurityPlan.Metadata.Title != "Meridian Core Banking" {
		t.Errorf("title = %q, want Meridian Core Banking", d.SystemSecurityPlan.Metadata.Title)
	}
	if d.SystemSecurityPlan.ImportProfile.Href != "#ISM_PROTECTED" {
		t.Errorf("import-profile href = %q, want #ISM_PROTECTED", d.SystemSecurityPlan.ImportProfile.Href)
	}
	if len(d.SystemSecurityPlan.ControlImplementation.ImplementedRequirements) != 2 {
		t.Errorf("implemented-requirements len = %d, want 2", len(d.SystemSecurityPlan.ControlImplementation.ImplementedRequirements))
	}
}

func TestControlsBecomeImplementedRequirements(t *testing.T) {
	got, err := Build(testControls(), Options{SystemID: "meridian-prod", Profile: "#ISM_PROTECTED"})
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	var d Document
	if err := json.Unmarshal(got, &d); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, r := range d.SystemSecurityPlan.ControlImplementation.ImplementedRequirements {
		seen[r.ControlID] = true
		if r.UUID == "" {
			t.Errorf("implemented requirement %s has no uuid", r.ControlID)
		}
		if r.Remarks == "" {
			t.Errorf("implemented requirement %s lost the control text", r.ControlID)
		}
	}
	for _, id := range []string{"ism-1405", "ism-1508"} {
		if !seen[id] {
			t.Errorf("implemented requirement for %s missing", id)
		}
	}
}

func TestBuildIsDeterministic(t *testing.T) {
	a, err := Build(testControls(), Options{SystemID: "meridian-prod", Title: "Meridian Core Banking", Version: "1.0", Profile: "#ISM_PROTECTED"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build(testControls(), Options{SystemID: "meridian-prod", Title: "Meridian Core Banking", Version: "1.0", Profile: "#ISM_PROTECTED"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("Build output is not reproducible for identical inputs")
	}
}

func TestRequiresSystemID(t *testing.T) {
	if _, err := Build(testControls(), Options{Title: "Meridian", Profile: "#ISM_PROTECTED"}); err == nil {
		t.Error("expected error when SystemID is empty")
	}
}

func TestSystemComponentsEmitNamedAssets(t *testing.T) {
	comps := []Component{
		{UUID: "c1f0e0b0-0000-4000-8000-000000000001", Type: "service", Title: "core-bank-db"},
		{UUID: "c1f0e0b0-0000-4000-8000-000000000002", Type: "service", Title: "api-gateway"},
	}
	got, err := Build(testControls(), Options{SystemID: "meridian-prod", Profile: "#ISM_PROTECTED", Components: comps})
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	var d Document
	if err := json.Unmarshal(got, &d); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	// The system itself is always a component (every implemented-requirement must
	// name one), then the named assets the caller supplied.
	gotComps := d.SystemSecurityPlan.SystemImplementation.Components
	if len(gotComps) != 3 {
		t.Fatalf("components len = %d, want 3 (system + 2 assets)", len(gotComps))
	}
	if gotComps[0].Type != "this-system" {
		t.Errorf("component[0] type = %q, want this-system", gotComps[0].Type)
	}
	gotComps = gotComps[1:]
	want := map[string]string{
		"core-bank-db": "c1f0e0b0-0000-4000-8000-000000000001",
		"api-gateway":  "c1f0e0b0-0000-4000-8000-000000000002",
	}
	for _, c := range gotComps {
		if want[c.Title] == "" {
			t.Errorf("unexpected component title %q", c.Title)
		}
		if c.UUID != want[c.Title] {
			t.Errorf("component %q uuid = %q, want %q", c.Title, c.UUID, want[c.Title])
		}
		if c.Status.State != "under-development" {
			t.Errorf("component %q status = %q, want under-development", c.Title, c.Status.State)
		}
	}
}

// TestNoComponentsFallsBackToTheSystemItself pins the schema requirement that
// system-implementation carries at least one component. An empty boundary is not
// expressible in OSCAL, so the system itself is the honest minimum — typed
// this-system, with a planned status (a plan never asserts it is running).
func TestNoComponentsFallsBackToTheSystemItself(t *testing.T) {
	got, err := Build(testControls(), Options{SystemID: "meridian-prod", Profile: "#ISM_PROTECTED"})
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	var d Document
	if err := json.Unmarshal(got, &d); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	comps := d.SystemSecurityPlan.SystemImplementation.Components
	if len(comps) != 1 {
		t.Fatalf("components len = %d, want 1 (the system itself)", len(comps))
	}
	if comps[0].Type != "this-system" || comps[0].Title != "meridian-prod" {
		t.Errorf("fallback component = %+v, want the system itself", comps[0])
	}
	if comps[0].Status.State != "under-development" {
		t.Errorf("status = %q, want under-development", comps[0].Status.State)
	}
}

func TestComponentCarriesOSCALProps(t *testing.T) {
	comps := []Component{
		{
			UUID:  "c1f0e0b0-0000-4000-8000-000000000001",
			Type:  "service",
			Title: "core-bank-db",
			Props: []oscal.Prop{
				{Name: "terraform-address", Value: "module.rds.aws_db_instance.main"},
			},
		},
	}
	got, err := Build(testControls(), Options{SystemID: "meridian-prod", Profile: "#ISM_PROTECTED", Components: comps})
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	if !strings.Contains(string(got), "terraform-address") {
		t.Errorf("provenance prop missing from emitted SSP:\n%s", got)
	}
}

func TestComponentWithoutPropsHasNoPropsKey(t *testing.T) {
	comps := []Component{{UUID: "c1f0e0b0-0000-4000-8000-000000000001", Type: "service", Title: "plain"}}
	got, err := Build(testControls(), Options{SystemID: "meridian-prod", Profile: "#ISM_PROTECTED", Components: comps})
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	var d Document
	if err := json.Unmarshal(got, &d); err != nil {
		t.Fatal(err)
	}
	c := d.SystemSecurityPlan.SystemImplementation.Components[0]
	if len(c.Props) != 0 {
		t.Fatalf("empty props must be omitted, got %v", c.Props)
	}
	if strings.Contains(string(got), `"props": null`) {
		t.Errorf("props must not serialize as null when absent:\n%s", got)
	}
}

func TestTextIncludesSystemAndControls(t *testing.T) {
	data, err := Build(testControls(), Options{SystemID: "meridian-prod", Title: "Meridian Core Banking", Version: "1.0", Profile: "#ISM_PROTECTED"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Text(data)
	if err != nil {
		t.Fatalf("Text error: %v", err)
	}
	for _, want := range []string{"Meridian Core Banking", "ism-1405", "ism-1508", "#ISM_PROTECTED"} {
		if !strings.Contains(out, want) {
			t.Errorf("text output missing %q", want)
		}
	}
}

// An SSP has to record which baseline revision it was built against, or nobody
// can tell when the ISM moved on and the plan went stale.
func TestSSPRecordsTheBaselineVersion(t *testing.T) {
	out, err := Build(testControls(), Options{
		SystemID:        "meridian-prod",
		Profile:         "#ISM_PROTECTED",
		BaselineVersion: "v2026.09.4",
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		SSP struct {
			Metadata struct {
				Props []struct {
					Name  string `json:"name"`
					NS    string `json:"ns"`
					Value string `json:"value"`
				} `json:"props"`
			} `json:"metadata"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	var got struct{ ns, value string }
	for _, p := range doc.SSP.Metadata.Props {
		if p.Name == "baseline-version" {
			got = struct{ ns, value string }{p.NS, p.Value}
		}
	}
	if got.value != "v2026.09.4" {
		t.Fatalf("baseline-version prop = %q, want v2026.09.4 (props: %+v)", got.value, doc.SSP.Metadata.Props)
	}
	if got.ns == "" {
		t.Error("baseline-version prop has no namespace, so it is indistinguishable from someone else's prop")
	}
}

// Without the flag the document is byte-identical to what it emitted before the
// feature: adding a baseline stamp must not move the committed samples.
func TestSSPWithoutBaselineVersionIsUnchanged(t *testing.T) {
	a, err := Build(testControls(), Options{SystemID: "meridian-prod", Profile: "#ISM_PROTECTED"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a), "baseline-version") {
		t.Error("an SSP built without --baseline-version carries a baseline-version prop")
	}
}
