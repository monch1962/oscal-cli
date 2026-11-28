package render_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/render"
)

func TestControlsJSON(t *testing.T) {
	controls := []oscal.Control{
		{ID: "ism-1637", Title: "asset register"},
		{ID: "ism-1638", Title: "name"},
	}
	data, err := render.ControlsJSON(controls)
	if err != nil {
		t.Fatalf("ControlsJSON: %v", err)
	}
	var got []map[string]string
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len rows = %d, want 2", len(got))
	}
	if got[0]["id"] != "ism-1637" || got[0]["title"] != "asset register" {
		t.Errorf("row0 = %v", got[0])
	}
}

func TestMatrixJSONIncludesPropsAndFrameworks(t *testing.T) {
	controls := []oscal.Control{
		{
			ID:    "ism-1637",
			Title: "asset register",
			Props: []oscal.Prop{
				{Name: "au:classification", Value: "PROTECTED"},
				{Name: "au:essential-eight", Value: "ML2"},
				{Name: "au:regulator", Value: "asd, apra"},
			},
		},
		{
			ID:    "ism-1638",
			Title: "name",
			Props: []oscal.Prop{
				{Name: "au:classification", Value: "OFFICIAL:Sensitive"},
			},
		},
	}
	frameworks := map[string][]string{
		"ism-1637": {"apra-cps234", "pspf"},
	}
	data, err := render.MatrixJSON(controls, frameworks)
	if err != nil {
		t.Fatalf("MatrixJSON: %v", err)
	}
	var got []map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len rows = %d, want 2", len(got))
	}
	m := got[0]
	if m["id"] != "ism-1637" {
		t.Errorf("id = %v", m["id"])
	}
	if m["classification"] != "PROTECTED" || m["essential_eight"] != "ML2" {
		t.Errorf("props = %v/%v", m["classification"], m["essential_eight"])
	}
	regs, _ := m["regulators"].([]interface{})
	if len(regs) != 2 {
		t.Errorf("regulators = %v, want 2 entries", m["regulators"])
	}
	fw, _ := m["mapped_frameworks"].([]interface{})
	if len(fw) != 2 {
		t.Errorf("mapped_frameworks = %v, want 2", m["mapped_frameworks"])
	}
	// control with no mapped frameworks gets an empty slice, not omitted keys
	m2 := got[1]
	if v, _ := m2["mapped_frameworks"].([]interface{}); len(v) != 0 {
		t.Errorf("ism-1638 mapped_frameworks = %v, want empty", m2["mapped_frameworks"])
	}
}

func TestMatrixCSV(t *testing.T) {
	controls := []oscal.Control{
		{ID: "ism-1637", Title: "asset register", Props: []oscal.Prop{
			{Name: "au:classification", Value: "PROTECTED"},
			{Name: "au:regulator", Value: "asd, apra"},
		}},
	}
	frameworks := map[string][]string{"ism-1637": {"apra-cps234"}}
	csv := render.MatrixCSV(controls, frameworks)
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if len(lines) != 2 {
		t.Fatalf("csv lines = %d, want header + 1 row:\n%s", len(lines), csv)
	}
	if !strings.Contains(lines[0], "id") || !strings.Contains(lines[0], "mapped_frameworks") {
		t.Errorf("header = %q", lines[0])
	}
	if !strings.Contains(lines[1], "ism-1637") || !strings.Contains(lines[1], "apra-cps234") {
		t.Errorf("row = %q", lines[1])
	}
}
