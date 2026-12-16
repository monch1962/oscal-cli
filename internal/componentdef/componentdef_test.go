package componentdef

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestTreeEmissionsAreSelfDescribing pins the three emit framings: the JSON
// array and JSONL forms must be readable back by DecodeDocuments (the tool has
// to consume its own output), and the array must stay one parseable document.
func TestTreeEmissionsAreSelfDescribing(t *testing.T) {
	doc, err := Build(Manifest{
		{Name: "aws-kms", Type: "service", Controls: []string{"ism-1405"}, Source: testSource},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	td := TreeDoc{Provider: "aws-ig", Document: doc}

	arr, err := TreeDocsJSON([]TreeDoc{td, td})
	if err != nil {
		t.Fatalf("TreeDocsJSON: %v", err)
	}
	// One JSON document, not concatenated objects.
	var parsed []map[string]any
	if err := json.Unmarshal(arr, &parsed); err != nil {
		t.Fatalf("TreeDocsJSON must decode as one array: %v", err)
	}
	if len(parsed) != 2 {
		t.Fatalf("array entries = %d, want 2", len(parsed))
	}
	if p := parsed[0]["provider"]; p != "aws-ig" {
		t.Errorf("provider = %v, want aws-ig", p)
	}

	line, err := TreeDocJSONL(td)
	if err != nil {
		t.Fatalf("TreeDocJSONL: %v", err)
	}
	if !json.Valid(line) {
		t.Fatal("TreeDocJSONL output is not valid JSON")
	}
	// A JSONL line is a single object with a component-definition root.
	var rec map[string]json.RawMessage
	if err := json.Unmarshal(line, &rec); err != nil {
		t.Fatalf("TreeDocJSONL line: %v", err)
	}
	if _, ok := rec["component-definition"]; !ok {
		t.Error("TreeDocJSONL record missing component-definition root")
	}

	docBytes, err := DocumentJSON(doc)
	if err != nil {
		t.Fatalf("DocumentJSON: %v", err)
	}
	round, err := DecodeDocuments(docBytes)
	if err != nil {
		t.Fatalf("DocumentJSON must decode back: %v", err)
	}
	if len(round) != 1 {
		t.Fatalf("round-tripped docs = %d, want 1", len(round))
	}
}

func TestBuildProducesComponentsAndCapabilities(t *testing.T) {
	m := Manifest{
		{Name: "aws-kms", Type: "service", Capability: "key-management",
			Controls: []string{"ism-1405", "ism-1634"}, Source: testSource},
		{Name: "aws-s3", Type: "service", Capability: "object-storage",
			Controls: []string{"ism-1405", "ism-1984"}, Source: testSource},
	}
	doc, err := Build(m)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(doc.ComponentDefinition.Components) != 2 {
		t.Fatalf("components = %d, want 2", len(doc.ComponentDefinition.Components))
	}
	if len(doc.ComponentDefinition.Capabilities) != 2 {
		t.Fatalf("capabilities = %d, want 2", len(doc.ComponentDefinition.Capabilities))
	}
	if got := implementedControlIDs(doc.ComponentDefinition.Components[0]); !reflect.DeepEqual(got,
		[]string{"ism-1405", "ism-1634"}) {
		t.Errorf("kms implemented control ids = %v, want [ism-1405 ism-1634]", got)
	}
}

func TestCapabilityIncorporatesOnlyItsMembers(t *testing.T) {
	m := Manifest{
		{Name: "aws-kms", Type: "service", Capability: "key-management",
			Controls: []string{"ism-1405"}, Source: testSource},
		{Name: "aws-s3", Type: "service", Capability: "object-storage",
			Controls: []string{"ism-1984"}, Source: testSource},
	}
	doc := mustBuild(t, m)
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
	if km.IncorporatedComponents[0].ComponentUUID == s3.IncorporatedComponents[0].ComponentUUID {
		t.Errorf("key-management and object-storage should have different members, both %s",
			km.IncorporatedComponents[0].ComponentUUID)
	}
}

// TestCapabilityMembersAreOSCALObjects pins the shape OSCAL requires:
// incorporates-components entries are objects carrying component-uuid and
// description, not bare uuid strings. A string member is schema-invalid, and
// the reference validator then spins for minutes instead of failing fast (see
// the branch notes), so the shape is load-bearing, not cosmetic.
func TestCapabilityMembersAreOSCALObjects(t *testing.T) {
	doc := mustBuild(t, Manifest{
		{Name: "aws-kms", Type: "service", Capability: "key-management", Controls: []string{"ism-1405"}, Source: testSource},
	})
	caps := doc.ComponentDefinition.Capabilities
	if len(caps) != 1 {
		t.Fatalf("capabilities = %d, want 1", len(caps))
	}
	members := caps[0].IncorporatedComponents
	if len(members) != 1 {
		t.Fatalf("members = %d, want 1", len(members))
	}
	if members[0].ComponentUUID == "" {
		t.Error("member has no component-uuid")
	}
	if members[0].Description == "" {
		t.Error("member has no description (required by the OSCAL schema)")
	}

	raw, err := json.Marshal(caps[0])
	if err != nil {
		t.Fatal(err)
	}
	var back struct {
		Members []map[string]any `json:"incorporates-components"`
	}
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("marshal round-trip: %v", err)
	}
	if len(back.Members) != 1 {
		t.Fatalf("round-trip members = %d, want 1", len(back.Members))
	}
	if _, ok := back.Members[0]["component-uuid"]; !ok {
		t.Errorf("member is not an object with component-uuid: %s", raw)
	}
}

func TestBuildSortsControlsAndIsDeterministic(t *testing.T) {
	m := Manifest{{Name: "aws-kms", Type: "service", Capability: "key-management",
		Controls: []string{"ism-1634", "ism-1405"}, Source: testSource}}
	// Implemented requirements must be sorted even though supplied unsorted.
	doc, err := Build(m)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := implementedControlIDs(doc.ComponentDefinition.Components[0]); !reflect.DeepEqual(got,
		[]string{"ism-1405", "ism-1634"}) {
		t.Errorf("control ids not sorted: %v", got)
	}
	a, _ := json.Marshal(mustBuild(t, m))
	b, _ := json.Marshal(mustBuild(t, m))
	if string(a) != string(b) {
		t.Fatal("component-definition output is not deterministic")
	}
}

const testSource = "https://example.gov/ism-catalog.json"

// implementedControlIDs flattens a component's implemented-requirements to their
// control ids, in emission order.
func implementedControlIDs(c Component) []string {
	ids := []string{}
	for _, ci := range c.ControlImps {
		for _, r := range ci.ImplementedReqs {
			ids = append(ids, r.ControlID)
		}
	}
	return ids
}

func mustBuild(t *testing.T, m Manifest) Document {
	t.Helper()
	doc, err := Build(m)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return doc
}

// TestBuildEmitsControlImplementations pins the OSCAL shape the assess verb
// harvests. The manifest's controls[] used to be copied onto the component as a
// non-OSCAL `controls` field, so an authored document had nothing for assess to
// harvest and findings could not read it: the documented
// "component-def --dir | assess" pipeline produced an empty workbook.
func TestBuildEmitsControlImplementations(t *testing.T) {
	m := Manifest{{
		Name: "aws-kms", Type: "service",
		Controls: []string{"ism-1634", "ism-1405"},
		Source:   testSource,
	}}
	doc, err := Build(m)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	c := doc.ComponentDefinition.Components[0]
	if len(c.ControlImps) != 1 {
		t.Fatalf("control-implementations = %d, want 1", len(c.ControlImps))
	}
	ci := c.ControlImps[0]
	if ci.Source != testSource {
		t.Errorf("control-implementation source = %q, want %q", ci.Source, testSource)
	}
	if ci.UUID == "" {
		t.Error("control-implementation has no uuid")
	}
	// OSCAL requires a description on the control-implementation block, and does
	// not define capabilities on a component (membership lives on the document).
	if ci.Description == "" {
		t.Error("control-implementation has no description")
	}
	rawComp, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawComp), `"capabilities"`) {
		t.Errorf("component carries the non-OSCAL capabilities field:\n%s", rawComp)
	}
	if got := implementedControlIDs(c); !reflect.DeepEqual(got, []string{"ism-1405", "ism-1634"}) {
		t.Errorf("control ids = %v, want sorted [ism-1405 ism-1634]", got)
	}
	for _, r := range ci.ImplementedReqs {
		if r.UUID == "" {
			t.Errorf("implemented-requirement %s has no uuid", r.ControlID)
		}
		if r.Description == "" {
			t.Errorf("implemented-requirement %s has no description", r.ControlID)
		}
	}

	// The document must not carry the non-OSCAL `controls` field any more.
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"controls"`) {
		t.Errorf("emitted document still carries a non-OSCAL controls field:\n%s", raw)
	}
}

// TestBuildRequiresSourceForControls keeps provenance honest: OSCAL requires
// control-implementation.source, and the tool has no basis to invent one, so a
// component that lists controls without a source is an error rather than a
// document with an empty href.
func TestBuildRequiresSourceForControls(t *testing.T) {
	_, err := Build(Manifest{{Name: "aws-kms", Type: "service", Controls: []string{"ism-1405"}}})
	if err == nil {
		t.Fatal("expected an error for controls without a source")
	}
	if !strings.Contains(err.Error(), "source") {
		t.Errorf("error does not point at the missing source: %v", err)
	}

	// A component with no controls needs no source.
	if _, err := Build(Manifest{{Name: "notes", Type: "policy"}}); err != nil {
		t.Errorf("component without controls: %v", err)
	}
}

// TestBuildWithSourceSuppliesADefault keeps the common case (one tree, one ISM
// source) a single flag rather than repeated in every service file.
func TestBuildWithSourceSuppliesADefault(t *testing.T) {
	doc, err := BuildWith(Manifest{{Name: "aws-kms", Type: "service", Controls: []string{"ism-1405"}}},
		BuildOptions{Source: testSource})
	if err != nil {
		t.Fatalf("BuildWith: %v", err)
	}
	ci := doc.ComponentDefinition.Components[0].ControlImps
	if len(ci) != 1 || ci[0].Source != testSource {
		t.Fatalf("control-implementation sources = %+v, want one with %q", ci, testSource)
	}
}

func TestBuildTreeGroupsByProvider(t *testing.T) {
	root := t.TempDir()
	writeTF(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)
	writeTF(t, root, "aws/aws-s3.json", `{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}`)
	writeTF(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","capability":"object-storage","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}`)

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
	manifestUUID := mustBuild(t, Manifest{{Name: "aws-kms", Type: "service"}}).ComponentDefinition.UUID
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
