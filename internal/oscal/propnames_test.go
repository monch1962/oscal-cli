package oscal

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestPropMarshalUsesNamespace pins the wire shape. OSCAL restricts a prop name
// to a token, so "au:classification" is schema-invalid: the namespace has to
// move into `ns` and the name becomes the local part.
func TestPropMarshalUsesNamespace(t *testing.T) {
	b, err := json.Marshal(Prop{Name: "au:classification", Value: "PROTECTED"})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Name  string `json:"name"`
		NS    string `json:"ns"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "classification" {
		t.Errorf("name = %q, want the local part classification", got.Name)
	}
	if got.NS != NSBase+"au" {
		t.Errorf("ns = %q, want %q", got.NS, NSBase+"au")
	}
	if strings.Contains(got.Name, ":") {
		t.Errorf("emitted name %q still carries a colon", got.Name)
	}
	if got.Value != "PROTECTED" {
		t.Errorf("value = %q, want PROTECTED", got.Value)
	}
}

// TestPropUnmarshalAcceptsBothShapes keeps committed catalogues and legacy
// third-party documents loading: the namespaced pair and the old prefixed name
// both end up as the internal prefixed form the selectors use.
func TestPropUnmarshalAcceptsBothShapes(t *testing.T) {
	cases := []string{
		`{"name":"classification","ns":"` + NSBase + `au","value":"PROTECTED"}`,
		`{"name":"au:classification","value":"PROTECTED"}`,
	}
	for _, raw := range cases {
		var p Prop
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if p.Name != "au:classification" || p.Value != "PROTECTED" {
			t.Errorf("%s -> %+v, want internal au:classification", raw, p)
		}
	}
}

// TestControlSelectorsWorkThroughTheNamespace proves the rename is transparent to
// every consumer: a control read from the namespaced wire form still answers the
// internal accessor.
func TestControlSelectorsWorkThroughTheNamespace(t *testing.T) {
	raw := `{"id":"ism-1405","title":"t","props":[
		{"name":"classification","ns":"` + NSBase + `au","value":"PROTECTED"},
		{"name":"regulator","ns":"` + NSBase + `au","value":"asd"},
		{"name":"regulator","ns":"` + NSBase + `au","value":"apra"}]}`
	var c Control
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatal(err)
	}
	if got := c.Prop("au:classification"); got != "PROTECTED" {
		t.Errorf("Prop(au:classification) = %q, want PROTECTED", got)
	}
	if got := c.PropsValues("au:regulator"); len(got) != 2 {
		t.Errorf("PropsValues(au:regulator) = %v, want two values", got)
	}
}

// TestForeignPropsAreNotRewritten keeps the boundary honest: only namespaces this
// toolchain owns are converted. A third party's colon name is left exactly as it
// arrived rather than having an ns invented for it.
func TestForeignPropsAreNotRewritten(t *testing.T) {
	var p Prop
	if err := json.Unmarshal([]byte(`{"name":"x:y","value":"v"}`), &p); err != nil {
		t.Fatal(err)
	}
	if p.Name != "x:y" {
		t.Errorf("foreign prop name = %q, want it untouched", p.Name)
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"name":"x:y"`) {
		t.Errorf("foreign prop was rewritten on output: %s", b)
	}
}

// TestPlainPropsPassThrough covers the props every document carries (source,
// source-id, implementation, evidence): no ns, no rewrite.
func TestAESCSFPropsMarshalIntoNamespace(t *testing.T) {
	p := Prop{Name: "aescsf:sp-membership", Value: "sp-2"}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	wantName := `"name":"sp-membership"`
	wantNS := `"ns":"` + NSBase + `aescsf`
	if !strings.Contains(string(b), wantName) {
		t.Errorf("marshal %s: want %s in %s", p.Name, wantName, b)
	}
	if !strings.Contains(string(b), wantNS) {
		t.Errorf("marshal %s: want %s in %s", p.Name, wantNS, b)
	}
	// round-trip back to the internal prefixed form
	var back Prop
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.Name != "aescsf:sp-membership" {
		t.Errorf("round-trip: got %q, want aescsf:sp-membership", back.Name)
	}
}

func TestPlainPropsPassThrough(t *testing.T) {
	b, err := json.Marshal(Prop{Name: "source-id", Value: "1.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"name":"source-id","value":"1.2.10"}` {
		t.Errorf("plain prop = %s, want no ns and the name unchanged", b)
	}
}
