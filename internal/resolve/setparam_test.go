package resolve_test

import (
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

// A parameter in a control is modelled as a part with name=="param",
// id==param-id, prose==the set value. set-parameters replaces the prose at
// resolution with the configured value. The schema field is "values" (array).
func paramPart(id, val string) oscal.Part {
	return oscal.Part{ID: id, Name: "param", Prose: val}
}

func TestResolveSetParametersOverridesValue(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				SetParameters: []resolve.SetParameter{
					{ParamID: "p1", Values: []string{"42"}},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{
			ID:    "c1",
			Parts: []oscal.Part{paramPart("p1", "placeholder")},
		}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	got := ""
	for _, pt := range res[0].Parts {
		if pt.ID == "p1" {
			got = pt.Prose
		}
	}
	if got != "42" {
		t.Errorf("set-parameters did not set p1 = 42, got %q", got)
	}
}

func TestResolveSetParametersLeavesUnsetParamsAlone(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				SetParameters: []resolve.SetParameter{{ParamID: "p1", Values: []string{"x"}}},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{
			ID: "c1",
			Parts: []oscal.Part{
				paramPart("p1", "placeholder"),
				paramPart("p2", "untouched"),
			},
		}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	for _, pt := range res[0].Parts {
		if pt.ID == "p2" && pt.Prose != "untouched" {
			t.Errorf("set-parameters touched p2: %q", pt.Prose)
		}
	}
}

func TestResolveSetParametersAppliesAcrossImports(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "a.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
				{Href: "b.json", Include: []*resolve.Select{{WithIDs: []string{"c9"}}}},
			},
			Modify: &resolve.Modify{
				SetParameters: []resolve.SetParameter{{ParamID: "shared", Values: []string{"Y"}}},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"a.json": makeDoc(oscal.Control{ID: "c1", Parts: []oscal.Part{paramPart("shared", "old")}}),
		"b.json": makeDoc(oscal.Control{ID: "c9", Parts: []oscal.Part{paramPart("shared", "old")}}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	// same param-id set once must propagate to the param wherever it appears
	count := 0
	for _, c := range res {
		for _, pt := range c.Parts {
			if pt.ID == "shared" && pt.Prose == "Y" {
				count++
			}
		}
	}
	if count != 2 {
		t.Errorf("set-parameters did not propagate to both imports: %d matches (want 2)", count)
	}
}
