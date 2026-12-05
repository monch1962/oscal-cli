package main_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeMount writes a per-service JSON file under the package test's temp dir.
func writeMount(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestComponentDefDirEmitsProviderDocs(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)
	writeMount(t, root, "aws/aws-s3.json", `{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}`)
	writeMount(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","capability":"object-storage","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}`)

	so, se, code := run(t, []string{"component-def", "--dir", root, "--provider", "aws", "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, se)
	}
	var doc struct {
		ComponentDefinition struct {
			Components []struct {
				Title string `json:"title"`
			} `json:"components"`
		} `json:"component-definition"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("component-def json not valid: %v\n%s", err, so)
	}
	if len(doc.ComponentDefinition.Components) != 2 {
		t.Errorf("aws components = %d, want 2", len(doc.ComponentDefinition.Components))
	}
}

func TestComponentDefDirWithoutProviderEmitsEveryProvider(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)
	writeMount(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}`)

	so, se, code := run(t, []string{"component-def", "--dir", root, "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, se)
	}
	// The default framing is one array document, so a consumer can unmarshal it
	// (the streaming form is --format jsonl, tested separately).
	var docs []struct {
		Provider string `json:"provider"`
	}
	if err := json.Unmarshal([]byte(so), &docs); err != nil {
		t.Fatalf("expected one JSON array of provider records: %v\n%s", err, so)
	}
	if len(docs) != 2 {
		t.Fatalf("provider records = %d, want 2 (aws + gcp): %s", len(docs), so)
	}
}

func TestComponentDefDirAndManifestMutuallyExclusive(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service"}`)
	_, se, code := run(t, []string{"component-def", "--dir", root, "--manifest", "x.json"}, "")
	if code == 0 {
		t.Fatalf("expected non-zero exit for --dir + --manifest together, got 0: %s", se)
	}
}

