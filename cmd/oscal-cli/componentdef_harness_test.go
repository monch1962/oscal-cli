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
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]}`)
	writeMount(t, root, "aws/aws-s3.json", `{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}`)
	writeMount(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","capability":"object-storage","controls":["ism-1984"]}`)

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

func TestComponentDefDirWithoutProviderEmitsJSONL(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","controls":["ism-1405"]}`)
	writeMount(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","controls":["ism-1984"]}`)

	so, se, code := run(t, []string{"component-def", "--dir", root, "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(so, `"provider": "aws"`) || !strings.Contains(so, `"provider": "gcp"`) {
		t.Errorf("expected one record per provider (aws and gcp), got: %s", so[:400])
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
		`[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]}]`)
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
	manifest := `[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]},
{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}]`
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
					Name  string `json:"name"`
					Props []struct {
						Name  string `json:"name"`
						Value string `json:"value"`
					} `json:"props,omitempty"`
				} `json:"system-components"`
			} `json:"system-implementation"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal([]byte(sspOut), &doc); err != nil {
		t.Fatalf("ssp json not valid: %v\n%s", err, sspOut)
	}
	got := doc.SystemSecurityPlan.SystemImplementation.Components
	if len(got) != 2 {
		t.Fatalf("system-components len = %d, want 2", len(got))
	}
	if got[0].Name != "aws-kms" || got[0].UUID == "" {
		t.Errorf("component[0] = name %q uuid %q, want aws-kms with a uuid", got[0].Name, got[0].UUID)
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
	manifest := `[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]},
{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}]`
	cdOut, _, code := run(t, []string{"component-def", "--manifest", "-", "--format", "json"}, manifest)
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0", code)
	}
	sspOut, sspErr, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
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
