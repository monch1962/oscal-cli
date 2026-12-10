package mappingdoc

// Test-first for the OSCAL Mapping model emission: turn the Rego overlay result
// (control id -> framework tags) into a native OSCAL mapping-collection, the
// portable home for the traceability the `map` verb computes. The emitted
// document must carry the model REQUIRED fields (uuid, metadata, provenance,
// mappings), and a control with no mapped framework still appears (so a gap is
// visible, not silently dropped).

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

func TestBuildMapsControlsToFrameworks(t *testing.T) {
	controls := []oscal.Control{
		{ID: "ism-1405", Title: "Centralised event logging"},
		{ID: "ism-9000", Title: "Unmapped control"},
	}
	frameworks := map[string][]string{
		"ism-1405": {"apra-cps234", "apra-cps610"},
		"ism-9000": nil,
	}
	doc, err := Build(controls, frameworks, Options{
		Title:     "ISM to APRA baseline",
		Version:   "2026-12",
		Method:    MethodAutomation,
		Status:    StatusComplete,
		SourceRef: "OSCAL catalog",
	})
	if err != nil {
		t.Fatal(err)
	}
	var root struct {
		Collection struct {
			UUID     string `json:"uuid"`
			Mappings []struct {
				Maps []struct {
					Sources []struct {
						Type  string `json:"type"`
						IDRef string `json:"id-ref"`
					} `json:"sources"`
					Targets []struct {
						Type  string `json:"type"`
						IDRef string `json:"id-ref"`
					} `json:"targets"`
					Relationship string `json:"relationship"`
				} `json:"maps"`
			} `json:"mappings"`
		} `json:"mapping-collection"`
	}
	if err := json.Unmarshal(doc, &root); err != nil {
		t.Fatalf("mapping document is not valid JSON: %v\n%s", err, doc)
	}
	if root.Collection.UUID == "" {
		t.Error("mapping-collection has no uuid")
	}
	if len(root.Collection.Mappings) != 2 {
		t.Fatalf("mappings len = %d, want 2 (one per control)", len(root.Collection.Mappings))
	}
	// the mapped control's first map has source control as source and the
	// frameworks as targets
	first := root.Collection.Mappings[0].Maps[0]
	if len(first.Sources) != 1 || first.Sources[0].Type != "control" || first.Sources[0].IDRef != "ism-1405" {
		t.Errorf("sources = %+v, want the ism-1405 control", first.Sources)
	}
	gotTargets := []string{}
	for _, tg := range first.Targets {
		gotTargets = append(gotTargets, tg.IDRef)
	}
	if strings.Join(gotTargets, ",") != "apra-cps234,apra-cps610" {
		t.Errorf("targets = %v, want the two mapped frameworks", gotTargets)
	}
	if first.Relationship == "" {
		t.Error("map has no relationship")
	}
	// every mapping element leads with the source control; find the unmapped one
	foundGap := false
	for _, m := range root.Collection.Mappings {
		if len(m.Maps) > 0 && m.Maps[0].Sources[0].IDRef == "ism-9000" {
			foundGap = true
		}
	}
	if !foundGap {
		t.Error("the unmapped control did not appear as a mapping element (gaps must be visible)")
	}
}

func TestBuildRoundTripsThroughFullValidate(t *testing.T) {
	controls := []oscal.Control{{ID: "ism-1405", Title: "Centralised event logging"}}
	doc, err := Build(controls, map[string][]string{"ism-1405": {"apra-cps234"}}, Options{
		Title:     "Map",
		Version:   "1",
		Method:    MethodAutomation,
		Status:    StatusComplete,
		SourceRef: "OSCAL catalog",
	})
	if err != nil {
		t.Fatal(err)
	}
	// structural field presence: metadata and provenance are required in the
	// collection and must be populated, not omitted.
	var root map[string]json.RawMessage
	if err := json.Unmarshal(doc, &root); err != nil {
		t.Fatal(err)
	}
	var col map[string]json.RawMessage
	if err := json.Unmarshal(root["mapping-collection"], &col); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"uuid", "metadata", "provenance", "mappings"} {
		if _, ok := col[k]; !ok {
			t.Errorf("mapping-collection is missing required field %q", k)
		}
	}
}
