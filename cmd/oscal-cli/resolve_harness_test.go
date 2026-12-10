package main_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// resolveCompositeFixture is the composite profile + two sibling catalogues
// (CIRMP flat, AESCSF nested-groups) under testdata/resolve-composite/.
func resolveCompositeFixture() string { return fixture("testdata/resolve-composite") }

func TestResolveCombinesCataloguesIntoAssessedList(t *testing.T) {
	profile := resolveCompositeFixture() + "/composite.profile.json"
	so, se, code := run(t, []string{"resolve", "--profile", profile, "--format", "text"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr: %s", code, se)
	}
	// both catalogues' selected controls must appear in the flat list
	for _, want := range []string{"CIRMP-S6", "CIRMP-S8B", "access-1h", "architecture-2b"} {
		if !strings.Contains(so, want) {
			t.Errorf("resolved list missing %q\n%s", want, so)
		}
	}
	// unselected controls from either catalogue must NOT appear
	for _, not := range []string{"CIRMP-S9", "access-9z"} {
		if strings.Contains(so, not) {
			t.Errorf("resolved list wrongly included %q\n%s", not, so)
		}
	}
	// order follows imports: CIRMP first, then AESCSF
	if strings.Index(so, "CIRMP-S6") > strings.Index(so, "access-1h") {
		t.Errorf("expected CIRMP controls before AESCSF controls in the list:\n%s", so)
	}
}

func TestResolveJSONIsMachineReadable(t *testing.T) {
	profile := resolveCompositeFixture() + "/composite.profile.json"
	so, se, code := run(t, []string{"resolve", "--profile", profile, "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr: %s", code, se)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("resolve --format json is not valid JSON: %v\n%s", err, so)
	}
	if doc["catalog"] == nil {
		t.Fatalf("resolve --format json missing catalog root (an OSCAL catalog is the portable form): %s", so)
	}
}

// TestResolveJSONMetadataIsNISTConformant: the emitted OSCAL catalog must carry
// the metadata fields the NIST catalog JSON Schema REQUIRES (title, version,
// last-modified, oscal-version) or it is not actually OSCAL. The tool claiming
// to emit OSCAL must pass its own reference schema.
func TestResolveJSONMetadataIsNISTConformant(t *testing.T) {
	profile := resolveCompositeFixture() + "/composite.profile.json"
	so, se, code := run(t, []string{"resolve", "--profile", profile, "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr: %s", code, se)
	}
	var doc struct {
		Catalog struct {
			Metadata map[string]any `json:"metadata"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("resolve --format json is not valid JSON: %v\n%s", err, so)
	}
	if doc.Catalog.Metadata == nil {
		t.Fatalf("catalog.metadata missing:\n%s", so)
	}
	for _, required := range []string{"title", "version", "last-modified", "oscal-version"} {
		if v, ok := doc.Catalog.Metadata[required]; !ok || v == "" {
			t.Errorf("catalog.metadata.%s missing or empty (required by the NIST catalog schema)", required)
		}
	}
}

func TestResolveStrictOnMissingImport(t *testing.T) {
	// point the profile's imports at a sibling that does not exist -> error
	dir := t.TempDir()
	profile := "{\"profile\":{\"imports\":[{\"href\":\"nowhere.json\"}]}}"
	if err := writeTemp(dir, "p.profile.json", profile); err != nil {
		t.Fatal(err)
	}
	_, se, code := run(t, []string{"resolve", "--profile", dir + "/p.profile.json", "--format", "json"}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit for an unresolvable import (strict, not silent)")
	}
	if !strings.Contains(se, "cannot resolve") && !strings.Contains(se, "no such file") {
		t.Errorf("stderr should explain the failed import, got:\n%s", se)
	}
}

func TestResolveRequiresProfileFlag(t *testing.T) {
	_, se, code := run(t, []string{"resolve", "--format", "text"}, "")
	if code == 0 {
		t.Fatal("expected usage error (exit 2) with no --profile")
	}
	if !strings.Contains(se, "profile") {
		t.Errorf("stderr should name the --profile flag, got:\n%s", se)
	}
}

func writeTemp(dir, name, content string) error {
	return os.WriteFile(dir+"/"+name, []byte(content), 0o600)
}
