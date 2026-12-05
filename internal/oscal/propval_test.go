package oscal

import "testing"

// Every "is this prop set?" lookup reads the same way, so a caller cannot
// accidentally compare the wire name (no prefix) with the internal one.
func TestPropValue(t *testing.T) {
	props := []Prop{
		{Name: "au:baseline-version", Value: "v2026.09.4"},
		{Name: "source", Value: "CIS"},
		{Name: "au:empty", Value: ""},
	}
	if got := PropValue(props, "au:baseline-version"); got != "v2026.09.4" {
		t.Errorf("PropValue = %q", got)
	}
	if got := PropValue(props, "au:missing"); got != "" {
		t.Errorf("PropValue(missing) = %q, want empty", got)
	}
	if !HasProp(props, "au:baseline-version") {
		t.Error("HasProp said no for a prop that is present")
	}
	if HasProp(props, "au:empty") {
		t.Error("HasProp counted an empty-valued prop as present")
	}
}
