package main_test

// map --format oscal emits the OSCAL Mapping model, and that document must
// pass validate --full: the overlay is only portable if it is reference-schema
// conformant. Pinned through the real binary so a future drifter cannot hide.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMapOscalOutputIsConformantMapping(t *testing.T) {
	so, se, code := run(t, []string{
		"map",
		"--controls", fixture("testdata/controls-au-frameworks.json"),
		"--policy", fixture("data/au_mapping.rego"),
		"--format", "oscal",
	}, "")
	if code != 0 {
		t.Fatalf("map --format oscal exit = %d: %s", code, se)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("map --format oscal is not valid JSON: %v\n%s", err, so)
	}
	if _, ok := doc["mapping-collection"]; !ok {
		t.Fatalf("output has no mapping-collection root (want the OSCAL Mapping model):\n%s", so)
	}
	// The emitted document must pass the strict NIST Mapping schema.
	if _, ve, vcode := run(t, []string{"validate", "--file", "-", "--full"}, so); vcode != 0 {
		t.Errorf("map --format oscal failed validate --full (exit %d):\n%s", vcode, ve)
	}
}

func TestMapOscalCarriesFrameworkTargets(t *testing.T) {
	so, se, code := run(t, []string{
		"map",
		"--controls", fixture("testdata/controls-au-frameworks.json"),
		"--policy", fixture("data/au_mapping.rego"),
		"--format", "oscal",
	}, "")
	if code != 0 {
		t.Fatalf("map --format oscal exit = %d: %s", code, se)
	}
	if !strings.Contains(so, "apra-cps234") {
		t.Errorf("mapping output does not carry the APRA CPS 234 tag:\n%s", so)
	}
	if !strings.Contains(so, `"type": "control"`) {
		t.Errorf("mapping output lacks control-typed items:\n%s", so)
	}
}