func TestComponentDefManifestEmit(t *testing.T) {
	out, se, code := run(t, []string{"component-def", "--manifest", "-", "--format", "json"},
		`[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}]`)
	if code != 0 {
		t.Fatalf("component-def --manifest exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(out, "aws-kms") {
		t.Errorf("expected manifest component in output, got: %s", out[:300])
	}
}

func TestSSPComponentDefIngestSeedsSystemComponents(t *testing.T) {
	// component-def --manifest | ssp --controls ... --component-def - composes
	// the plan's system-components from the definition's components.
	manifest := `[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"},
{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}]`
	cdOut, cdErr, code := run(t, []string{"component-def", "--manifest", "-", "--format", "json"}, manifest)
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, cdErr)
	}

	sspOut, sspErr, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--profile", "#ISM_PROTECTED",
		"--component-def", "-",
		"--format", "json",
	}, cdOut)
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, sspErr)
	}
	var doc struct {
		SystemSecurityPlan struct {
			SystemImplementation struct {
				Components []struct {
					UUID  string `json:"uuid"`
					Title string `json:"title"`
					Props []struct {
						Name  string `json:"name"`
						Value string `json:"value"`
					} `json:"props,omitempty"`
				} `json:"components"`
			} `json:"system-implementation"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal([]byte(sspOut), &doc); err != nil {
		t.Fatalf("ssp json not valid: %v\n%s", err, sspOut)
	}
	// The system itself is always a component (OSCAL requires one per
	// implemented-requirement), then the definition's components.
	got := doc.SystemSecurityPlan.SystemImplementation.Components
	if len(got) != 3 {
		t.Fatalf("components len = %d, want 3 (system + two from the definition)", len(got))
	}
	got = got[1:]
	if got[0].Title != "aws-kms" || got[0].UUID == "" {
		t.Errorf("component[0] = title %q uuid %q, want aws-kms with a uuid", got[0].Title, got[0].UUID)
	}
	// capability provenance rides as a prop so it stays visible on the component.
	hasCap := false
	for _, p := range got[0].Props {
		if p.Name == "capability" && p.Value == "key-management" {
			hasCap = true
		}
	}
	if !hasCap {
		t.Errorf("expected capability=key-management prop on aws-kms, props=%v", got[0].Props)
	}
}

func TestSSPComponentDefSupportsCapabilityFilter(t *testing.T) {
	manifest := `[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"},
{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}]`
	cdOut, _, code := run(t, []string{"component-def", "--manifest", "-", "--format", "json"}, manifest)
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0", code)
	}
	sspOut, sspErr, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--profile", "#ISM_PROTECTED",
		"--component-def", "-",
		"--capability", "key-management",
		"--format", "json",
	}, cdOut)
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, sspErr)
	}
	if strings.Contains(sspOut, "aws-s3") {
		t.Errorf("capability filter should exclude aws-s3, got: %s", sspOut[:400])
	}
	if !strings.Contains(sspOut, "aws-kms") {
		t.Errorf("capability filter should keep aws-kms, got: %s", sspOut[:400])
	}
}

func TestAssessVerbHarvestsControlsToXLSX(t *testing.T) {
	// The Kubernetes-style component-definition carries implemented-requirements
	// with provenance; assess harvests them into a scaffold workbook.
	fixture := `{"component-definition":{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
"metadata":{"title":"Kubernetes","version":"0.1.0"},
"components":[
 {"uuid":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","type":"policy","title":"Seccomp","description":"d",
  "control-implementations":[{"uuid":"cccccccc-cccc-4ccc-8ccc-cccccccccccc","source":"CIS","description":"d",
   "implemented-requirements":[{"uuid":"dddddddd-dddd-4ddd-8ddd-dddddddddddd","control-id":"cis-4.2.14",
     "description":"Ensure seccomp-default","props":[
       {"name":"source","value":"CIS Kubernetes Benchmark v2.0"},
       {"name":"source-id","value":"4.2.14"}]}]}]},
 {"uuid":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","type":"policy","title":"Secrets","description":"d",
  "control-implementations":[{"uuid":"ffffffff-ffff-4fff-8fff-ffffffffffff","source":"CIS","description":"d",
   "implemented-requirements":[{"uuid":"11111111-1111-4111-8111-111111111111","control-id":"cis-5.4.1",
     "description":"Prefer Secrets as files","props":[
       {"name":"source","value":"CIS Kubernetes Benchmark v2.0"},
       {"name":"source-id","value":"5.4.1"}]}]}]}
]}}`
	out := filepath.Join(t.TempDir(), "assess.xlsx")
	_, se, code := run(t, []string{"assess", "--component-def", "-", "--format", "xlsx", "--out", out}, fixture)
	if code != 0 {
		t.Fatalf("assess exit = %d, want 0: %s", code, se)
	}
	bs, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read workbook: %v", err)
	}
	if len(bs) == 0 {
		t.Fatal("workbook is empty")
	}
	if !strings.Contains(se, "2 controls") {
		t.Errorf("expected '2 controls' in stderr, got: %s", se)
	}
}

func TestAssessVerbRejectsMissingOutForXLSX(t *testing.T) {
	out, _, code := run(t, []string{"assess", "--component-def", "-", "--format", "xlsx"},
		`{"component-definition":{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
"metadata":{"title":"T","version":"1"},"components":[]}}`)
	if code == 0 {
		t.Fatalf("expected non-zero exit when --out missing for xlsx, got 0: %s", out)
	}
}

func TestAssessVerbTextOutputListsControls(t *testing.T) {
	fixture := `{"component-definition":{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
"metadata":{"title":"K","version":"1"},
"components":[
 {"uuid":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","type":"policy","title":"Seccomp","description":"d",
  "control-implementations":[{"uuid":"cccccccc-cccc-4ccc-8ccc-cccccccccccc","source":"CIS","description":"d",
   "implemented-requirements":[{"uuid":"dddddddd-dddd-4ddd-8ddd-dddddddddddd","control-id":"cis-4.2.14",
     "description":"Ensure seccomp-default","props":[
       {"name":"source","value":"CIS Kubernetes Benchmark v2.0"},
       {"name":"source-id","value":"4.2.14"}]}]}]}
]}}`
	out, _, code := run(t, []string{"assess", "--component-def", "-", "--format", "text"}, fixture)
	if code != 0 {
		t.Fatalf("assess text exit = %d", code)
	}
	if !strings.Contains(out, "Seccomp") || !strings.Contains(out, "cis-4.2.14") {
		t.Errorf("expected domain and control-id in text output, got: %s", out[:300])
	}
}

func TestAssessVerbJSONMarshalsRows(t *testing.T) {
	fixture := `{"component-definition":{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
"metadata":{"title":"K","version":"1"},
"components":[
 {"uuid":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","type":"policy","title":"Seccomp","description":"d",
  "control-implementations":[{"uuid":"cccccccc-cccc-4ccc-8ccc-cccccccccccc","source":"CIS","description":"d",
   "implemented-requirements":[{"uuid":"dddddddd-dddd-4ddd-8ddd-dddddddddddd","control-id":"cis-4.2.14",
     "description":"Ensure seccomp-default","props":[
       {"name":"source","value":"CIS Kubernetes Benchmark v2.0"},
       {"name":"source-id","value":"4.2.14"}]}]}]}
]}}`
	out, _, code := run(t, []string{"assess", "--component-def", "-", "--format", "json"}, fixture)
	if code != 0 {
		t.Fatalf("assess json exit = %d", code)
	}
	var parsed struct {
		Rows []struct {
			Domain      string
			ControlID   string
			SourceID    string
			Description string
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("assess json not valid: %v", err)
	}
	if len(parsed.Rows) != 1 || parsed.Rows[0].ControlID != "cis-4.2.14" || parsed.Rows[0].SourceID != "4.2.14" {
		t.Errorf("unexpected json rows: %+v", parsed.Rows)
	}
}

func TestSSPComponentDefAndComponentsMutuallyExclusive(t *testing.T) {
	out, _, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--components", "x=c1f0e0b0-0000-4000-8000-000000000001",
		"--component-def", "-",
	}, `{"component-definition":{"metadata":{"title":"C","version":"1"},"components":[]}}`)
	if code == 0 {
		t.Fatalf("expected non-zero exit for --components + --component-def, got 0: %s", out)
	}
}

// TestComponentDefDirJSONIsOneDocument pins the meaning of --format json: one
// document. --dir without --provider used to concatenate one pretty-printed
// object per provider, which json.Unmarshal rejects ("invalid character '{'
// after top-level value"), so no consumer — including this repo's own
// documented pipeline — could read the output.
func TestComponentDefDirJSONIsOneDocument(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)
	writeMount(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}`)

	so, se, code := run(t, []string{"component-def", "--dir", root}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	var docs []struct {
		Provider string `json:"provider"`
	}
	if err := json.Unmarshal([]byte(so), &docs); err != nil {
		t.Fatalf("--dir output is not a single JSON document: %v\n%s", err, so)
	}
	if len(docs) != 2 || docs[0].Provider != "aws" || docs[1].Provider != "gcp" {
		t.Errorf("docs = %+v, want aws then gcp", docs)
	}
}

// TestComponentDefDirJSONLStreamsPerProvider keeps the streaming framing
// available under its own name, so a caller who wants a record per line does
// not have to ask for "json" and parse carefully.
func TestComponentDefDirJSONLStreamsPerProvider(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service"}`)
	writeMount(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service"}`)

	so, se, code := run(t, []string{"component-def", "--dir", root, "--format", "jsonl"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	lines := strings.Split(strings.TrimRight(so, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("jsonl lines = %d, want 2:\n%s", len(lines), so)
	}
	for i, line := range lines {
		var doc map[string]any
		if err := json.Unmarshal([]byte(line), &doc); err != nil {
			t.Errorf("line %d is not JSON: %v (%q)", i+1, err, line)
		}
	}
}

// TestComponentDefDirTextIsText pins the other half of the same bug: --dir
// ignored --format entirely and printed JSON even when text was requested.
func TestComponentDefDirTextIsText(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service"}`)

	so, se, code := run(t, []string{"component-def", "--dir", root, "--format", "text"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(so, "component gcs") {
		t.Errorf("text output missing the component line:\n%s", so)
	}
	if strings.HasPrefix(strings.TrimSpace(so), "{") {
		t.Errorf("text format returned JSON:\n%s", so)
	}
}

// TestComponentDefArrayIsAcceptedByItsConsumers closes the documented pipeline:
// component-def --dir emits an array, and assess / ssp must read it. The array
// is built from two authored documents here because a tree manifest carries no
// control-implementations to harvest — that gap is separate from framing.
func TestComponentDefArrayIsAcceptedByItsConsumers(t *testing.T) {
	doc := func(uuid, comp, ctrl string) string {
		return `{"component-definition":{"uuid":"` + uuid + `","metadata":{"title":"t","version":"1"},` +
			`"components":[{"uuid":"` + comp + `","title":"` + comp + `","control-implementations":[{` +
			`"uuid":"ci-` + comp + `","source":"#src","implemented-requirements":[{` +
			`"uuid":"r-` + comp + `","control-id":"` + ctrl + `","description":"d"}]}]}]}}`
	}
	arr := "[" + doc("d-aws", "aws-kms", "cis-1.1") + "," + doc("d-gcp", "gcs", "cis-5.4") + "]"

	so, se, code := run(t, []string{"assess", "--component-def", "-", "--format", "json"}, arr)
	if code != 0 {
		t.Fatalf("assess exit = %d, want 0: %s", code, se)
	}
	var payload struct {
		Rows []struct {
			Domain string `json:"Domain"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(so), &payload); err != nil {
		t.Fatalf("assess json not parseable: %v\n%s", err, so)
	}
	if len(payload.Rows) != 2 {
		t.Errorf("assess rows = %d, want 2 (one per document)", len(payload.Rows))
	}

	sspOut, sspErr, code := run(t, []string{
		"ssp", "--controls", fixture("testdata/controls-protected.json"),
		"--system", "s", "--profile", "#ISM_PROTECTED", "--component-def", "-", "--format", "json",
	}, arr)
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, sspErr)
	}
	var sspDoc struct {
		SystemSecurityPlan struct {
			SystemImplementation struct {
				Components []struct {
					Name string `json:"name"`
				} `json:"components"`
			} `json:"system-implementation"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal([]byte(sspOut), &sspDoc); err != nil {
		t.Fatalf("ssp json not parseable: %v", err)
	}
	if got := len(sspDoc.SystemSecurityPlan.SystemImplementation.Components); got != 3 {
		t.Errorf("ssp components = %d, want 3 (the system plus one per document)", got)
	}
}

// TestComponentDefDirPipesIntoAssess closes the pipeline the README documents.
// The tree is source-bearing, so the authored document carries OSCAL
// control-implementations and assess harvests one row per supported control
// instead of an empty workbook (the manifest's controls used to be copied onto
// the component as a non-OSCAL `controls` field that assess cannot read).
func TestComponentDefDirPipesIntoAssess(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json",
		`{"name":"aws-kms","type":"service","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)

	cdOut, cdErr, code := run(t, []string{"component-def", "--dir", root, "--provider", "aws"}, "")
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, cdErr)
	}
	so, se, code := run(t, []string{"assess", "--component-def", "-", "--format", "json"}, cdOut)
	if code != 0 {
		t.Fatalf("assess exit = %d, want 0: %s", code, se)
	}
	var payload struct {
		Rows []struct {
			Domain    string `json:"Domain"`
			ControlID string `json:"ControlID"`
			Source    string `json:"Source"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(so), &payload); err != nil {
		t.Fatalf("assess json not parseable: %v\n%s", err, so)
	}
	if len(payload.Rows) != 1 {
		t.Fatalf("harvested rows = %d, want 1:\n%s", len(payload.Rows), so)
	}
	if payload.Rows[0].ControlID != "ism-1405" {
		t.Errorf("harvested control = %q, want ism-1405", payload.Rows[0].ControlID)
	}
	if payload.Rows[0].Domain != "aws-kms" {
		t.Errorf("harvested domain = %q, want aws-kms", payload.Rows[0].Domain)
	}
}

// TestComponentDefSourceFlagFillsMissingPerFileSource keeps the common case one
// flag: a tree of ISM services shares one control source, so --source supplies
// the URI for every file that omits its own.
func TestComponentDefSourceFlagFillsMissingPerFileSource(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","controls":["ism-1405"]}`)

	so, se, code := run(t, []string{
		"component-def", "--dir", root, "--provider", "aws",
		"--source", "https://example.gov/ism-catalog.json",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	var doc struct {
		ComponentDefinition struct {
			Components []struct {
				ControlImps []struct {
					Source string `json:"source"`
				} `json:"control-implementations"`
			} `json:"components"`
		} `json:"component-definition"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("component-def json not parseable: %v", err)
	}
	cis := doc.ComponentDefinition.Components[0].ControlImps
	if len(cis) != 1 || cis[0].Source != "https://example.gov/ism-catalog.json" {
		t.Errorf("control-implementations = %+v, want one with the --source URI", cis)
	}
}

// TestComponentDefMissingSourceIsAnError pins the provenance boundary: OSCAL
// requires control-implementation.source and the tool has no basis to invent
// one, so a tree of controls with no source fails loudly instead of emitting a
// document with an empty href.
func TestComponentDefMissingSourceIsAnError(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","controls":["ism-1405"]}`)

	_, se, code := run(t, []string{"component-def", "--dir", root}, "")
	if code == 0 {
		t.Fatal("expected a non-zero exit for controls without a source")
	}
	if !strings.Contains(se, "source") {
		t.Errorf("error does not point at the missing source:\n%s", se)
	}
}

// TestComponentDefDirPipesIntoValidate closes the authoring loop for a whole
// tree: validate checks every document in the array --dir emits, so the
// multi-provider emission can be gated in CI without splitting it per provider.
func TestComponentDefDirPipesIntoValidate(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json",
		`{"name":"aws-kms","type":"service","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)
	writeMount(t, root, "gcp/gcs.json",
		`{"name":"gcs","type":"service","controls":["ism-1984"],"source":"https://example.gov/ism-catalog.json"}`)

	so, se, code := run(t, []string{"component-def", "--dir", root}, "")
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, se)
	}
	out, errOut, code := run(t, []string{"validate", "--file", "-"}, so)
	if code != 0 {
		t.Fatalf("validate exit = %d, want 0: %s", code, errOut)
	}
	if !strings.Contains(out, "conformant component-definition") {
		t.Errorf("validate output missing the conformance line:\n%s", out)
	}
}

// TestAssessTextOmitsEmptySourceID keeps the text view readable for an authored
// document: a flat manifest lists control ids without benchmark numbering, so
// there is no source-id to show and "[domain] id () — ..." reads as a bug.
func TestAssessTextOmitsEmptySourceID(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json",
		`{"name":"aws-kms","type":"service","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)

	cdOut, cdErr, code := run(t, []string{"component-def", "--dir", root, "--provider", "aws"}, "")
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, cdErr)
	}
	so, se, code := run(t, []string{"assess", "--component-def", "-", "--format", "text"}, cdOut)
	if code != 0 {
		t.Fatalf("assess exit = %d, want 0: %s", code, se)
	}
	if strings.Contains(so, "()") {
		t.Errorf("assess text emits empty parentheses:\n%s", so)
	}
	if !strings.Contains(so, "[aws-kms] ism-1405") {
		t.Errorf("assess text missing the control line:\n%s", so)
	}
}
