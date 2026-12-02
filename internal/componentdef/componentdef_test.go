package componentdef

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildProducesComponentsAndCapabilities(t *testing.T) {
	m := Manifest{
		{Name: "aws-kms", Type: "service", Capability: "key-management",
			Controls: []string{"ism-1405", "ism-1634"}},
		{Name: "aws-s3", Type: "service", Capability: "object-storage",
			Controls: []string{"ism-1405", "ism-1984"}},
	}
	doc := Build(m)
	if len(doc.ComponentDefinition.Components) != 2 {
		t.Fatalf("components = %d, want 2", len(doc.ComponentDefinition.Components))
	}
	if len(doc.ComponentDefinition.Capabilities) != 2 {
		t.Fatalf("capabilities = %d, want 2", len(doc.ComponentDefinition.Capabilities))
	}
	if !reflect.DeepEqual(doc.ComponentDefinition.Components[0].SupportedControls,
		[]string{"ism-1405", "ism-1634"}) {
		t.Errorf("kms supported = %v, want [ism-1405 ism-1634]",
			doc.ComponentDefinition.Components[0].SupportedControls)
	}
}

func TestCapabilityIncorporatesOnlyItsMembers(t *testing.T) {
	m := Manifest{
		{Name: "aws-kms", Type: "service", Capability: "key-management",
			Controls: []string{"ism-1405"}},
		{Name: "aws-s3", Type: "service", Capability: "object-storage",
			Controls: []string{"ism-1984"}},
	}
	doc := Build(m)
	byName := map[string]Capability{}
	for _, c := range doc.ComponentDefinition.Capabilities {
		byName[c.Name] = c
	}
	km := byName["key-management"]
	s3 := byName["object-storage"]
	// key-management member is only the kms component; object-storage only s3.
	if len(km.IncorporatedComponents) != 1 {
		t.Errorf("key-management incorporates %d components, want 1: %v", len(km.IncorporatedComponents), km.IncorporatedComponents)
	}
	if len(s3.IncorporatedComponents) != 1 {
		t.Errorf("object-storage incorporates %d components, want 1: %v", len(s3.IncorporatedComponents), s3.IncorporatedComponents)
	}
	if km.IncorporatedComponents[0] == s3.IncorporatedComponents[0] {
		t.Errorf("key-management and object-storage should have different members, both %s", km.IncorporatedComponents[0])
	}
}

func TestBuildSortsControlsAndIsDeterministic(t *testing.T) {
	m := Manifest{{Name: "aws-kms", Type: "service", Capability: "key-management",
		Controls: []string{"ism-1634", "ism-1405"}}}
	// Supported controls must be sorted even though supplied unsorted.
	doc := Build(m)
	if !reflect.DeepEqual(doc.ComponentDefinition.Components[0].SupportedControls,
		[]string{"ism-1405", "ism-1634"}) {
		t.Errorf("controls not sorted: %v", doc.ComponentDefinition.Components[0].SupportedControls)
	}
	a, _ := json.Marshal(Build(m))
	b, _ := json.Marshal(Build(m))
	if string(a) != string(b) {
		t.Fatal("component-definition output is not deterministic")
	}
}

func TestBuildTreeGroupsByProvider(t *testing.T) {
	root := t.TempDir()
	writeTF(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]}`)
	writeTF(t, root, "aws/aws-s3.json", `{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}`)
	writeTF(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","capability":"object-storage","controls":["ism-1984"]}`)

	docs, err := BuildTree(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 2 { // aws, gcp
		t.Fatalf("tree docs = %d, want 2 (aws + gcp)", len(docs))
	}
	aws := docs[0] // lexicographic: aws first
	if aws.Provider != "aws" {
		t.Fatalf("tree doc[0] provider = %q, want aws", aws.Provider)
	}
	if len(aws.Document.ComponentDefinition.Components) != 2 {
		t.Fatalf("aws components = %d, want 2", len(aws.Document.ComponentDefinition.Components))
	}
	gcp := docs[1]
	if len(gcp.Document.ComponentDefinition.Components) != 1 {
		t.Fatalf("gcp components = %d, want 1", len(gcp.Document.ComponentDefinition.Components))
	}
}

func TestBuildTreeRequiresProviderDir(t *testing.T) {
	// A file directly in root (not under a provider dir) is an error.
	root := t.TempDir()
	writeTF(t, root, "stray.json", `{"name":"stray","type":"service"}`)
	_, err := BuildTree(root)
	if err == nil {
		t.Fatal("expected error for a file not under a provider directory")
	}
}

func TestParseComponentsFlattensToSSPComponents(t *testing.T) {
	doc := Build(Manifest{
		{Name: "aws-kms", Type: "service", Capability: "key-management",
			Controls: []string{"ism-1405", "ism-1634"}},
		{Name: "aws-s3", Type: "service", Capability: "object-storage",
			Controls: []string{"ism-1984"}},
	})
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	comps, err := ParseComponents(data)
	if err != nil {
		t.Fatalf("ParseComponents error: %v", err)
	}
	if len(comps) != 2 {
		t.Fatalf("components = %d, want 2", len(comps))
	}
	// each ssp.Component carries the uuid and the display name, plus a
	// capability prop recording the group provenance.
	if comps[0].UUID == "" || comps[0].Name != "aws-kms" {
		t.Errorf("component[0] = uuid %q name %q, want kms with name aws-kms", comps[0].UUID, comps[0].Name)
	}
	capProp := ""
	for _, p := range comps[0].Props {
		if p.Name == "capability" {
			capProp = p.Value
		}
	}
	if capProp != "key-management" {
		t.Errorf("capability prop = %q, want key-management", capProp)
	}
}

func TestParseComponentsRejectsNonComponentDefinition(t *testing.T) {
	_, err := ParseComponents([]byte(`{"catalog": {}}`))
	if err == nil {
		t.Fatal("expected error for a non component-definition root")
	}
}

func writeTF(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
