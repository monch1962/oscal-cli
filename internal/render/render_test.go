package render_test

import (
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/render"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

func TestRenderTraceabilityMatrix(t *testing.T) {
	c := oscal.Catalog{Catalog: oscal.CatalogField{
		Controls: []oscal.Control{
			{ID: "ism-1637", Title: "asset register", Props: []oscal.Prop{
				{Name: "au:classification", Value: "PROTECTED"},
				{Name: "au:regulator", Value: "asd"},
				{Name: "au:regulator", Value: "apra"},
			}},
			{ID: "ism-1638", Title: "name", Props: []oscal.Prop{
				{Name: "au:classification", Value: "OFFICIAL:Sensitive"},
			}},
		},
	}}
	sel := resolve.Selector{Classification: "PROTECTED"}
	rows := resolve.Apply(c, sel)
	md := render.TraceabilityMatrix(rows)
	for _, want := range []string{"ism-1637", "asset register", "asd", "apra", "|"} {
		if !strings.Contains(md, want) {
			t.Errorf("matrix missing %q", want)
		}
	}
	if strings.Contains(md, "ism-1638") {
		t.Errorf("matrix included out-of-scope control ism-1638")
	}
}

// TestControlListText: the shared resolve text renderer names the count and
// one ID\tTITLE line per control in order. Both the CLI and the REST handler
// emit this, so it must not drift between the two faces of the verb.
func TestControlListText(t *testing.T) {
	out := render.ControlListText([]oscal.Control{
		{ID: "ac-1", Title: "plan"},
		{ID: "ac-3", Title: "respond"},
	})
	want := "resolved 2 controls in the assessed list\n  ac-1\tplan\n  ac-3\trespond\n"
	if out != want {
		t.Errorf("ControlListText mismatch:\n got %q\nwant %q", out, want)
	}
	// empty list still prints the header, not an empty string
	if got := render.ControlListText(nil); got != "resolved 0 controls in the assessed list\n" {
		t.Errorf("empty list header wrong: %q", got)
	}
}

func TestRenderNoControls(t *testing.T) {
	md := render.TraceabilityMatrix(nil)
	if strings.TrimSpace(md) == "" {
		t.Fatal("empty matrix for no controls")
	}
}

func TestMappedTraceabilityMatrix(t *testing.T) {
	controls := []oscal.Control{
		{ID: "ism-1405", Title: "centralised event logging", Props: []oscal.Prop{
			{Name: "au:classification", Value: "PROTECTED"},
			{Name: "au:regulator", Value: "asd, apra"},
		}},
		{ID: "ism-0000", Title: "unmapped control", Props: []oscal.Prop{
			{Name: "au:classification", Value: "PROTECTED"},
		}},
	}
	fw := map[string][]string{"ism-1405": {"essential-eight", "soci-cirmp"}}
	md := render.MappedTraceabilityMatrix(controls, fw)
	// The mapped control renders with its framework tags.
	for _, want := range []string{"ism-1405", "centralised event logging", "PROTECTED", "asd", "apra", "essential-eight", "soci-cirmp"} {
		if !strings.Contains(md, want) {
			t.Errorf("mapped matrix missing %q\n%s", want, md)
		}
	}
	// The unmapped control (no framework tags) is omitted entirely.
	if strings.Contains(md, "ism-0000") {
		t.Errorf("unmapped control should be omitted, got:\n%s", md)
	}
}

func TestMappedTraceabilityMatrixEmpty(t *testing.T) {
	md := render.MappedTraceabilityMatrix(nil, map[string][]string{})
	lines := strings.Split(strings.TrimRight(md, "\n"), "\n")
	if len(lines) != 2 { // header + separator, no rows
		t.Fatalf("want header+separator only, got %d lines:\n%s", len(lines), md)
	}
	if !strings.Contains(lines[0], "Mapped frameworks") {
		t.Errorf("header missing, got:\n%s", md)
	}
}
