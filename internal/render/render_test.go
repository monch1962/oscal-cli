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

func TestRenderNoControls(t *testing.T) {
	md := render.TraceabilityMatrix(nil)
	if strings.TrimSpace(md) == "" {
		t.Fatal("empty matrix for no controls")
	}
}
