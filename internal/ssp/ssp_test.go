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
		if r.Description == "" {
			t.Errorf("implemented requirement %s has empty description", r.ControlID)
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
