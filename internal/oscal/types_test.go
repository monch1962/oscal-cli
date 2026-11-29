package oscal

import (
	"encoding/json"
	"testing"
)

func TestCatalogContainsControls(t *testing.T) {
	in := `{
		"catalog": {
			"uuid": "cat-1",
			"metadata": {"title": "ISM"},
			"controls": [
				{"id": "ism-1637", "title": "outsourced cloud service register", "props": [
					{"name": "au:classification", "value": "PROTECTED"}
				]}
			]
		}
	}`
	var c Catalog
	if err := json.Unmarshal([]byte(in), &c); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(c.Catalog.Controls) != 1 {
		t.Fatalf("want 1 control, got %d", len(c.Catalog.Controls))
	}
	ctl := c.Catalog.Controls[0]
	if ctl.ID != "ism-1637" {
		t.Errorf("id = %q", ctl.ID)
	}
	if got := ctl.Prop("au:classification"); got != "PROTECTED" {
		t.Errorf("au:classification prop = %q", got)
	}
}

func TestControlPropMissing(t *testing.T) {
	ctl := Control{ID: "ism-0000"}
	if got := ctl.Prop("au:classification"); got != "" {
		t.Errorf("want empty for missing prop, got %q", got)
	}
}

func TestPropsValuesReturnsAllOrdered(t *testing.T) {
	ctl := Control{Props: []Prop{
		{Name: "au:regulator", Value: "asd"},
		{Name: "au:regulator", Value: "apra"},
		{Name: "au:regulator", Value: "home-affairs"},
		{Name: "au:classification", Value: "PROTECTED"}, // different prop, must not leak in
	}}
	got := ctl.PropsValues("au:regulator")
	want := []string{"asd", "apra", "home-affairs"}
	if len(got) != len(want) {
		t.Fatalf("PropsValues len = %d, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("PropsValues[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestPropsValuesEmptyForMissing(t *testing.T) {
	ctl := Control{ID: "ism-0000"}
	if got := ctl.PropsValues("au:regulator"); len(got) != 0 {
		t.Errorf("want empty for missing prop, got %v", got)
	}
}

func TestProfilesApplyCollection(t *testing.T) {
	p := Profile{Profile: ProfileField{
		Imports: []Import{{Href: "https://asd.gov.au/ism/protected", Include: "PROTECTED"}},
	}}
	if len(p.Profile.Imports) != 1 {
		t.Fatalf("want 1 import, got %d", len(p.Profile.Imports))
	}
}
