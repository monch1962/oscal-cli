package mapping_test

// Integration tests for the SHIPPED overlay policy (data/au_mapping.rego) and
// the AU framework fixture (testdata/controls-au-frameworks.json). The unit
// tests in mapping_test.go use an inline policy; these tests guard the artefact
// the CLI actually evaluates, so a bad rule is caught before it reaches a
// traceability matrix.

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"testing"

	"github.com/monch1962/oscal-cli/internal/mapping"
	"github.com/monch1962/oscal-cli/internal/oscal"
)

func loadShippedPolicy(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../data/au_mapping.rego")
	if err != nil {
		t.Fatalf("read shipped policy: %v", err)
	}
	return string(b)
}

func loadAUFixture(t *testing.T) []oscal.Control {
	t.Helper()
	b, err := os.ReadFile("../../testdata/controls-au-frameworks.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var controls []oscal.Control
	if err := json.Unmarshal(b, &controls); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	return controls
}

// wantFrameworks is the exact expected mapping per control, asserted in
// TestShippedPolicyMapsAdditionalFrameworks. Exact sets (not "contains") because
// an over-mapping is as wrong as a missing one: a control tagged to a framework
// it does not contribute to is an overclaim.

func TestShippedPolicyMapsAdditionalFrameworks(t *testing.T) {
	m, err := mapping.New(loadShippedPolicy(t))
	if err != nil {
		t.Fatalf("compile shipped policy: %v", err)
	}
	got, err := m.All(loadAUFixture(t))
	if err != nil {
		t.Fatalf("map controls: %v", err)
	}

	want := map[string][]string{
		"ism-1637": {"apra-cps230", "apra-cps234", "pspf"},
		"ism-1570": {"apra-cps230", "apra-cps234", "essential-eight", "pspf", "soci-cirmp"},
		"ism-2112": {"pspf", "soci-cirmp"},
		"ism-2001": {"privacy-apps", "pspf"},
		"ism-2002": {"privacy-apps"},
		"ism-2100": {"nsw-csp", "vic-vpdss"},
		"ism-2101": {"qld-is18", "sa-sacsf", "wa-csp"},
		"ism-2102": {"act-csp", "nt-csp", "tas-csp"},
		"ism-2200": {"defence-dspf", "pspf"},
		"ism-2201": {"hosting-certification"},
		"ism-2202": {"my-health-records"},
		"ism-2203": {"digital-id"},
		"ism-2204": {"au-ai-guidance"},
		"ism-2205": {"teqsa"},
		"ism-2206": {"soci-sons"},
		"ism-2207": {"aescsf", "soci-cirmp"},
		"ism-2208": {"cyber-security-act"},
		"ism-2209": {"cyber-security-act"},
		"ism-2210": {"apra-cps230"},
		"ism-2211": {"pspf"},
	}

	for id, exp := range want {
		sort.Strings(exp)
		if !reflect.DeepEqual(got[id], exp) {
			t.Errorf("%s frameworks = %v, want %v", id, got[id], exp)
		}
	}

	// Every overlay the policy claims to support must be reachable by at least
	// one fixture control; otherwise the rule is untested.
	covered := map[string]bool{}
	for _, tags := range got {
		for _, tag := range tags {
			covered[tag] = true
		}
	}
	all := []string{
		"apra-cps234", "soci-cirmp", "pspf", "essential-eight",
		"privacy-apps", "apra-cps230", "cyber-security-act",
		"nsw-csp", "vic-vpdss", "qld-is18", "sa-sacsf", "wa-csp", "tas-csp", "act-csp", "nt-csp",
		"defence-dspf", "hosting-certification", "my-health-records",
		"digital-id", "au-ai-guidance", "teqsa", "soci-sons", "aescsf",
	}
	for _, tag := range all {
		if !covered[tag] {
			t.Errorf("overlay %q is not exercised by any fixture control", tag)
		}
	}
}

func TestShippedPolicyIgnoresEmptyPropValues(t *testing.T) {
	m, err := mapping.New(loadShippedPolicy(t))
	if err != nil {
		t.Fatalf("compile shipped policy: %v", err)
	}
	c := oscal.Control{ID: "ism-empty", Props: []oscal.Prop{
		{Name: "au:privacy", Value: ""},
		{Name: "au:jurisdiction", Value: " , "},
	}}
	got, err := m.FrameworksFor(c)
	if err != nil {
		t.Fatalf("FrameworksFor: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("empty prop values mapped to %v, want none", got)
	}
}
