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

// TestBuildTreeScopesDocumentUUIDPerProvider pins document identity. Each
// provider's component-definition is a different document, so it must carry a
// different document uuid. The uuid used to be seeded from a constant, so aws
// and gcp emitted documents with one shared uuid — and a finding, reference or
// assessment attached to that uuid applied to both, invisibly to every schema
// check.
func TestBuildTreeScopesDocumentUUIDPerProvider(t *testing.T) {
	root := t.TempDir()
	writeTF(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service"}`)
	writeTF(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service"}`)

	docs, err := BuildTree(root)
	if err != nil {
		t.Fatal(err)
	}
	awsUUID := docs[0].Document.ComponentDefinition.UUID
	gcpUUID := docs[1].Document.ComponentDefinition.UUID
	if awsUUID == "" || gcpUUID == "" {
		t.Fatalf("document uuid missing: aws=%q gcp=%q", awsUUID, gcpUUID)
	}
	if awsUUID == gcpUUID {
		t.Errorf("aws and gcp documents share document uuid %s; identity must be provider-scoped", awsUUID)
	}

	// Still deterministic: the same tree yields the same uuids.
	again, err := BuildTree(root)
	if err != nil {
		t.Fatal(err)
	}
	if again[0].Document.ComponentDefinition.UUID != awsUUID {
		t.Errorf("aws uuid not stable across runs: %s then %s", awsUUID, again[0].Document.ComponentDefinition.UUID)
	}

	// The manifest path keeps its own (historic) uuid and is not equal to a
	// provider document's, so the compatibility surface does not alias the tree
	// surface.
	manifestUUID := Build(Manifest{{Name: "aws-kms", Type: "service"}}).ComponentDefinition.UUID
	if manifestUUID == awsUUID {
		t.Errorf("manifest document aliases the aws provider document at %s", manifestUUID)
	}
}

// TestDecodeDocumentsAcceptsArrayAndSingle pins the framing the CLI emits: a
// single component-definition document, and the array component-def --dir
// produces for a multi-provider tree. Consumers must accept both, or the
// documented "component-def --dir | assess" pipeline cannot read its own input.
func TestDecodeDocumentsAcceptsArrayAndSingle(t *testing.T) {
	one := `{"component-definition":{"uuid":"a","metadata":{"title":"t","version":"1"},"components":[{"uuid":"c1","title":"aws-kms"}]}}`
	two := `[` + one + `,{"component-definition":{"uuid":"b","metadata":{"title":"t","version":"1"},"components":[{"uuid":"c2","title":"gcs"}]}}]`

	if docs, err := DecodeDocuments([]byte(one)); err != nil || len(docs) != 1 {
		t.Fatalf("single document: docs=%d err=%v, want 1", len(docs), err)
	}
	docs, err := DecodeDocuments([]byte(two))
	if err != nil {
		t.Fatalf("array: %v", err)
	}
	if len(docs) != 2 {
		t.Fatalf("array docs = %d, want 2", len(docs))
	}
	if docs[0].ComponentDefinition.UUID != "a" || docs[1].ComponentDefinition.UUID != "b" {
		t.Errorf("array order/uuid = %q,%q, want a,b", docs[0].ComponentDefinition.UUID, docs[1].ComponentDefinition.UUID)
	}

	// A non component-definition root still fails closed, with the message the
	// single-document path always used.
	if _, err := DecodeDocuments([]byte(`{"catalog":{}}`)); err == nil {
		t.Error("expected an error for a non component-definition root")
	}
}

// TestFlattenForAssessmentAcceptsDocumentArray keeps the assess harvest surface
// usable against a multi-provider emission: one workbook must be able to cover
// every provider's controls, not just the first document's.
func TestFlattenForAssessmentAcceptsDocumentArray(t *testing.T) {
	doc := func(uuid, comp, ctrl string) string {
		return `{"component-definition":{"uuid":"` + uuid + `","metadata":{"title":"t","version":"1"},` +
			`"components":[{"uuid":"` + comp + `","title":"` + comp + `","control-implementations":[{` +
			`"uuid":"ci-` + comp + `","source":"#src","implemented-requirements":[{` +
			`"uuid":"r-` + comp + `","control-id":"` + ctrl + `","description":"d"}]}]}]}}`
	}
	arr := `[` + doc("a", "aws-kms", "cis-1.1") + `,` + doc("b", "gcs", "cis-5.4") + `]`

	reqs, err := FlattenForAssessment([]byte(arr))
	if err != nil {
		t.Fatalf("FlattenForAssessment(array): %v", err)
	}
	if len(reqs) != 2 {
		t.Fatalf("harvested %d requirements, want 2 (one per document)", len(reqs))
	}
	if reqs[0].Domain != "aws-kms" || reqs[1].Domain != "gcs" {
		t.Errorf("domains = %q,%q, want aws-kms,gcs", reqs[0].Domain, reqs[1].Domain)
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

func TestFlattenForAssessmentHarvestsDomainsAndControls(t *testing.T) {
	// A real Kubernetes-shaped component-definition: components (security
	// domains) each carrying a control-implementation of implemented-requirements
	// with source/source-id provenance props.
	data := []byte(`{
	  "component-definition": {
	    "uuid": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
	    "metadata": {"title":"Kubernetes Hardening Component Definition","version":"0.1.0"},
	    "components": [
	      {"uuid":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","type":"policy","title":"Seccomp",
	       "description":"restrict syscalls",
	       "control-implementations": [
	         {"uuid":"cccccccc-cccc-4ccc-8ccc-cccccccccccc","source":"https://www.cisecurity.org/benchmark/kubernetes/",
	          "description":"controls",
	          "implemented-requirements": [
	            {"uuid":"dddddddd-dddd-4ddd-8ddd-dddddddddddd","control-id":"cis-4.2.14",
	             "description":"Ensure that the --seccomp-default parameter","props":[
	               {"name":"source","value":"CIS Kubernetes Benchmark v2.0"},
	               {"name":"source-id","value":"4.2.14"}]},
	            {"uuid":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","control-id":"cis-5.6.2",
	             "description":"Ensure that the seccomp profile is set","props":[
	               {"name":"source","value":"CIS Kubernetes Benchmark v2.0"},
	               {"name":"source-id","value":"5.6.2"}]}
	          ]}
	       ]},
	      {"uuid":"ffffffff-ffff-4fff-8fff-ffffffffffff","type":"policy","title":"Secrets",
	       "description":"secrets mgmt",
	       "control-implementations": [
	         {"uuid":"11111111-1111-4111-8111-111111111111","source":"CIS",
	          "description":"controls",
	          "implemented-requirements": [
	            {"uuid":"22222222-2222-4222-8222-222222222222","control-id":"cis-5.4.1",
	             "description":"Prefer using Secrets as files","props":[
	               {"name":"source","value":"CIS Kubernetes Benchmark v2.0"},
	               {"name":"source-id","value":"5.4.1"}]}
	          ]}
	       ]}
	    ]
	  }
	}`)
	reqs, err := FlattenForAssessment(data)
	if err != nil {
		t.Fatalf("FlattenForAssessment error: %v", err)
	}
	if len(reqs) != 3 {
		t.Fatalf("harvested %d controls, want 3", len(reqs))
	}
	// first control: domain, control-id, source-id provenance all preserved.
	r0 := reqs[0]
	if r0.Domain != "Seccomp" || r0.ControlID != "cis-4.2.14" {
		t.Errorf("req[0] = domain %q control-id %q, want Seccomp/cis-4.2.14", r0.Domain, r0.ControlID)
	}
	if r0.SourceID != "4.2.14" || r0.Source != "CIS Kubernetes Benchmark v2.0" {
		t.Errorf("req[0] provenance = %q|%q, want 4.2.14|CIS", r0.SourceID, r0.Source)
	}
	if r0.Description == "" {
		t.Errorf("req[0] description should carry the remediation prose")
	}
	// domains grouped: req[2] is the Secrets control.
	r2 := reqs[2]
	if r2.Domain != "Secrets" || r2.ControlID != "cis-5.4.1" {
		t.Errorf("req[2] = domain %q control-id %q, want Secrets/cis-5.4.1", r2.Domain, r2.ControlID)
	}
}

func TestFlattenForAssessmentRejectsNonDocument(t *testing.T) {
	_, err := FlattenForAssessment([]byte(`{"catalog":{}}`))
	if err == nil {
		t.Fatal("expected error for a non component-definition root")
	}
}

func TestFlattenForAssessmentEmptyControlsOk(t *testing.T) {
	data := []byte(`{"component-definition":{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
	  "metadata":{"title":"T","version":"1"},"components":[]}}`)
	reqs, err := FlattenForAssessment(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(reqs) != 0 {
		t.Fatalf("want 0 controls, got %d", len(reqs))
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
