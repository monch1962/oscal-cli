package mapping_test

import (
	"testing"

	"github.com/monch1962/oscal-cli/internal/mapping"
	"github.com/monch1962/oscal-cli/internal/oscal"
)

const samplePolicy = `package au.mapping

# Split a comma-joined prop value (e.g. "asd, apra") into a set.
values(name) := {trim_space(v) | p := input.control.props[_]; p.name == name; v := split(p.value, ",")[_]}

# A control maps to APRA CPS 234 when its regulators include apra.
maps[tag] {
	tag := "apra-cps234"
	values("au:regulator")["apra"]
}

# A control maps to SOCI CIRMP when it has a finance sector tag.
maps[tag] {
	tag := "soci-cirmp"
	c := input.control
	secs := {v | p := c.props[_]; p.name == "au:sector"; v := p.value}
	secs["finance"]
}

# A control maps to PSPF when classification is present (gov data handling).
maps[tag] {
	tag := "pspf"
	c := input.control
	c.props[_].name == "au:classification"
}
`

func TestMapEvaluatesPolicy(t *testing.T) {
	controls := []oscal.Control{
		{ID: "ism-a", Props: []oscal.Prop{
			{Name: "au:regulator", Value: "asd, apra"}},
		},
		{ID: "ism-b", Props: []oscal.Prop{
			{Name: "au:sector", Value: "finance"},
			{Name: "au:regulator", Value: "asd"}},
		},
		{ID: "ism-c", Props: []oscal.Prop{
			{Name: "au:classification", Value: "PROTECTED"}},
		},
	}
	m, err := mapping.New(samplePolicy)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, err := m.FrameworksFor(controls[0])
	if err != nil {
		t.Fatalf("FrameworksFor: %v", err)
	}
	if len(got) != 1 || got[0] != "apra-cps234" {
		t.Errorf("ism-a frameworks = %v, want [apra-cps234]", got)
	}
	gotB, err := m.FrameworksFor(controls[1])
	if err != nil {
		t.Fatalf("FrameworksFor: %v", err)
	}
	if len(gotB) != 1 || gotB[0] != "soci-cirmp" {
		t.Errorf("ism-b frameworks = %v, want [soci-cirmp]", gotB)
	}
	gotC, err := m.FrameworksFor(controls[2])
	if err != nil {
		t.Fatalf("FrameworksFor: %v", err)
	}
	if len(gotC) != 1 || gotC[0] != "pspf" {
		t.Errorf("ism-c frameworks = %v, want [pspf]", gotC)
	}
}

func TestMapReturnsEmptyForUnmapped(t *testing.T) {
	m, err := mapping.New(samplePolicy)
	if err != nil {
		t.Fatal(err)
	}
	c := oscal.Control{ID: "ism-x", Props: []oscal.Prop{{Name: "au:essential-eight", Value: "ML3"}}}
	got, err := m.FrameworksFor(c)
	if err != nil {
		t.Fatalf("FrameworksFor: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("unmapped control frameworks = %v, want none", got)
	}
}

func TestMapInvalidPolicy(t *testing.T) {
	if _, err := mapping.New("package not valid rego"); err == nil {
		t.Fatal("want error for invalid Rego")
	}
}

func TestMapAllControls(t *testing.T) {
	controls := []oscal.Control{
		{ID: "a", Props: []oscal.Prop{{Name: "au:regulator", Value: "apra"}}},
		{ID: "b", Props: []oscal.Prop{{Name: "au:classification", Value: "PROTECTED"}}},
	}
	m, err := mapping.New(samplePolicy)
	if err != nil {
		t.Fatal(err)
	}
	res, err := m.All(controls)
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(res["a"]) != 1 {
		t.Errorf("a frameworks = %v", res["a"])
	}
	if len(res["b"]) != 1 {
		t.Errorf("b frameworks = %v", res["b"])
	}
}

// divZeroPolicy compiles and, on OPA 1.x with the v0-compat evaluator,
// evaluates to "no result" rather than an eval error: this OPA version
// surfaces runtime rule failures (division by zero, type mismatches, failed
// http.send) as undefined, not as errors. It is kept as documentation of the
// ceiling — see the shortcut note in FrameworksFor.
const divZeroPolicy = `package au.mapping
maps[tag] {
	tag := "boom"
	denom := count(input.control.props) - 1
	value := 1 / denom
	value >= 0
}
`
