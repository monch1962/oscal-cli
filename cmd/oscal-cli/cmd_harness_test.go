// Subprocess harness for the oscal-cli command.
//
// The verbs are thin wiring over tested packages, but the wiring itself (flag
// parsing, stdin routing, exit codes, "unknown verb" handling) deserves a
// safety net. The honest way to exercise package main is to build the real
// binary once and exec it as a subprocess — this tests the actual main(), not
// a mocked internals shim.
package main_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/monch1962/oscal-cli/internal/poam"
	"github.com/xuri/excelize/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// bin is the path to a freshly built oscal-cli binary, created once in
// TestMain and reused by every test.
var bin string

// root is the repo root (the test file lives at <root>/cmd/oscal-cli/), used
// to locate testdata fixtures and to build from the module.
var root string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "oscal-cli-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bin = filepath.Join(dir, "oscal-cli")

	// The test runs with cwd = the package dir; the module root is two up.
	wd, _ := os.Getwd()
	root = filepath.Dir(filepath.Dir(wd))

	build := exec.Command("go", "build", "-o", bin, "./cmd/oscal-cli")
	build.Dir = root
	out, err := build.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "go build failed: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// run executes the binary with the given args and optional stdin, returning
// stdout, stderr, and the process exit code.
func run(t *testing.T, args []string, stdin string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var so, se bytes.Buffer
	cmd.Stdout = &so
	cmd.Stderr = &se
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("exec %v: %v", args, err)
	}
	return so.String(), se.String(), code
}

// fixture returns the absolute path of a repo fixture file (testdata/... etc).
func fixture(rel string) string {
	return filepath.Join(root, rel)
}

// TestCmdProfileMultiCatalogue: the real CLI verb with repeatable --import
// flags authors a multi-source profile; the emitted profile imports each
// catalogue in order and adds a merge.custom group per source.
func TestCmdProfileMultiCatalogue(t *testing.T) {
	dir := t.TempDir()
	ism := `{"catalog":{"uuid":"ism","metadata":{"title":"ISM controls","version":"1"},
  "controls":[{"id":"ism-1","title":"Logging"},{"id":"ism-2","title":"Identity"}]}}`
	aes := `{"catalog":{"uuid":"aes","metadata":{"title":"AESCSF","version":"2"},
  "controls":[{"id":"threat-1l","title":"Vuln monitoring"},{"id":"asset-3d","title":"Asset inventory"}]}}`
	writeTmp := func(name, doc string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(doc), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	a := writeTmp("ism.catalog.json", ism)
	b := writeTmp("aescsf.catalog.json", aes)

	so, se, code := run(t, []string{
		"profile",
		"--title", "multi",
		"--version", "1",
		"--import", a + ":ism-1",
		"--import", b,
	}, "")
	if code != 0 {
		t.Fatalf("profile multi exit=%d stderr: %s", code, se)
	}
	var pb struct {
		Profile struct {
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
			Merge struct {
				Custom struct {
					Groups []struct{} `json:"groups"`
				} `json:"custom"`
			} `json:"merge"`
		} `json:"profile"`
	}
	if err := json.Unmarshal([]byte(so), &pb); err != nil {
		t.Fatalf("cli multi profile not valid JSON: %v\n%s", err, so)
	}
	if len(pb.Profile.Imports) != 2 {
		t.Fatalf("cli profile: got %d imports, want 2\n%s", len(pb.Profile.Imports), so)
	}
	if pb.Profile.Imports[0].Href != "ism.catalog.json" || pb.Profile.Imports[1].Href != "aescsf.catalog.json" {
		t.Errorf("cli import order wrong: %q %q", pb.Profile.Imports[0].Href, pb.Profile.Imports[1].Href)
	}
	if got := strings.Join(pb.Profile.Imports[0].Include[0].WithIDs, ","); got != "ism-1" {
		t.Errorf("first import with-ids = %q, want ism-1", got)
	}
	// second import had no ids -> selects ALL of that catalogue
	if got2 := strings.Join(pb.Profile.Imports[1].Include[0].WithIDs, ","); got2 != "threat-1l,asset-3d" {
		t.Errorf("second import (no ids) should select all, got %q", got2)
	}
	if len(pb.Profile.Merge.Custom.Groups) != 2 {
		t.Errorf("cli multi profile should group per source, got %d groups", len(pb.Profile.Merge.Custom.Groups))
	}
}

// TestCmdProfileMultiDanglingFails: a dangling pick in any --import fails loud.
func TestCmdProfileMultiDanglingFails(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "ism.catalog.json")
	if err := os.WriteFile(a, []byte(`{"catalog":{"uuid":"ism","metadata":{"title":"i","version":"1"},"controls":[{"id":"ism-1","title":"L"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, se, code := run(t, []string{
		"profile", "--title", "t", "--version", "1",
		"--import", a + ":NOPE-X",
	}, "")
	if code == 0 {
		t.Fatal("expected a dangling pick in --import to fail")
	}
	if !strings.Contains(se, "NOPE-X") {
		t.Errorf("stderr missing the dangling id: %s", se)
	}
}

// TestCmdProfileTypedBespoke: --bespoke-controls "id:Title,…" builds the
// companion catalogue (written to a sibling file so the profile still resolves)
// and imports it as a final source selecting its controls — the CLI twin of the
// wizard's "type controls directly" path.
func TestCmdProfileTypedBespoke(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "ism.catalog.json")
	if err := os.WriteFile(a, []byte(`{"catalog":{"uuid":"ism","metadata":{"title":"i","version":"1"},
  "controls":[{"id":"ism-1","title":"Logging"},{"id":"ism-2","title":"Identity"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "combined.json")
	so, se, code := run(t, []string{
		"profile",
		"--title", "t", "--version", "1",
		"--import", a + ":ism-1",
		"--bespoke-controls", "org-1:SecOps runbook,org-2:Vendor let-slips",
		"--out", out,
	}, "")
	if code != 0 {
		t.Fatalf("profile --bespoke-controls exit=%d stderr: %s", code, se)
	}
	_ = so
	// the profile imports the bespoke catalogue by basename
	raw, _ := os.ReadFile(out)
	var pb struct {
		Profile struct {
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(raw, &pb); err != nil {
		t.Fatalf("cli typed-bespoke profile not valid JSON: %v\n%s", err, raw)
	}
	if len(pb.Profile.Imports) != 2 {
		t.Fatalf("got %d imports, want 2 (source + typed bespoke)\n%s", len(pb.Profile.Imports), raw)
	}
	lastHref := pb.Profile.Imports[1].Href
	// the sibling bespoke catalogue the CLI wrote must exist and resolve
	bespokePath := filepath.Join(dir, lastHref)
	if _, err := os.Stat(bespokePath); err != nil {
		t.Fatalf("CLI did not write the typed-bespoke catalogue %q (err: %v)", lastHref, err)
	}
	if got := strings.Join(pb.Profile.Imports[1].Include[0].WithIDs, ","); got != "org-1,org-2" {
		t.Errorf("typed bespoke should select all its controls, got %q", got)
	}

	// resolve the authored profile end-to-end (siblings present)
	rso, rse, rcode := run(t, []string{"resolve", "--profile", out, "--format", "json"}, "")
	if rcode != 0 {
		t.Fatalf("resolve typed-bespoke profile: exit=%d stderr: %s", rcode, rse)
	}
	var rc struct {
		Catalog struct {
			Groups []struct {
				Controls []struct {
					ID string `json:"id"`
				} `json:"controls"`
			} `json:"groups"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal([]byte(rso), &rc); err != nil {
		t.Fatalf("resolve output not valid: %v", err)
	}
	ids := map[string]bool{}
	for _, g := range rc.Catalog.Groups {
		for _, c := range g.Controls {
			ids[c.ID] = true
		}
	}
	if !ids["org-1"] || !ids["org-2"] {
		t.Errorf("typed bespoke controls missing from resolve: %+v", ids)
	}
}

func TestApplyListsInScopeControls(t *testing.T) {
	so, _, code := run(t, []string{"apply", "--catalog", fixture("testdata/ism-catalog.json"), "--classification", "PROTECTED"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	for _, want := range []string{"ism-1637", "ism-1570"} {
		if !strings.Contains(so, want) {
			t.Errorf("apply output missing %q\n%s", want, so)
		}
	}
	// An out-of-scope classification from the same catalog must not appear.
	if strings.Contains(so, "ism-9000") {
		t.Errorf("apply included an out-of-scope control:\n%s", so)
	}
}

func TestApplyJSONIsMachineReadable(t *testing.T) {
	so, _, code := run(t, []string{"apply", "--catalog", fixture("testdata/ism-catalog.json"), "--classification", "PROTECTED", "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(so), &arr); err != nil {
		t.Fatalf("json output is not a control array: %v\n%s", err, so)
	}
	if len(arr) == 0 {
		t.Fatal("json output is an empty array")
	}
}

func TestApplyRequiresBaseline(t *testing.T) {
	// No classification or essential-eight -> usage error, non-zero exit.
	_, _, code := run(t, []string{"apply", "--catalog", fixture("testdata/ism-catalog.json")}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when no baseline is selected")
	}
}

func TestDiffOldToNew(t *testing.T) {
	so, _, code := run(t, []string{
		"diff",
		"--old", fixture("testdata/ism-catalog-old.json"),
		"--new", fixture("testdata/ism-catalog.json"),
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	// The two fixture catalogs differ by at least one control id.
	for _, want := range []string{"added:", "removed:", "changed:"} {
		if !strings.Contains(so, want) {
			t.Errorf("diff output missing %q\n%s", want, so)
		}
	}
}

func TestDiffJSONCounts(t *testing.T) {
	so, _, code := run(t, []string{
		"diff",
		"--old", fixture("testdata/ism-catalog-old.json"),
		"--new", fixture("testdata/ism-catalog.json"),
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	var res struct {
		Added        []string `json:"added"`
		Total        int      `json:"total"`
		AddedCount   int      `json:"added_count"`
		RemovedCount int      `json:"removed_count"`
		ChangedCount int      `json:"changed_count"`
	}
	if err := json.Unmarshal([]byte(so), &res); err != nil {
		t.Fatalf("json output: %v", err)
	}
	if res.Total != res.AddedCount+res.RemovedCount+res.ChangedCount {
		t.Errorf("total %d != sum of counts", res.Total)
	}
}

func TestDiffRequiresBothFiles(t *testing.T) {
	_, _, code := run(t, []string{"diff", "--old", fixture("testdata/ism-catalog.json")}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when both diff inputs are not given")
	}
}

func TestMatrixCSV(t *testing.T) {
	so, _, code := run(t, []string{"matrix", "--controls", fixture("testdata/controls-protected.json"), "--format", "csv"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	lines := strings.Split(strings.TrimRight(so, "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("csv has <2 lines:\n%s", so)
	}
	header := "id,title,classification,essential_eight,sector,regulators,mapped_frameworks"
	if lines[0] != header {
		t.Errorf("csv header = %q, want %q", lines[0], header)
	}
}

func TestMapEvaluatesPolicyViaCLI(t *testing.T) {
	so, _, code := run(t, []string{
		"map",
		"--controls", fixture("testdata/controls-protected.json"),
		"--policy", fixture("data/au_mapping.rego"),
		"--format", "csv",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, so)
	}
	// A mapped control carries at least one framework tag (not an empty
	// mapped_frameworks column).
	if strings.Contains(so, "\n") {
		for _, line := range strings.Split(strings.TrimRight(so, "\n"), "\n")[1:] {
			cols := strings.Split(line, ",")
			if len(cols) < 7 {
				t.Errorf("short csv row: %q", line)
				continue
			}
			if cols[6] == "" {
				t.Errorf("a control has an empty mapped_frameworks column: %q", line)
			}
		}
	}
}

func TestSSPFromStdinControlsIsValidOSCAL(t *testing.T) {
	// legacy --format controls | ssp --controls - --format json is the classic
	// pipe the demo runs; validate accepts that path too.
	legacyOut, legacyErr, code := run(t, []string{"legacy", "--input", fixture("data/work/adapter_rows.json"), "--format", "controls"}, "")
	if code != 0 {
		t.Fatalf("legacy exit = %d, want 0: %s", code, legacyErr)
	}
	sspOut, sspErr, code := run(t, []string{"ssp", "--controls", "-", "--system", "core-banking", "--profile", "#ISM_PROTECTED", "--format", "json"}, legacyOut)
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, sspErr)
	}
	valOut, valErr, code := run(t, []string{"validate", "--file", "-"}, sspOut)
	if code != 0 {
		t.Fatalf("validate exit = %d, want 0: %s\n%s", code, valErr, sspOut)
	}
	if !strings.Contains(valOut, "is a conformant system-security-plan document") {
		t.Errorf("validate output missing conformance line:\n%s", valOut)
	}
}

func TestSSPRequiresSystemID(t *testing.T) {
	so, _, code := run(t, []string{"ssp", "--controls", fixture("testdata/controls-protected.json")}, "")
	_ = so
	if code == 0 {
		t.Fatal("expected non-zero exit when ssp system id is missing")
	}
}

func TestSSPComponentsFlagEmitsSystemComponents(t *testing.T) {
	so, se, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--profile", "#ISM_PROTECTED",
		"--components", "core-bank-db=c1f0e0b0-0000-4000-8000-000000000001,api-gateway=c1f0e0b0-0000-4000-8000-000000000002",
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	var doc struct {
		SystemSecurityPlan struct {
			SystemImplementation struct {
				Components []struct {
					UUID  string `json:"uuid"`
					Title string `json:"title"`
					Type  string `json:"type"`
				} `json:"components"`
			} `json:"system-implementation"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("ssp json not valid: %v\n%s", err, so)
	}
	got := doc.SystemSecurityPlan.SystemImplementation.Components
	if len(got) != 3 {
		t.Fatalf("components len = %d, want 3 (the system plus the two named assets)", len(got))
	}
	if got[0].Type != "this-system" {
		t.Errorf("component[0] type = %q, want this-system", got[0].Type)
	}
	got = got[1:]
	want := map[string]string{
		"core-bank-db": "c1f0e0b0-0000-4000-8000-000000000001",
		"api-gateway":  "c1f0e0b0-0000-4000-8000-000000000002",
	}
	for _, c := range got {
		if want[c.Title] != c.UUID {
			t.Errorf("component %q uuid = %q, want %q", c.Title, c.UUID, want[c.Title])
		}
		if c.Type == "" {
			t.Errorf("component %q has no type", c.Title)
		}
		want[c.Title] = "" // mark seen
	}
}

func TestSSPComponentsFlagRejectsMalformed(t *testing.T) {
	_, se, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--profile", "#ISM_PROTECTED",
		"--components", "bogus", // not name=uuid
		"--format", "json",
	}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit for a malformed --components value")
	}
	if !strings.Contains(se, "invalid component") {
		t.Errorf("stderr missing 'invalid component':\n%s", se)
	}
}

func TestLegacyConnectorXLSX(t *testing.T) {
	// legacy --connector xlsx extracts rows from a real workbook and then
	// normalizes them, so the walkthrough's "paste and run" is one command.
	so, se, code := run(t, []string{"legacy", "--connector", "xlsx", "--input", fixture("data/work/meridian-asset-register.xlsx")}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(so, "accepted: 7") {
		t.Errorf("xlsx connector output missing 'accepted: 7':\n%s", so)
	}
	if !strings.Contains(so, "core-banking  ism-1405  Implemented") {
		t.Errorf("xlsx connector output missing expected accepted row:\n%s", so)
	}
}

func TestLegacyConnectorPDF(t *testing.T) {
	// Same for PDF: mutool must be on PATH for the extraction step. The CI
	// runner does not ship mutool, so skip the end-to-end path exactly as the
	// legacypdf package test does; the parse layer is covered by pure tests.
	if _, err := exec.LookPath("mutool"); err != nil {
		t.Skip("mutool not on PATH; skipping PDF connector")
	}
	so, se, code := run(t, []string{"legacy", "--connector", "pdf", "--input", fixture("data/work/meridian-policy-review.pdf")}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(so, "accepted: 8") {
		t.Errorf("pdf connector output missing 'accepted: 8':\n%s", so)
	}
}

func TestLegacyConnectorUnknownValue(t *testing.T) {
	_, _, code := run(t, []string{"legacy", "--connector", "docx", "--input", fixture("data/work/adapter_rows.json")}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit for an unsupported connector value")
	}
}

func TestLegacySurfacesConflict(t *testing.T) {
	so, _, code := run(t, []string{"legacy", "--input", fixture("data/work/adapter_rows.json")}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	// The adapter_rows fixture has a Confluence row that contradicts the Excel
	// export for core-banking / ism-1405; it must surface as [CONFLICT].
	if !strings.Contains(so, "CONFLICT") {
		t.Errorf("legacy output missing conflict flag:\n%s", so)
	}
	for _, want := range []string{"accepted:", "review queue"} {
		if !strings.Contains(so, want) {
			t.Errorf("legacy output missing %q\n%s", want, so)
		}
	}
}

func TestLegacyJSONRoundTrip(t *testing.T) {
	so, _, code := run(t, []string{"legacy", "--input", fixture("data/work/adapter_rows.json"), "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	var res struct {
		Accepted    []any `json:"accepted"`
		ReviewQueue []any `json:"review_queue"`
	}
	if err := json.Unmarshal([]byte(so), &res); err != nil {
		t.Fatalf("legacy --format json output not valid: %v\n%s", err, so)
	}
	if len(res.Accepted)+len(res.ReviewQueue) == 0 {
		t.Error("legacy json produced no rows at all")
	}
}

func TestValidateAcceptsValidCatalog(t *testing.T) {
	so, _, code := run(t, []string{"validate", "--file", fixture("testdata/ism-catalog.json")}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, so)
	}
	if !strings.Contains(so, "conformant catalog") {
		t.Errorf("validate output missing conformance line:\n%s", so)
	}
}

// TestValidateJSONFormatExitsNonZeroOnInvalid pins the exit contract of the
// machine-readable mode. --format json is the option a CI gate is most likely
// to choose, and it used to print {"ok":false} and exit 0: a pipeline keyed on
// the exit code passed every document, including one with no uuid and no
// controls. Text mode has always exited 1, so the option changed the verdict.
func TestValidateJSONFormatExitsNonZeroOnInvalid(t *testing.T) {
	// A catalog with no uuid and no controls: structurally unusable.
	bad := `{"catalog":{"metadata":{"title":"t","version":"1"}}}`

	so, se, code := run(t, []string{"validate", "--file", "-", "--format", "json"}, bad)
	if code != 1 {
		t.Fatalf("validate --format json on an invalid document: exit = %d, want 1 (stderr: %s)", code, se)
	}
	var res struct {
		OK       bool     `json:"ok"`
		Problems []string `json:"problems"`
	}
	if err := json.Unmarshal([]byte(so), &res); err != nil {
		t.Fatalf("json output not parseable: %v\n%s", err, so)
	}
	if res.OK {
		t.Errorf("invalid document reported ok:true:\n%s", so)
	}
	if len(res.Problems) == 0 {
		t.Errorf("invalid document reported no problems:\n%s", so)
	}

	// The valid direction must keep exiting 0, so the fix cannot be "always 1".
	if _, _, code := run(t, []string{"validate", "--file", fixture("testdata/ism-catalog.json"), "--format", "json"}, ""); code != 0 {
		t.Errorf("valid document with --format json: exit = %d, want 0", code)
	}
}

// urlServer serves a fixture file over HTTP so tests can exercise ingestion
// from a URL without touching the network. It returns a base URL and the
// path component for the fixture.
func urlServer(t *testing.T, rel string) (string, string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("read fixture %s: %v", rel, err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/catalog", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL, "/catalog"
}

func TestMatrixIRAPCatalogFromURL(t *testing.T) {
	base, path := urlServer(t, "testdata/ism-catalog-irap.json")
	so, _, code := run(t, []string{"matrix", "--irap", "--catalog", base + path, "--format", "csv"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, so)
	}
	if !strings.Contains(so, "ism-0043") {
		t.Errorf("matrix --irap from URL missing ism-0043:\n%s", so)
	}
}

func TestMatrixIRAPCatalogFromStdin(t *testing.T) {
	data, err := os.ReadFile(fixture("testdata/ism-catalog-irap.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	so, _, code := run(t, []string{"matrix", "--irap", "--catalog", "-", "--format", "csv"},
		string(data))
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, so)
	}
	if !strings.Contains(so, "ism-0043") {
		t.Errorf("matrix --irap from stdin missing ism-0043:\n%s", so)
	}
}

func TestApplyCatalogFromURL(t *testing.T) {
	base, path := urlServer(t, "testdata/ism-catalog.json")
	so, se, code := run(t, []string{"apply", "--catalog", base + path, "--classification", "PROTECTED"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, se)
	}
	for _, want := range []string{"ism-1637", "ism-1570"} {
		if !strings.Contains(so, want) {
			t.Errorf("apply from URL output missing %q\n%s", want, so)
		}
	}
}

func TestDiffFromURL(t *testing.T) {
	base, path := urlServer(t, "testdata/ism-catalog.json")
	oldURL := base + path
	so, se, code := run(t, []string{"diff", "--old", oldURL, "--new", fixture("testdata/ism-catalog-old.json")}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, se)
	}
	if !strings.Contains(so, "added:") {
		t.Errorf("diff from URL output missing added list:\n%s", so)
	}
}

func TestValidateFromURL(t *testing.T) {
	base, path := urlServer(t, "testdata/ism-catalog.json")
	so, se, code := run(t, []string{"validate", "--file", base + path}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, se)
	}
	if !strings.Contains(so, "conformant catalog") {
		t.Errorf("validate from URL missing conformance line:\n%s", so)
	}
}

func TestMapPolicyFromURL(t *testing.T) {
	base, path := urlServer(t, "data/au_mapping.rego")
	so, se, code := run(t, []string{
		"map",
		"--controls", fixture("testdata/controls-protected.json"),
		"--policy", base + path,
		"--format", "csv",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, se)
	}
	if !strings.Contains(so, "apra-cps234") {
		t.Errorf("map with URL policy missing mapped framework:\n%s", so)
	}
}

func TestLegacyInputFromURL(t *testing.T) {
	base, path := urlServer(t, "data/work/adapter_rows.json")
	so, se, code := run(t, []string{"legacy", "--input", base + path}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, se)
	}
	if !strings.Contains(so, "accepted:") {
		t.Errorf("legacy from URL missing accepted summary:\n%s", so)
	}
}

func TestUnknownVerbFails(t *testing.T) {
	_, se, code := run(t, []string{"frobnicate"}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit for unknown verb")
	}
	if !strings.Contains(se, "unknown verb") {
		t.Errorf("stderr missing 'unknown verb':\n%s", se)
	}
}

func TestHelpShowsVerbs(t *testing.T) {
	// usage() writes to stderr by design, so read stderr, not stdout.
	_, se, code := run(t, []string{"help"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	for _, want := range []string{"apply", "diff", "matrix", "ssp", "map", "validate", "legacy", "fetch", "findings", "components"} {
		if !strings.Contains(se, want) {
			t.Errorf("help output missing verb %q", want)
		}
	}
}

func TestMatrixIRAPFromCatalog(t *testing.T) {
	so, _, code := run(t, []string{"matrix", "--irap", "--catalog", fixture("testdata/ism-catalog-irap.json")}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	for _, want := range []string{"ism-0009", "ism-0043", "authorising officer", "_(to complete)_"} {
		if !strings.Contains(so, want) {
			t.Errorf("matrix --irap output missing %q\n%s", want, so)
		}
	}
	// The ISM statement with an embedded newline must not split the table row:
	// the ism-0043 row must be on a single line.
	for _, line := range strings.Split(strings.TrimRight(so, "\n"), "\n") {
		if strings.HasPrefix(line, "| ism-0043") && !strings.HasSuffix(line, "| _(to complete)_ | _(to complete)_ |") {
			t.Errorf("ism-0043 row not well-formed:\n%q", line)
		}
	}
}

func TestMatrixIRAPFromControlsCSV(t *testing.T) {
	so, _, code := run(t, []string{
		"matrix", "--irap", "--controls", fixture("testdata/controls-protected.json"), "--format", "csv",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	lines := strings.Split(strings.TrimRight(so, "\n"), "\n")
	header := "control_id,label,title,statement,applicability,essential_eight,implementation,evidence,assessor_finding"
	if lines[0] != header {
		t.Errorf("csv header = %q, want %q", lines[0], header)
	}
	if len(lines) < 2 {
		t.Fatalf("csv has <2 lines:\n%s", so)
	}
}

func TestMatrixIRAPJSONHasNoteAndRows(t *testing.T) {
	so, _, code := run(t, []string{"matrix", "--irap", "--catalog", fixture("testdata/ism-catalog-irap.json"), "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	var res struct {
		Rows []struct {
			ControlID      string `json:"control_id"`
			Statement      string `json:"statement"`
			Implementation string `json:"implementation"`
			Evidence       string `json:"evidence"`
		} `json:"rows"`
		Note string `json:"note"`
	}
	if err := json.Unmarshal([]byte(so), &res); err != nil {
		t.Fatalf("matrix --irap json not valid: %v\n%s", err, so)
	}
	if len(res.Rows) != 2 {
		t.Errorf("expected 2 rows, got %d", len(res.Rows))
	}
	if !strings.Contains(res.Note, "does not assert") {
		t.Errorf("json note missing honesty text: %q", res.Note)
	}
}

func TestMatrixIRAPXLSXWritesProtectedFile(t *testing.T) {
	// A .xlsx is a binary ZIP (starts with the 'PK' magic) with a protected
	// structural sheet; --out is required for this format.
	tmp := filepath.Join(t.TempDir(), "irap-scaffold.xlsx")
	_, se, code := run(t, []string{
		"matrix", "--irap", "--catalog", fixture("testdata/ism-catalog-irap.json"),
		"--format", "xlsx", "--out", tmp,
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read output workbook: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("workbook file is empty")
	}
	// A real .xlsx opens as a ZIP whose local header begins with 'PK'.
	if !strings.HasPrefix(string(data), "PK") {
		t.Errorf("output does not start with the zip magic 'PK' (got %q)", string(data[:2]))
	}
}

func TestMatrixIRAPXLSXRequiresOut(t *testing.T) {
	// --format xlsx without --out must fail loudly rather than corrupt a pipe.
	_, se, code := run(t, []string{
		"matrix", "--irap", "--catalog", fixture("testdata/ism-catalog-irap.json"),
		"--format", "xlsx",
	}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when --out is missing for --format xlsx")
	}
	if !strings.Contains(se, "--format xlsx requires --out") {
		t.Errorf("stderr missing required-out message:\n%s", se)
	}
}

func TestFindingsEmitsAssessmentResults(t *testing.T) {
	// Round-trip through the real binary: emit the IRAP scaffold workbook from
	// the controls fixture, then ingest it back with the findings verb and
	// check the result parses as an OSCAL assessment-results document.
	wb := filepath.Join(t.TempDir(), "scaffold.xlsx")
	_, se, code := run(t, []string{
		"matrix", "--irap", "--controls", fixture("testdata/controls-protected.json"),
		"--format", "xlsx", "--out", wb,
	}, "")
	if code != 0 {
		t.Fatalf("matrix --irap xlsx exit = %d, want 0: %s", code, se)
	}
	so, se2, code := run(t, []string{
		"findings",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core",
		"--input", wb,
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d, want 0: %s", code, se2)
	}
	var doc struct {
		AssessmentResults struct {
			ImportAP struct {
				Href string `json:"href"`
			} `json:"import-ap"`
			Results []struct {
				Start            string `json:"start"`
				ReviewedControls struct {
					ControlSelections []struct {
						IncludeControls []struct {
							ControlID string `json:"control-id"`
						} `json:"include-controls"`
					} `json:"control-selections"`
				} `json:"reviewed-controls"`
				Findings []any  `json:"findings"`
				Remarks  string `json:"remarks"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("findings json output not valid: %v\n%s", err, so)
	}
	if doc.AssessmentResults.Results == nil {
		t.Fatalf("assessment-results top-level key missing from:\n%s", so)
	}
	if doc.AssessmentResults.ImportAP.Href == "" {
		t.Error("import-ap href missing (required by OSCAL)")
	}
	r := doc.AssessmentResults.Results[0]
	if r.Start == "" || len(r.ReviewedControls.ControlSelections) == 0 {
		t.Errorf("result missing start/reviewed-controls:\n%s", so)
	}
	// An unpopulated scaffold records no determination, so OSCAL has nothing to
	// carry as a finding: the controls stay visible in reviewed-controls and the
	// result remarks say so.
	if len(r.Findings) != 0 {
		t.Errorf("blank workbook produced %d findings, want 0", len(r.Findings))
	}
	if !strings.Contains(r.Remarks, "no assessor determination") {
		t.Errorf("remarks do not disclose the unassessed controls: %q", r.Remarks)
	}
	if n := len(r.ReviewedControls.ControlSelections[0].IncludeControls); n == 0 {
		t.Error("reviewed-controls lists no controls in scope")
	}
}

func TestFindingsRequiresInput(t *testing.T) {
	// Missing --input must fail loudly rather than ingest nothing.
	_, _, code := run(t, []string{
		"findings",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core",
	}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when --input is missing")
	}
}

func TestFindingsRequiresExactlyOneControlSource(t *testing.T) {
	// Both --controls and --catalog together must be rejected: the verb can
	// only validate findings against one control set.
	wb := filepath.Join(t.TempDir(), "scaffold.xlsx")
	_, se, code := run(t, []string{
		"matrix", "--irap", "--controls", fixture("testdata/controls-protected.json"),
		"--format", "xlsx", "--out", wb,
	}, "")
	if code != 0 {
		t.Fatalf("matrix --irap xlsx exit = %d, want 0: %s", code, se)
	}
	_, _, code = run(t, []string{
		"findings",
		"--controls", fixture("testdata/controls-protected.json"),
		"--catalog", fixture("testdata/controls-protected.json"),
		"--system", "core",
		"--input", wb,
	}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when both --controls and --catalog are given")
	}
	// Neither source given -> also non-zero.
	_, _, code = run(t, []string{
		"findings",
		"--system", "core",
		"--input", wb,
	}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when no control source is given")
	}
}

func TestFindingsTextSummary(t *testing.T) {
	// A freshly written scaffold leaves assessor_finding blank, so every
	// finding is 'Not Assessed' — the text summary must echo that status.
	wb := filepath.Join(t.TempDir(), "scaffold.xlsx")
	matrixOut, matrixErr, code := run(t, []string{
		"matrix", "--irap", "--controls", fixture("testdata/controls-protected.json"),
		"--format", "xlsx", "--out", wb,
	}, "")
	if code != 0 {
		t.Fatalf("matrix --irap xlsx exit = %d, want 0: %s", code, matrixErr)
	}
	_ = matrixOut
	so, se, code := run(t, []string{
		"findings",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core",
		"--input", wb,
		"--format", "text",
	}, "")
	if code != 0 {
		t.Fatalf("findings text exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(so, "Not Assessed") {
		t.Errorf("text summary missing status vocabulary word 'Not Assessed':\n%s", so)
	}
	if !strings.Contains(so, "total findings:") {
		t.Errorf("text summary missing total:\n%s", so)
	}
}

func TestComponentsDiffSignalsDrift(t *testing.T) {
	reg := filepath.Join(t.TempDir(), "register.json")
	if err := os.WriteFile(reg, []byte(`[{"name":"core-bank-db","type":"database"},{"name":"retired-app","type":"application"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	st := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(st, []byte(`[{"name":"core-bank-db","type":"database"},{"name":"new-runner","type":"compute"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	so, se, code := run(t, []string{"components", "--register", reg, "--state", st}, "")
	if code != 0 {
		t.Fatalf("components exit = %d, want 0: %s", code, se)
	}
	// register has retired-app, snapshot does not -> stale; snapshot has
	// new-runner, register does not -> unmapped.
	for _, want := range []string{"stale: 1", "retired-app", "unmapped: 1", "new-runner"} {
		if !strings.Contains(so, want) {
			t.Errorf("components text missing %q:\n%s", want, so)
		}
	}
}

func TestComponentsRequiresBothFiles(t *testing.T) {
	_, _, code := run(t, []string{"components", "--register", fixture("testdata/controls-protected.json")}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when --state is missing")
	}
}

func TestComponentsJSONAndDeterminism(t *testing.T) {
	reg := filepath.Join(t.TempDir(), "register.json")
	_ = os.WriteFile(reg, []byte(`[{"name":"db","type":"database"},{"name":"old","type":"app"}]`), 0o644)
	st := filepath.Join(t.TempDir(), "state.json")
	_ = os.WriteFile(st, []byte(`[{"name":"db","type":"database"},{"name":"new","type":"compute"}]`), 0o644)

	args := []string{"components", "--register", reg, "--state", st, "--format", "json"}
	a, _, code := run(t, args, "")
	if code != 0 {
		t.Fatalf("components json exit = %d, want 0", code)
	}
	var doc struct {
		Stale    []string `json:"stale"`
		Unmapped []string `json:"unmapped"`
		Changed  []string `json:"changed"`
	}
	if err := json.Unmarshal([]byte(a), &doc); err != nil {
		t.Fatalf("components json not valid: %v\n%s", err, a)
	}
	if len(doc.Stale) != 1 || doc.Stale[0] != "old" {
		t.Errorf("stale = %v, want [old]", doc.Stale)
	}
	if len(doc.Unmapped) != 1 || doc.Unmapped[0] != "new" {
		t.Errorf("unmapped = %v, want [new]", doc.Unmapped)
	}
	// Determinism: same input, identical bytes.
	b, _, code := run(t, args, "")
	if code != 0 || a != b {
		t.Fatal("components json output is not deterministic")
	}
}

func TestComponentsProvenanceSuffixAppendsProps(t *testing.T) {
	so, se, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--profile", "#ISM_PROTECTED",
		"--components", "core-bank-db=00000000-0000-4000-8000-000000000001@terraform-address:module.rds.aws_db_instance.main",
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(so, "terraform-address") {
		t.Errorf("provenance prop missing from emitted SSP:\n%s", so)
	}
	if strings.Contains(so, "@") {
		t.Errorf("raw @ syntax leaked into output:\n%s", so)
	}
}

func TestComponentsProvenanceRejectsMissingValue(t *testing.T) {
	_, se, _ := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--profile", "#ISM_PROTECTED",
		"--components", "db=00000000-0000-4000-8000-000000000001@terraform-address:",
		"--format", "json",
	}, "")
	if !strings.Contains(se, "invalid component prop") {
		t.Errorf("stderr missing 'invalid component prop':\n%s", se)
	}
}

func TestNoArgsPrintsUsageAndFails(t *testing.T) {
	_, se, code := run(t, nil, "")
	if code == 0 {
		t.Fatal("expected non-zero exit for no arguments")
	}
	if !strings.Contains(se, "Usage:") {
		t.Errorf("stderr missing usage:\n%s", se)
	}
}

// TestFindingsInputAcceptsStdinAndURL pins the input contract the help states
// for every other verb: a path, an http(s) URL, or "-" for stdin. --input was
// the one file flag that called os.ReadFile directly, so the workbook could
// not arrive over a pipe or from a URL and the verb was excluded from the
// tool's own piping story. The transport must not change the document: the
// same workbook over three transports yields the same bytes.
func TestFindingsInputAcceptsStdinAndURL(t *testing.T) {
	wb, err := os.ReadFile(fixture("demo/data/meridian-irap-filled.xlsx"))
	if err != nil {
		t.Fatalf("read workbook: %v", err)
	}
	args := func(input string) []string {
		return []string{
			"findings", "--controls", fixture("demo/data/meridian-controls.json"),
			"--system", "core-banking", "--input", input, "--format", "json",
		}
	}

	fileOut, fileErr, code := run(t, args(fixture("demo/data/meridian-irap-filled.xlsx")), "")
	if code != 0 {
		t.Fatalf("file: exit = %d, want 0: %s", code, fileErr)
	}

	stdinOut, stdinErr, code := run(t, args("-"), string(wb))
	if code != 0 {
		t.Fatalf("stdin: exit = %d, want 0: %s", code, stdinErr)
	}
	if stdinOut != fileOut {
		t.Errorf("stdin produced a different document from the file path")
	}

	base, path := urlServer(t, "demo/data/meridian-irap-filled.xlsx")
	urlOut, urlErr, code := run(t, args(base+path), "")
	if code != 0 {
		t.Fatalf("url: exit = %d, want 0: %s", code, urlErr)
	}
	if urlOut != fileOut {
		t.Errorf("URL produced a different document from the file path")
	}
}

// TestFormatRejectsUnknownValue pins --format as a contract rather than a hint.
// Every verb used to fall through to its default branch on an unrecognised
// value, so `--format ymal` in a scheduled job emitted text (or JSON, for
// component-def) and exited 0: the pipeline got the wrong artifact and no
// error. Unknown values are now a usage error (exit 2) naming the legal set.
func TestFormatRejectsUnknownValue(t *testing.T) {
	// Required flags are deliberately omitted: the format check runs before the
	// required-argument guard, so the failure names the format, not the input.
	verbs := []string{
		"apply", "diff", "matrix", "map", "ssp", "findings",
		"components", "component-def", "validate", "assess", "legacy",
	}
	for _, verb := range verbs {
		t.Run(verb, func(t *testing.T) {
			_, se, code := run(t, []string{verb, "--format", "yaml"}, "")
			if code != 2 {
				t.Fatalf("%s --format yaml: exit = %d, want 2 (stderr: %s)", verb, code, se)
			}
			if !strings.Contains(se, "--format") || !strings.Contains(se, "allowed") {
				t.Errorf("%s: error does not name the flag and the legal values:\n%s", verb, se)
			}
		})
	}
}

// TestMatrixFormatXLSXRequiresIRAP pins the one format/flag combination the
// help already describes: xlsx is the IRAP workbook, so asking for it without
// --irap must fail rather than silently print the markdown matrix.
func TestMatrixFormatXLSXRequiresIRAP(t *testing.T) {
	_, se, code := run(t, []string{
		"matrix", "--controls", fixture("testdata/controls-protected.json"), "--format", "xlsx",
	}, "")
	if code != 2 {
		t.Fatalf("matrix --format xlsx without --irap: exit = %d, want 2 (stderr: %s)", code, se)
	}
	if !strings.Contains(se, "--irap") {
		t.Errorf("error does not point at --irap:\n%s", se)
	}
}

// TestFormatAcceptsItsOwnValues keeps the guard honest: the values each verb
// documents must still run.
func TestFormatAcceptsItsOwnValues(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"apply-json", []string{"apply", "--catalog", fixture("testdata/ism-catalog.json"), "--classification", "PROTECTED", "--format", "json"}},
		{"matrix-csv", []string{"matrix", "--controls", fixture("testdata/controls-protected.json"), "--format", "csv"}},
		{"matrix-irap-xlsx-dry", []string{"matrix", "--irap", "--catalog", fixture("testdata/ism-catalog-irap.json"), "--format", "csv"}},
		{"legacy-controls", []string{"legacy", "--input", fixture("data/work/adapter_rows.json"), "--format", "controls"}},
		{"validate-json", []string{"validate", "--file", fixture("testdata/ism-catalog.json"), "--format", "json"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, se, code := run(t, tc.args, ""); code != 0 {
				t.Errorf("exit = %d, want 0: %s", code, se)
			}
		})
	}
}

// TestAuthoredDocumentsStampRequiredMetadata pins the two metadata keys OSCAL
// requires and this toolchain used to omit. The stamp is deterministic by
// default (a fixed sentinel) and announced on stderr, so a placeholder date is
// never mistaken for a real one; --last-modified overrides it.
func TestAuthoredDocumentsStampRequiredMetadata(t *testing.T) {
	sspArgs := []string{
		"ssp", "--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking", "--profile", "#ISM_PROTECTED", "--format", "json",
	}
	so, se, code := run(t, sspArgs, "")
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, se)
	}
	var doc struct {
		SystemSecurityPlan struct {
			Metadata struct {
				LastModified string `json:"last-modified"`
				OscalVersion string `json:"oscal-version"`
			} `json:"metadata"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("ssp json not parseable: %v", err)
	}
	if got := doc.SystemSecurityPlan.Metadata.LastModified; got != "1970-01-01T00:00:00Z" {
		t.Errorf("ssp last-modified = %q, want the deterministic sentinel", got)
	}
	if got := doc.SystemSecurityPlan.Metadata.OscalVersion; got != "1.2.3" {
		t.Errorf("ssp oscal-version = %q, want 1.2.3", got)
	}
	if !strings.Contains(se, "note:") {
		t.Errorf("stderr does not flag the placeholder date:\n%s", se)
	}

	// An explicit stamp is used verbatim and is not announced as a placeholder.
	withStamp := append(append([]string{}, sspArgs...), "--last-modified", "2026-12-04T09:30:00+11:00")
	so, se, code = run(t, withStamp, "")
	if code != 0 {
		t.Fatalf("ssp --last-modified exit = %d, want 0: %s", code, se)
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("ssp json not parseable: %v", err)
	}
	if got := doc.SystemSecurityPlan.Metadata.LastModified; got != "2026-12-04T09:30:00+11:00" {
		t.Errorf("ssp last-modified = %q, want the explicit value", got)
	}
	if strings.Contains(se, "note:") {
		t.Errorf("explicit stamp still announced as a placeholder:\n%s", se)
	}

	// A stamp without a timezone is rejected: OSCAL requires one.
	if _, se, code := run(t, append(append([]string{}, sspArgs...), "--last-modified", "2026-12-04"), ""); code == 0 {
		t.Fatalf("expected a non-zero exit for an unzoned stamp; stderr: %s", se)
	}
}

// TestComponentDefAndFindingsStampMetadata keeps the other two emitters wired to
// the same resolution, so no authored document ships without the keys.
func TestComponentDefAndFindingsStampMetadata(t *testing.T) {
	root := t.TempDir()
	writeMount(t, root, "aws/aws-kms.json",
		`{"name":"aws-kms","type":"service","controls":["ism-1405"],"source":"https://example.gov/ism-catalog.json"}`)

	so, se, code := run(t, []string{"component-def", "--dir", root, "--provider", "aws"}, "")
	if code != 0 {
		t.Fatalf("component-def exit = %d, want 0: %s", code, se)
	}
	var cd struct {
		ComponentDefinition struct {
			Metadata struct {
				LastModified string `json:"last-modified"`
				OscalVersion string `json:"oscal-version"`
			} `json:"metadata"`
		} `json:"component-definition"`
	}
	if err := json.Unmarshal([]byte(so), &cd); err != nil {
		t.Fatalf("component-def json not parseable: %v", err)
	}
	if cd.ComponentDefinition.Metadata.LastModified == "" || cd.ComponentDefinition.Metadata.OscalVersion == "" {
		t.Errorf("component-def metadata missing required keys: %+v", cd.ComponentDefinition.Metadata)
	}

	arOut, arErr, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "core-banking", "--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d, want 0: %s", code, arErr)
	}
	var arDoc struct {
		AssessmentResults struct {
			Metadata struct {
				LastModified string `json:"last-modified"`
				OscalVersion string `json:"oscal-version"`
			} `json:"metadata"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal([]byte(arOut), &arDoc); err != nil {
		t.Fatalf("assessment-results json not parseable: %v", err)
	}
	if arDoc.AssessmentResults.Metadata.LastModified == "" || arDoc.AssessmentResults.Metadata.OscalVersion == "" {
		t.Errorf("assessment-results metadata missing required keys: %+v", arDoc.AssessmentResults.Metadata)
	}
}

// A bad --version is a usage error: the value cannot be acted on at all, so it
// must exit 2 like an unknown --format, not 1 like an invalid document. A
// scheduled job uses that difference to tell a typo in its own config from a
// bad input file.
func TestBadVersionIsAUsageError(t *testing.T) {
	// Both verbs that accept --version: fetch downloads, apply resolves a mirror.
	cases := [][]string{
		{"fetch", "--version", "../x", "--classification", "PROTECTED"},
		{"apply", "--mirror", "--classification", "PROTECTED", "--version", "../x"},
	}
	for _, args := range cases {
		t.Run(args[0], func(t *testing.T) {
			_, stderr, code := run(t, args, "")
			if code != 2 {
				t.Fatalf("exit = %d, want 2 (usage error); stderr: %s", code, stderr)
			}
			if !strings.Contains(stderr, "invalid version") {
				t.Errorf("stderr = %q, want it to name the invalid version", stderr)
			}
		})
	}
}

// `oscal-cli catalog` is the from-scratch authoring verb: a plain TSV of
// id<TAB>title<TAB>statement becomes a schema-valid catalog the user can then
// resolve/validate. It answers "I have my controls, give me the catalogue".
func TestCmdCatalogWritesCatalogFromTSV(t *testing.T) {
	tsv := "org-1\tRestrict access\tAccess to the system is restricted to authorised personnel.\n" +
		"org-2\tEvent logging\tSecurity events are logged.\n"
	dir := t.TempDir()
	in := dir + "/controls.tsv"
	if err := os.WriteFile(in, []byte(tsv), 0o644); err != nil {
		t.Fatal(err)
	}
	out := dir + "/cat.json"
	_, _, code := run(t, []string{"catalog", "--file", in, "--title", "Org controls", "--out", out}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var cat struct {
		Catalog struct {
			Metadata struct {
				Title string `json:"title"`
			} `json:"metadata"`
			Controls []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
				Parts []struct {
					Name  string `json:"name"`
					Prose string `json:"prose"`
				} `json:"parts"`
			} `json:"controls"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(data, &cat); err != nil {
		t.Fatalf("catalog verb output not valid: %v\n%s", err, data)
	}
	if cat.Catalog.Metadata.Title != "Org controls" {
		t.Errorf("title = %q, want Org controls", cat.Catalog.Metadata.Title)
	}
	if len(cat.Catalog.Controls) != 2 {
		t.Fatalf("controls = %d, want 2", len(cat.Catalog.Controls))
	}
	if cat.Catalog.Controls[0].ID != "org-1" || cat.Catalog.Controls[0].Parts[0].Prose == "" {
		t.Errorf("first control missing id/prose: %+v", cat.Catalog.Controls[0])
	}
	// the emitted catalog must itself validate under the full validator
	_, _, vcode := run(t, []string{"validate", "--file", out, "--full"}, "")
	if vcode != 0 {
		t.Errorf("catalog verb output failed validate --full (exit %d)", vcode)
	}
}

// `oscal-cli version` answers the question a pipeline asks before it trusts a
// document: which build produced this?
func TestVersionVerbReportsTheBuild(t *testing.T) {
	out, _, code := run(t, []string{"version"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; output: %s", code, out)
	}
	for _, want := range []string{"oscal-cli", "oscal 1.2.3"} {
		if !strings.Contains(out, want) {
			t.Errorf("output = %q, want it to contain %q", out, want)
		}
	}
}

// `findings --poam` answers the question an assessment-results document leaves
// open: who fixes what, by when. One item per control the assessor did not find
// satisfied, traceable back to the assessment that raised it.
func TestFindingsPoamEmitsRemediationItems(t *testing.T) {
	so, se, code := run(t, []string{
		"findings",
		"--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian",
		"--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--poam",
	}, "")
	if code != 0 {
		t.Fatalf("findings --poam exit = %d, want 0: %s", code, se)
	}

	var doc struct {
		Plan struct {
			SystemID struct {
				ID string `json:"id"`
			} `json:"system-id"`
			PoamItems []struct {
				Title string `json:"title"`
				Desc  string `json:"description"`
				Props []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"props"`
			} `json:"poam-items"`
		} `json:"plan-of-action-and-milestones"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("poam output is not JSON: %v\n%s", err, so)
	}
	if doc.Plan.SystemID.ID != "meridian" {
		t.Errorf("system-id = %q, want meridian", doc.Plan.SystemID)
	}
	if len(doc.Plan.PoamItems) == 0 {
		t.Fatalf("no poam items emitted; an assessment with failures must produce remediation work:\n%s", so)
	}
	for _, item := range doc.Plan.PoamItems {
		if !strings.HasPrefix(item.Title, "Remediate ") {
			t.Errorf("item title = %q, want it to start with Remediate", item.Title)
		}
		if item.Desc == "" {
			t.Errorf("item %q has no description", item.Title)
		}
		var controlID, status string
		for _, p := range item.Props {
			switch p.Name {
			case "control-id":
				controlID = p.Value
			case "assessor-status":
				status = p.Value
			}
		}
		if controlID == "" {
			t.Errorf("item %q carries no control-id", item.Title)
		}
		if status == "" {
			t.Errorf("item %q carries no assessor-status", item.Title)
		}
	}
	if strings.Contains(so, `"assessment-results"`) {
		t.Error("--poam emitted an assessment-results document as well")
	}

	// The description must carry what the assessor wrote about the gap, not just
	// the status word — a remediation ticket whose body says "Not Satisfied" tells
	// the owner nothing.
	var described bool
	for _, item := range doc.Plan.PoamItems {
		if strings.Contains(item.Desc, "Incident response plan exercised") {
			described = true
		}
	}
	if !described {
		t.Errorf("no poam item carries the assessor's implementation note; descriptions: %+v", doc.Plan.PoamItems)
	}
}

// A plan built against an older ISM baseline is not wrong, it is out of date —
// and until now nothing said so. `stale` compares the version the plan recorded
// with the one that is current, so CI can fail on a plan that has fallen behind.
func TestStaleComparesTheRecordedBaseline(t *testing.T) {
	dir := t.TempDir()
	sspPath := filepath.Join(dir, "ssp.json")

	so, se, code := run(t, []string{
		"ssp", "--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking", "--profile", "#ISM_PROTECTED",
		"--baseline-version", "v2026.09.4", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, se)
	}
	if err := os.WriteFile(sspPath, []byte(so), 0o600); err != nil {
		t.Fatal(err)
	}

	// Current: the plan matches the baseline in force.
	if _, se, code := run(t, []string{"stale", "--ssp", sspPath, "--latest", "v2026.09.4"}, ""); code != 0 {
		t.Fatalf("stale exit = %d, want 0 for a current plan: %s", code, se)
	}

	// Behind: the baseline moved.
	out, _, code := run(t, []string{"stale", "--ssp", sspPath, "--latest", "v2026.12.1"}, "")
	if code != 1 {
		t.Fatalf("stale exit = %d, want 1 for an out-of-date plan; output: %s", code, out)
	}
	for _, want := range []string{"v2026.09.4", "v2026.12.1"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not name %s", out, want)
		}
	}
}

// A plan that records no baseline cannot be compared, and saying "fresh" would
// be a lie: it is unknown, and CI must treat it as a failure to establish.
func TestStaleWithoutARecordedBaselineFails(t *testing.T) {
	dir := t.TempDir()
	sspPath := filepath.Join(dir, "ssp.json")
	so, se, code := run(t, []string{
		"ssp", "--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking", "--profile", "#ISM_PROTECTED", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, se)
	}
	if err := os.WriteFile(sspPath, []byte(so), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, code := run(t, []string{"stale", "--ssp", sspPath, "--latest", "v2026.12.1"}, "")
	if code != 1 {
		t.Fatalf("stale exit = %d, want 1 when no baseline version is recorded; output: %s", code, out)
	}
	if !strings.Contains(out, "baseline") {
		t.Errorf("output %q does not explain that no baseline version was recorded", out)
	}
}

// Binding beyond loopback without a token is a configuration error, and it is
// refused before the listener opens rather than warned about after.
func TestServeRefusesNonLoopbackWithoutAToken(t *testing.T) {
	_, stderr, code := run(t, []string{"serve", "--addr", "0.0.0.0:0"}, "")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (usage error); stderr: %s", code, stderr)
	}
	if !strings.Contains(stderr, "token") {
		t.Errorf("stderr = %q, want it to say a token is required", stderr)
	}
}

// Evidence in a workbook is a label. When the artefacts are on disk, the label
// can become a verified reference: a slug-matched file, hashed, with its date.
func TestFindingsHashesEvidenceFromADirectory(t *testing.T) {
	dir := t.TempDir()
	content := []byte("exercise report contents")
	if err := os.WriteFile(filepath.Join(dir, "exercise-report-plan-v3.txt"), content, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)

	so, se, code := run(t, []string{
		"findings",
		"--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian",
		"--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--evidence-dir", dir,
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d, want 0: %s", code, se)
	}
	wantHex := hex.EncodeToString(sum[:])
	if !strings.Contains(so, wantHex) {
		t.Errorf("emitted document does not carry the artefact digest %s", wantHex)
	}
	if !strings.Contains(so, "verified-artefact") {
		t.Error("emitted document does not mark the evidence as a verified artefact")
	}
	if strings.Contains(so, "typed") {
		t.Error("unexpected marker in output")
	}
}

// The plan verb issues the scope before a workbook goes out, so the results
// document later has something real to import.
func TestPlanEmitsAnAssessmentPlan(t *testing.T) {
	so, se, code := run(t, []string{
		"plan",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--ssp", "./core-banking.ssp.json",
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("plan exit = %d, want 0: %s", code, se)
	}
	var doc struct {
		Plan struct {
			UUID      string `json:"uuid"`
			ImportSSP struct {
				Href string `json:"href"`
			} `json:"import-ssp"`
			ReviewedControls struct {
				ControlSelections []struct {
					IncludeControls []any `json:"include-controls"`
				} `json:"control-selections"`
			} `json:"reviewed-controls"`
		} `json:"assessment-plan"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("plan output is not JSON: %v\n%s", err, so)
	}
	if doc.Plan.UUID == "" || doc.Plan.ImportSSP.Href != "./core-banking.ssp.json" {
		t.Errorf("plan head = %+v, want a uuid and the SSP href", doc.Plan)
	}
	if got := len(doc.Plan.ReviewedControls.ControlSelections[0].IncludeControls); got == 0 {
		t.Error("plan carries no controls in scope")
	}
}

// The plan is an authored document type, so the structural check has to know it.
func TestValidateAcceptsAnAssessmentPlan(t *testing.T) {
	plan, se, code := run(t, []string{
		"plan", "--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking", "--ssp", "./core-banking.ssp.json", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("plan exit = %d: %s", code, se)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "plan.json")
	if err := os.WriteFile(path, []byte(plan), 0o600); err != nil {
		t.Fatal(err)
	}
	out, se2, code := run(t, []string{"validate", "--file", path}, "")
	if code != 0 {
		t.Fatalf("validate exit = %d, want 0: %s\n%s", code, se2, out)
	}
	if !strings.Contains(out, "assessment-plan") {
		t.Errorf("validate output does not name the kind: %q", out)
	}
}

// With a plan, the results document imports it — a reference a validator and a
// reader can follow, instead of a URN nobody serves.
func TestFindingsImportsThePlan(t *testing.T) {
	dir := t.TempDir()
	planPath := filepath.Join(dir, "plan.json")
	// The plan and the workbook are issued against the same control inventory.
	plan, se, code := run(t, []string{
		"plan", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--ssp", "./meridian.ssp.json", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("plan exit = %d: %s", code, se)
	}
	if err := os.WriteFile(planPath, []byte(plan), 0o600); err != nil {
		t.Fatal(err)
	}

	so, se2, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--plan", planPath, "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d, want 0: %s", code, se2)
	}
	var doc struct {
		AR struct {
			ImportAP struct {
				Href string `json:"href"`
			} `json:"import-ap"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.AR.ImportAP.Href != planPath {
		t.Errorf("import-ap href = %q, want the plan path %q", doc.AR.ImportAP.Href, planPath)
	}
}

// A workbook row outside the plan's scope is a scope breach, not a style
// question: it fails and names the controls.
func TestFindingsRejectsRowsOutsideThePlanScope(t *testing.T) {
	dir := t.TempDir()
	scopePath := filepath.Join(dir, "scope.json")
	// A scope of one control, while the workbook covers several.
	scope := `[{"id":"ism-0009","title":"Only this one"}]`
	if err := os.WriteFile(scopePath, []byte(scope), 0o600); err != nil {
		t.Fatal(err)
	}
	planPath := filepath.Join(dir, "plan.json")
	plan, se, code := run(t, []string{
		"plan", "--controls", scopePath, "--system", "meridian",
		"--ssp", "./meridian.ssp.json", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("plan exit = %d: %s", code, se)
	}
	if err := os.WriteFile(planPath, []byte(plan), 0o600); err != nil {
		t.Fatal(err)
	}

	_, stderr, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--plan", planPath, "--format", "json",
	}, "")
	if code == 0 {
		t.Fatal("findings accepted a workbook with rows outside the plan's scope")
	}
	if !strings.Contains(stderr, "ism-0043") {
		t.Errorf("error does not name the out-of-scope control: %s", stderr)
	}

	// The same input without a plan still succeeds: the check is the plan's.
	if _, _, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--format", "json",
	}, ""); code != 0 {
		t.Fatalf("findings without --plan exit = %d, want 0", code)
	}
}

// With a component-definition that records a control, the SSP binds that control
// to the provider component rather than claiming the system implements it.
func TestSSPBindsCoveredControlsToTheProvider(t *testing.T) {
	provider := "cccccccc-3333-4333-8333-cccccccccccc"
	dir := t.TempDir()
	defPath := filepath.Join(dir, "provider.json")
	def := `{"component-definition":{"uuid":"dddddddd-4444-4444-8444-dddddddddddd",
	  "metadata":{"title":"provider","last-modified":"1970-01-01T00:00:00Z","version":"1","oscal-version":"1.2.3"},
	  "components":[{"uuid":"` + provider + `","type":"service","title":"aws-kms","description":"Key management.",
	    "control-implementations":[{"uuid":"eeeeeeee-5555-4555-8555-eeeeeeeeeeee","source":"#ISM_PROTECTED","description":"Controls it supports.",
	      "implemented-requirements":[{"uuid":"ffffffff-6666-4666-8666-ffffffffffff","control-id":"ism-1637","description":"Supports ism-1637."}]}]}],
	  "capabilities":[{"uuid":"99999999-7777-4777-8777-999999999999","name":"key-management","description":"Key management.",
	    "incorporates-components":[{"component-uuid":"` + provider + `","description":"kms"}]}]}}`
	if err := os.WriteFile(defPath, []byte(def), 0o600); err != nil {
		t.Fatal(err)
	}

	so, se, code := run(t, []string{
		"ssp", "--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking", "--profile", "#ISM_PROTECTED",
		"--component-def", defPath, "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("ssp exit = %d, want 0: %s", code, se)
	}
	var doc struct {
		SSP struct {
			CI struct {
				ImplementedRequirements []struct {
					ControlID    string `json:"control-id"`
					ByComponents []struct {
						ComponentUUID string `json:"component-uuid"`
						Status        struct {
							State string `json:"state"`
						} `json:"implementation-status"`
						Props []struct{ Name string } `json:"props"`
					} `json:"by-components"`
				} `json:"implemented-requirements"`
			} `json:"control-implementation"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("ssp output is not JSON: %v", err)
	}
	var found bool
	for _, r := range doc.SSP.CI.ImplementedRequirements {
		if r.ControlID != "ism-1637" {
			continue
		}
		found = true
		if len(r.ByComponents) != 1 || r.ByComponents[0].ComponentUUID != provider {
			t.Fatalf("ism-1637 by-components = %+v, want the provider", r.ByComponents)
		}
		if r.ByComponents[0].Status.State != "planned" {
			t.Errorf("state = %q, want planned (records the catalogue's claim, never asserts implementation)", r.ByComponents[0].Status.State)
		}
		var marked bool
		for _, p := range r.ByComponents[0].Props {
			if p.Name == "inheritance" {
				marked = true
			}
		}
		if !marked {
			t.Error("no inheritance prop on the provider binding")
		}
	}
	if !found {
		t.Fatal("no requirement for the covered control")
	}
}

// An inherited control is the provider's to evidence. With the SSP in hand,
// findings can leave those rows out of the assessment it records — and say which
// ones it left out, rather than silently narrowing the scope.
func TestFindingsExcludesInheritedControls(t *testing.T) {
	provider := "cccccccc-3333-4333-8333-cccccccccccc"
	dir := t.TempDir()
	defPath := filepath.Join(dir, "provider.json")
	def := `{"component-definition":{"uuid":"dddddddd-4444-4444-8444-dddddddddddd",
	  "metadata":{"title":"provider","last-modified":"1970-01-01T00:00:00Z","version":"1","oscal-version":"1.2.3"},
	  "components":[{"uuid":"` + provider + `","type":"service","title":"aws-kms","description":"Key management.",
	    "control-implementations":[{"uuid":"eeeeeeee-5555-4555-8555-eeeeeeeeeeee","source":"#ISM_PROTECTED","description":"Controls it supports.",
	      "implemented-requirements":[{"uuid":"ffffffff-6666-4666-8666-ffffffffffff","control-id":"ism-0009","description":"Supports ism-0009."}]}]}]}}`
	if err := os.WriteFile(defPath, []byte(def), 0o600); err != nil {
		t.Fatal(err)
	}

	sspPath := filepath.Join(dir, "ssp.json")
	// The SSP must cover the same inventory the workbook does, or there is no
	// requirement to inherit.
	sspOut, se, code := run(t, []string{
		"ssp", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--profile", "#ISM_PROTECTED",
		"--component-def", defPath, "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("ssp exit = %d: %s", code, se)
	}
	if err := os.WriteFile(sspPath, []byte(sspOut), 0o600); err != nil {
		t.Fatal(err)
	}

	so, se2, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--ssp", sspPath, "--exclude-inherited", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d, want 0: %s", code, se2)
	}
	var doc struct {
		AR struct {
			Results []struct {
				Findings []struct {
					Target struct {
						ID string `json:"target-id"`
					} `json:"target"`
				} `json:"findings"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	for _, r := range doc.AR.Results {
		for _, f := range r.Findings {
			if f.Target.ID == "ism-0009" {
				t.Error("an inherited control was recorded as a finding")
			}
		}
	}
	if !strings.Contains(se2, "inherited") {
		t.Errorf("stderr does not say what was excluded: %q", se2)
	}

	// --exclude-inherited without an SSP cannot know what is inherited.
	if _, _, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--exclude-inherited", "--format", "json",
	}, ""); code == 0 {
		t.Error("--exclude-inherited without --ssp was accepted")
	}
}

// The AR names its inputs by digest so a reader can tell what it was computed
// from. This pins behaviour written in the same change rather than driving it.
func TestFindingsRecordsInputDigests(t *testing.T) {
	wb, err := os.ReadFile(fixture("demo/data/meridian-irap-filled.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(wb)

	so, se, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d: %s", code, se)
	}
	var doc struct {
		AR struct {
			Metadata struct {
				Props []struct{ Name, Value string } `json:"props"`
			} `json:"metadata"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatal(err)
	}
	props := map[string]string{}
	for _, p := range doc.AR.Metadata.Props {
		props[p.Name] = p.Value
	}
	if got, want := props["input-workbook"], hex.EncodeToString(sum[:]); got != want {
		t.Errorf("input-workbook = %q, want %q", got, want)
	}
	if props["input-controls"] == "" {
		t.Error("no digest for the control inventory")
	}
}

// An authorising officer reads systems, not documents: one row per system, with
// the counts that drive a conversation.
func TestRollupSummarisesSystems(t *testing.T) {
	dir := t.TempDir()
	mk := func(name, system string, scope, satisfied, notSatisfied int) string {
		var includes, findings []string
		for i := 0; i < scope; i++ {
			includes = append(includes, `{"control-id":"c`+string(rune('a'+i))+`"}`)
		}
		for i := 0; i < satisfied; i++ {
			findings = append(findings, `{"target":{"status":{"state":"satisfied"}}}`)
		}
		for i := 0; i < notSatisfied; i++ {
			findings = append(findings, `{"target":{"status":{"state":"not-satisfied"}}}`)
		}
		body := `{"assessment-results":{"metadata":{"last-modified":"1970-01-01T00:00:00Z","props":[{"name":"system-id","value":"` + system + `"}]},"results":[{"reviewed-controls":{"control-selections":[{"include-controls":[` + strings.Join(includes, ",") + `]}]},"findings":[` + strings.Join(findings, ",") + `]}]}}`
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	a := mk("a.json", "alpha", 3, 2, 1)
	b := mk("b.json", "beta", 2, 2, 0)

	so, se, code := run(t, []string{"rollup", "--ar", a, "--ar", b, "--format", "csv"}, "")
	if code != 0 {
		t.Fatalf("rollup exit = %d: %s", code, se)
	}
	lines := strings.Split(strings.TrimSpace(so), "\n")
	if len(lines) != 3 {
		t.Fatalf("csv lines = %d, want a header and two rows:\n%s", len(lines), so)
	}
	if !strings.Contains(lines[1], "alpha") || !strings.Contains(lines[2], "beta") {
		t.Errorf("rows not in system order:\n%s", so)
	}
	if !strings.Contains(lines[1], "3") || !strings.Contains(lines[1], "2") {
		t.Errorf("alpha row lacks its counts: %q", lines[1])
	}
}

// The namespaced-prop rule is load-bearing (six defects, one cause), so it gets
// an invariant test rather than a paragraph nobody reads. Every prop this
// toolchain invents must carry a namespace; a bare name is constrained by the
// model it sits in and can invalidate the document.
func TestEmittedPropsAreNamespaced(t *testing.T) {
	ours := map[string]bool{
		"generator": true, "system-id": true, "baseline-version": true,
		"input-workbook": true, "input-controls": true, "input-catalogue": true, "input-plan": true,
		"implementation": true, "evidence": true, "assessor-status": true, "assessor-finding": true,
		"capability": true, "inheritance": true, "control-id": true, "owner": true, "due": true,
		"assessment-results-uuid": true, "evidence-status": true, "sha256": true, "recorded-at": true,
	}
	check := func(label, document string) {
		t.Helper()
		var walk func(v any, path string)
		walk = func(v any, path string) {
			switch node := v.(type) {
			case map[string]any:
				if props, ok := node["props"].([]any); ok {
					for _, p := range props {
						prop, ok := p.(map[string]any)
						if !ok {
							continue
						}
						name, _ := prop["name"].(string)
						ns, _ := prop["ns"].(string)
						if ours[name] && ns == "" {
							t.Errorf("%s: prop %q at %s has no namespace", label, name, path)
						}
					}
				}
				for k, child := range node {
					walk(child, path+"."+k)
				}
			case []any:
				for i, child := range node {
					walk(child, path+"[]")
					_ = i
				}
			}
		}
		var doc any
		if err := json.Unmarshal([]byte(document), &doc); err != nil {
			t.Fatalf("%s is not JSON: %v", label, err)
		}
		walk(doc, label)
	}

	dir := t.TempDir()
	provider := "cccccccc-3333-4333-8333-cccccccccccc"
	defPath := filepath.Join(dir, "provider.json")
	def := `{"component-definition":{"uuid":"dddddddd-4444-4444-8444-dddddddddddd",
	  "metadata":{"title":"provider","last-modified":"1970-01-01T00:00:00Z","version":"1","oscal-version":"1.2.3"},
	  "components":[{"uuid":"` + provider + `","type":"service","title":"aws-kms","description":"Key management.",
	    "control-implementations":[{"uuid":"eeeeeeee-5555-4555-8555-eeeeeeeeeeee","source":"#ISM_PROTECTED","description":"Controls it supports.",
	      "implemented-requirements":[{"uuid":"ffffffff-6666-4666-8666-ffffffffffff","control-id":"ism-0009","description":"Supports ism-0009."}]}]}],
	  "capabilities":[{"uuid":"99999999-7777-4777-8777-999999999999","name":"key-management","description":"Key management.",
	    "incorporates-components":[{"component-uuid":"` + provider + `","description":"kms"}]}]}}`
	if err := os.WriteFile(defPath, []byte(def), 0o600); err != nil {
		t.Fatal(err)
	}
	evDir := filepath.Join(dir, "evidence")
	if err := os.MkdirAll(evDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(evDir, "board-minutes-2026-q3.txt"), []byte("minutes"), 0o600); err != nil {
		t.Fatal(err)
	}

	ssp, se, code := run(t, []string{
		"ssp", "--controls", fixture("demo/data/meridian-controls.json"), "--system", "meridian",
		"--profile", "#ISM_PROTECTED", "--component-def", defPath,
		"--baseline-version", "v2026.09.4", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("ssp exit = %d: %s", code, se)
	}
	check("ssp", ssp)

	planPath := filepath.Join(dir, "plan.json")
	plan, se, code := run(t, []string{
		"plan", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--ssp", "./meridian.ssp.oscal.json", "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("plan exit = %d: %s", code, se)
	}
	if err := os.WriteFile(planPath, []byte(plan), 0o600); err != nil {
		t.Fatal(err)
	}
	check("plan", plan)

	ar, se, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"), "--system", "meridian",
		"--input", fixture("demo/data/meridian-irap-filled.xlsx"),
		"--plan", planPath, "--evidence-dir", evDir, "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d: %s", code, se)
	}
	check("ar", ar)

	poam, se, code := run(t, []string{
		"findings", "--controls", fixture("demo/data/meridian-controls.json"), "--system", "meridian",
		"--input", fixture("demo/data/meridian-irap-filled.xlsx"), "--poam",
	}, "")
	if code != 0 {
		t.Fatalf("poam exit = %d: %s", code, se)
	}
	check("poam", poam)
}

// Every verb that emits an OSCAL document defaults to JSON. ssp used to default
// to a markdown summary, which is how a documented example ended up piping prose
// into a .json file.
func TestSSPDefaultsToJSON(t *testing.T) {
	so, se, code := run(t, []string{
		"ssp", "--controls", fixture("demo/data/meridian-controls.json"),
		"--system", "meridian", "--profile", "#ISM_PROTECTED",
	}, "")
	if code != 0 {
		t.Fatalf("ssp exit = %d: %s", code, se)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("default output is not JSON (%v):\n%s", err, so)
	}
	if _, ok := doc["system-security-plan"]; !ok {
		t.Errorf("default output has no system-security-plan key:\n%s", so)
	}
}

func TestHelpForOneVerb(t *testing.T) {
	_, se, code := run(t, []string{"help", "plan"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(se, "oscal-cli plan") || !strings.Contains(se, "--ssp") {
		t.Errorf("help plan missing its own usage:\n%s", se)
	}
	if strings.Contains(se, "--classification") {
		t.Errorf("help plan leaked another verb's flags:\n%s", se)
	}
	if strings.Contains(se, "Formats:") {
		t.Errorf("help plan printed the full reference instead of one block:\n%s", se)
	}
}

func TestHelpForVerbWithTwoBlocks(t *testing.T) {
	// fetch has the ISM form and the --aescsf form; both must be shown.
	_, se, code := run(t, []string{"help", "fetch"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	for _, want := range []string{"--classification", "--aescsf", "--aescsf-core", "--update", "--from"} {
		if !strings.Contains(se, want) {
			t.Errorf("help fetch missing %q:\n%s", want, se)
		}
	}
	if strings.Contains(se, "--old") {
		t.Errorf("help fetch leaked diff's flags:\n%s", se)
	}
}

func TestHelpForUnknownVerb(t *testing.T) {
	_, se, code := run(t, []string{"help", "frobnicate"}, "")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if !strings.Contains(se, `unknown verb "frobnicate"`) {
		t.Errorf("stderr missing the unknown-verb message:\n%s", se)
	}
}

func TestHelpWithNoArgumentIsTheFullReference(t *testing.T) {
	_, se, code := run(t, []string{"help"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	for _, want := range []string{"Verbs:", "Formats:", "oscal-cli apply", "oscal-cli serve"} {
		if !strings.Contains(se, want) {
			t.Errorf("full reference missing %q", want)
		}
	}
}

// The report model is the authority every renderer reads, so its counts must be
// the assessor's, not a second opinion.
func TestReportBuildsAModelFromAssessmentResults(t *testing.T) {
	so, se, code := run(t, []string{
		"report", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
		"--client", "Example Client", "--marking", "PROTECTED",
	}, "")
	if code != 0 {
		t.Fatalf("report exit = %d: %s", code, se)
	}
	var m struct {
		SchemaVersion int `json:"schema-version"`
		Report        struct {
			Client  string `json:"client"`
			Marking string `json:"marking"`
			Summary struct {
				Scope        int `json:"scope"`
				Satisfied    int `json:"satisfied"`
				NotSatisfied int `json:"not-satisfied"`
				Undetermined int `json:"undetermined"`
			} `json:"summary"`
			Exceptions []struct{ ControlID, Status string } `json:"exceptions"`
			Appendix   []struct{ ControlID, Status string } `json:"appendix"`
			Notice     string                               `json:"notice"`
			Provenance struct {
				Inputs []struct{ Label, SHA256 string } `json:"inputs"`
			} `json:"provenance"`
		} `json:"report"`
	}
	if err := json.Unmarshal([]byte(so), &m); err != nil {
		t.Fatalf("report model is not JSON (%v):\n%s", err, so)
	}
	if m.SchemaVersion != 1 {
		t.Errorf("schema-version = %d", m.SchemaVersion)
	}
	if m.Report.Summary.Scope == 0 || len(m.Report.Appendix) != m.Report.Summary.Scope {
		t.Errorf("appendix (%d) does not cover the scope (%d)", len(m.Report.Appendix), m.Report.Summary.Scope)
	}
	if len(m.Report.Exceptions) != m.Report.Summary.NotSatisfied {
		t.Errorf("exceptions = %d but not-satisfied = %d", len(m.Report.Exceptions), m.Report.Summary.NotSatisfied)
	}
	if m.Report.Client != "Example Client" || m.Report.Marking != "PROTECTED" {
		t.Errorf("client/marking = %q/%q", m.Report.Client, m.Report.Marking)
	}
	if m.Report.Notice == "" || len(m.Report.Provenance.Inputs) == 0 {
		t.Error("model is missing its notice or its input record")
	}

	if _, _, code := run(t, []string{
		"report", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"), "--format", "text",
	}, ""); code != 0 {
		t.Errorf("report --format text exit = %d", code)
	}
}

// The client document is rendered through a pack from the repo; when pandoc is
// absent the verb says so rather than producing a broken file.
func TestReportRendersDOCXThroughABrandPack(t *testing.T) {
	so, _, code := run(t, []string{"report", "--doctor"}, "")
	if code != 0 || !strings.Contains(so, "docx:") {
		t.Fatalf("doctor exit = %d: %s", code, so)
	}
	if strings.Contains(so, "not found") {
		t.Skip("pandoc is not installed on this machine")
	}
	out := filepath.Join(t.TempDir(), "report.docx")
	_, se, code := run(t, []string{
		"report", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
		"--client", "Example Client", "--format", "docx",
		"--brand", fixture("report/brand/standard/brand.json"), "--out", out,
	}, "")
	if code != 0 {
		t.Fatalf("report --format docx exit = %d: %s", code, se)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 2000 || string(data[:2]) != "PK" {
		t.Fatalf("output is not a docx package (%d bytes)", len(data))
	}
	if !strings.Contains(se, "template standard") {
		t.Errorf("stderr does not name the template: %s", se)
	}
}

func TestReportDOCXNeedsABrandPackAndAnOutput(t *testing.T) {
	if _, _, code := run(t, []string{
		"report", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
		"--format", "docx",
	}, ""); code != 2 {
		t.Errorf("exit = %d, want 2 (usage) when --brand/--out are missing", code)
	}
}

// Markdown is the layout view without the converter: the same bytes pandoc
// would turn into the DOCX.
func TestReportWritesMarkdown(t *testing.T) {
	so, se, code := run(t, []string{
		"report", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
		"--format", "md", "--brand", fixture("report/brand/standard/brand.json"),
	}, "")
	if code != 0 {
		t.Fatalf("report --format md exit = %d: %s", code, se)
	}
	for _, want := range []string{"# Security assessment — meridian", "## Summary", "## Appendix"} {
		if !strings.Contains(so, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
}

func TestReportWritesPDFAndItIsReproducible(t *testing.T) {
	so, _, _ := run(t, []string{"report", "--doctor"}, "")
	if !strings.Contains(so, "pdf:") || strings.Contains(so, "no engine") {
		t.Skip("no PDF engine on this machine")
	}
	dir := t.TempDir()
	args := func(out string) []string {
		return []string{
			"report", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
			"--client", "Example Client", "--marking", "PROTECTED", "--format", "pdf",
			"--brand", fixture("report/brand/standard/brand.json"), "--out", out,
		}
	}
	first, second := filepath.Join(dir, "a.pdf"), filepath.Join(dir, "b.pdf")
	if _, se, code := run(t, args(first), ""); code != 0 {
		t.Fatalf("report --format pdf exit = %d: %s", code, se)
	}
	if _, se, code := run(t, args(second), ""); code != 0 {
		t.Fatalf("second pdf exit = %d: %s", code, se)
	}
	a, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(second)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(a), "%PDF") {
		t.Fatalf("output is not a PDF (%d bytes)", len(a))
	}
	// Byte identity is a property of the engine that was measured, not of PDF in
	// general: a different Chromium build stamps different metadata. CI asserts
	// the structure (a real PDF, the same pages); the byte claim runs where it
	// was proved, with OSCAL_PDF_BYTE_IDENTICAL=1.
	if pages(a) != pages(b) || pages(a) == 0 {
		t.Errorf("page counts differ: %d vs %d", pages(a), pages(b))
	}
	if os.Getenv("OSCAL_PDF_BYTE_IDENTICAL") == "1" && string(a) != string(b) {
		t.Error("two PDFs of the same report differ byte-for-byte on the proven engine")
	}
}

// pages counts page objects in an uncompressed PDF.
func pages(pdf []byte) int {
	return strings.Count(string(pdf), "/Type/Page") + strings.Count(string(pdf), "/Type /Page")
}

func TestReportPDFNeedsAnOutputAndHonoursNone(t *testing.T) {
	ar := fixture("demo/docs/meridian.assessment-results.oscal.json")
	brand := fixture("report/brand/standard/brand.json")
	if _, _, code := run(t, []string{"report", "--ar", ar, "--format", "pdf", "--brand", brand}, ""); code != 2 {
		t.Errorf("exit = %d, want 2 when --out is missing", code)
	}
	_, se, code := run(t, []string{
		"report", "--ar", ar, "--format", "pdf", "--brand", brand,
		"--out", filepath.Join(t.TempDir(), "x.pdf"), "--pdf-engine", "none",
	}, "")
	if code != 1 || !strings.Contains(se, "disabled") {
		t.Errorf("--pdf-engine none: exit = %d, stderr = %s", code, se)
	}
}

func TestReportWritesStandaloneHTML(t *testing.T) {
	so, se, code := run(t, []string{
		"report", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
		"--format", "html", "--brand", fixture("report/brand/standard/brand.json"),
	}, "")
	if code != 0 {
		t.Fatalf("report --format html exit = %d: %s", code, se)
	}
	for _, want := range []string{"<!DOCTYPE html>", "Security assessment — meridian", "<table>"} {
		if !strings.Contains(so, want) {
			t.Errorf("html missing %q", want)
		}
	}
}

// The dry run is the rehearsal: it must describe the publish without a token,
// and the record path must be beside the report rather than in a shared file.
func TestPublishDryRunNeedsNoToken(t *testing.T) {
	t.Setenv("CONFLUENCE_TOKEN", "")
	so, se, code := run(t, []string{
		"publish", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
		"--brand", fixture("report/brand/standard/brand.json"),
		"--space", "SEC", "--base", "https://acme.atlassian.net", "--dry-run",
	}, "")
	if code != 0 {
		t.Fatalf("dry run exit = %d: %s", code, se)
	}
	for _, want := range []string{"would publish", "space SEC", ".confluence.json", "sha256"} {
		if !strings.Contains(so, want) {
			t.Errorf("dry run missing %q:\n%s", want, so)
		}
	}
}

func TestPublishNamesTheMissingToken(t *testing.T) {
	t.Setenv("CONFLUENCE_TOKEN", "")
	_, se, code := run(t, []string{
		"publish", "--ar", fixture("demo/docs/meridian.assessment-results.oscal.json"),
		"--brand", fixture("report/brand/standard/brand.json"),
		"--space", "SEC", "--base", "https://acme.atlassian.net", "--email", "a@b.test",
	}, "")
	if code != 1 || !strings.Contains(se, "CONFLUENCE_TOKEN") {
		t.Errorf("exit = %d, stderr = %s", code, se)
	}
}

func TestCheckTemplateAcceptsTheShippedPack(t *testing.T) {
	so, se, code := run(t, []string{
		"report", "--check-template", "--brand", fixture("report/brand/standard/brand.json"),
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d: %s%s", code, so, se)
	}
	if !strings.Contains(so, "template standard: ok") {
		t.Errorf("output = %q", so)
	}
}

// The check must fail a pack a partner would otherwise deliver: a layout that
// drops the notice is the one they are most likely to write.
func TestCheckTemplateFailsALayoutWithNoNotice(t *testing.T) {
	dir := t.TempDir()
	copyFile(t, fixture("report/brand/standard/reference.docx"), filepath.Join(dir, "reference.docx"))
	if err := os.WriteFile(filepath.Join(dir, "layout.md.tmpl"), []byte("# {{.Report.Title}}\n\nno notice here\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pack := filepath.Join(dir, "brand.json")
	if err := os.WriteFile(pack, []byte(`{"id":"broken","reference-doc":"reference.docx","layout":"layout.md.tmpl"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, se, code := run(t, []string{"report", "--check-template", "--brand", pack}, "")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(se, "notice") {
		t.Errorf("stderr does not name the notice: %s", se)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// Two snapshots of one system: the CLI must say what closed, not just how many
// findings each document holds.
func TestTrendComparesTwoSnapshots(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	ar := func(findings string, scope string) string {
		return `{"assessment-results":{"uuid":"aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa",
"metadata":{"title":"AR","last-modified":"1970-01-01T00:00:00Z","version":"1","oscal-version":"1.2.3"},
"results":[{"uuid":"bbbbbbbb-2222-4222-8222-bbbbbbbbbbbb","title":"AR","description":"x",
"reviewed-controls":{"control-selections":[{"include-controls":[` + scope + `]}]},
"findings":[` + findings + `]}]}}`
	}
	f := func(id, state string) string {
		return `{"uuid":"cccccccc-3333-4333-8333-cccccccccccc","title":"` + id + `","description":"x","target":{"type":"objective-id","target-id":"` + id + `","status":{"state":"` + state + `"}}}`
	}
	oldPath := write("old.json", ar(f("ism-1", "not-satisfied")+","+f("ism-2", "satisfied"),
		`{"control-id":"ism-1"},{"control-id":"ism-2"}`))
	newPath := write("new.json", ar(f("ism-1", "satisfied")+","+f("ism-2", "satisfied"),
		`{"control-id":"ism-1"},{"control-id":"ism-2"}`))

	so, se, code := run(t, []string{"trend", "--old", oldPath, "--new", newPath}, "")
	if code != 0 {
		t.Fatalf("trend exit = %d: %s", code, se)
	}
	for _, want := range []string{"closed 1", "reopened 0", "ism-1", "closed"} {
		if !strings.Contains(so, want) {
			t.Errorf("text output missing %q:\n%s", want, so)
		}
	}

	so, se, code = run(t, []string{"trend", "--old", oldPath, "--new", newPath, "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("json exit = %d: %s", code, se)
	}
	var r struct {
		Summary struct {
			Closed int `json:"closed"`
		} `json:"summary"`
		Rows []struct{ ControlID, Change string } `json:"rows"`
	}
	if err := json.Unmarshal([]byte(so), &r); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if r.Summary.Closed != 1 || len(r.Rows) != 2 {
		t.Errorf("result = %+v", r)
	}
}

// End to end: a POA&M from the demo workbook, a response sheet, a merge.
func TestRemediateClosesARiskEndToEnd(t *testing.T) {
	dir := t.TempDir()
	so, se, code := run(t, []string{
		"findings", "--catalog", fixture("demo/docs/ism.catalog.oscal.json"),
		"--system", "meridian", "--input", fixture("demo/data/meridian-irap-filled.xlsx"), "--poam",
	}, "")
	if code != 0 {
		t.Fatalf("poam exit = %d: %s", code, se)
	}
	poamPath := filepath.Join(dir, "poam.json")
	if err := os.WriteFile(poamPath, []byte(so), 0o600); err != nil {
		t.Fatal(err)
	}

	f := excelize.NewFile()
	sh := f.GetSheetName(0)
	for i, h := range []string{"control_id", "remediation_status", "completed_on", "evidence", "note"} {
		c, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sh, c, h)
	}
	for i, v := range []string{"ism-0043", "closed", "2026-03-01", "board-minute-2026-03", "Report the timings"} {
		c, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue(sh, c, v)
	}
	wbPath := filepath.Join(dir, "responses.xlsx")
	if err := f.SaveAs(wbPath); err != nil {
		t.Fatal(err)
	}

	out, se, code := run(t, []string{"remediate", "--poam", poamPath, "--input", wbPath, "--by", "alice"}, "")
	if code != 0 {
		t.Fatalf("remediate exit = %d: %s", code, se)
	}
	var doc struct {
		Plan struct {
			Risks []struct {
				Title   string `json:"title"`
				Status  string `json:"status"`
				RiskLog struct {
					Entries []struct {
						StatusChange string                         `json:"status-change"`
						Props        []struct{ Name, Value string } `json:"props"`
					} `json:"entries"`
				} `json:"risk-log"`
			} `json:"risks"`
		} `json:"plan-of-action-and-milestones"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("merged document is not JSON: %v", err)
	}
	found := false
	for _, r := range doc.Plan.Risks {
		if r.Title != "Risk: ism-0043" {
			continue
		}
		found = true
		if r.Status != "closed" || len(r.RiskLog.Entries) != 1 ||
			r.RiskLog.Entries[0].StatusChange != "closed" {
			t.Errorf("risk = %+v", r)
		}
	}
	if !found {
		t.Fatal("the merged POA&M has no risk for ism-0043")
	}
	if !strings.Contains(se, "closed 1") {
		t.Errorf("summary does not report the closure: %s", se)
	}
}

// overdue is a standing agenda item: it must name the late risk and exit 1.
func TestOverdueNamesTheLateRisksAndExitsOne(t *testing.T) {
	doc, err := poam.Build(poam.Options{
		SystemID: "meridian", LastModified: "1970-01-01T00:00:00Z",
		Items: []poam.Item{
			{ControlID: "ism-0009", AssessorStatus: "Not Satisfied", Due: "2026-01-31", Owner: "alice", Severity: "High"},
			{ControlID: "ism-0043", AssessorStatus: "Not Satisfied", Due: "2027-06-30"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "poam.json")
	if err := os.WriteFile(path, doc, 0o600); err != nil {
		t.Fatal(err)
	}

	out, se, code := run(t, []string{"overdue", "--poam", path, "--as-of", "2026-04-01"}, "")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 when a risk is late: %s", code, se)
	}
	for _, want := range []string{"ism-0009", "alice", "High", "60"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not name %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "ism-0043") {
		t.Errorf("a risk due in 2027 was listed as late:\n%s", out)
	}

	if out, _, code := run(t, []string{"overdue", "--poam", path, "--as-of", "2026-01-01"}, ""); code != 0 {
		t.Errorf("exit = %d before any deadline: %s", code, out)
	}
}

// TestClassificationTypoFailsLoudly: Black flagged that a typo in
// --classification silently yields an empty list. Wired through
// mirror.NormalizeClassification, apply must now exit non-zero with a
// message naming the bands and the offending value.
func TestClassificationTypoFailsLoudly(t *testing.T) {
	_, se, code := run(t, []string{
		"apply", "--catalog", fixture("testdata/ism-catalog.json"),
		"--classification", "PROTECTD",
	}, "")
	if code == 0 {
		t.Fatal("apply with a classification typo must exit non-zero")
	}
	for _, want := range []string{"PROTECTED", "OFFICIAL:Sensitive", "PROTECTD"} {
		if !strings.Contains(se, want) {
			t.Errorf("typo message missing %q (got %q)", want, se)
		}
	}
}

// TestClassificationCaseInsensitive: a real Australian band typed in any case
// must be accepted and normalised, not rejected.
func TestClassificationCaseInsensitive(t *testing.T) {
	for _, band := range []string{"OFFICIAL:SENSITIVE", "official:sensitive", "Protected"} {
		so, se, code := run(t, []string{
			"apply", "--catalog", fixture("testdata/ism-catalog.json"),
			"--classification", band,
		}, "")
		if code != 0 {
			t.Fatalf("apply --classification %s exit = %d, want 0: %s\n%s", band, code, se, so)
		}
	}
}

// --- pack verb: reviewer-editable evidence-pack scaffold ---

func TestPackTextShowsSourceAndCrosswalk(t *testing.T) {
	so, se, code := run(t, []string{"pack", "--catalog", fixture("testdata/pack-energy-composite.json")}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s\n%s", code, se, so)
	}
	for _, want := range []string{
		"CIRMP CIRMP-S8", "SOCI SOCI-30AC", "AESCSF access-1h",
		"crosswalk: architecture-1g, architecture-3h, architecture-3k, risk-4c",
		"Cyber and information security (enhanced)",
		"does not assert implementation or certification",
	} {
		if !strings.Contains(so, want) {
			t.Errorf("pack text missing %q:\n%s", want, so)
		}
	}
	const sourceCol = "s.30AC"
	if !strings.Contains(so, sourceCol) {
		t.Errorf("pack text should carry the citation prose %q", sourceCol)
	}
}

func TestPackJSONHasBlankAssessorCells(t *testing.T) {
	so, se, code := run(t, []string{"pack", "--catalog", fixture("testdata/pack-energy-composite.json"), "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s\n%s", code, se, so)
	}
	var doc struct {
		Rows []struct {
			ControlID       string   `json:"control_id"`
			Source          string   `json:"source"`
			Implementation  string   `json:"implementation"`
			AssessorFinding string   `json:"assessor_finding"`
			AuditorNotes    string   `json:"auditor_notes"`
			Crosswalk       []string `json:"crosswalk"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("pack json parse: %v\n%s", err, so)
	}
	if len(doc.Rows) != 5 {
		t.Fatalf("pack rows = %d, want 5: %s", len(doc.Rows), so)
	}
	for i, r := range doc.Rows {
		if r.Implementation != "" || r.AssessorFinding != "" || r.AuditorNotes != "" {
			t.Errorf("row %d (%s): assessor cells must start blank: %+v", i, r.ControlID, r)
		}
	}
	crosswalkRows := 0
	for _, r := range doc.Rows {
		if len(r.Crosswalk) > 0 {
			crosswalkRows++
			if r.Source != "CIRMP" {
				t.Errorf("crosswalk found on %s (source %s), want it on CIRMP only", r.ControlID, r.Source)
			}
		}
	}
	if crosswalkRows != 1 {
		t.Errorf("crosswalk rows = %d, want exactly 1 (CIRMP-S8)", crosswalkRows)
	}
}

func TestPackXLSXRequiresOut(t *testing.T) {
	_, se, code := run(t, []string{"pack", "--catalog", fixture("testdata/pack-energy-composite.json"), "--format", "xlsx"}, "")
	if code == 0 {
		t.Fatalf("xlsx without --out must fail, got exit 0")
	}
	if !strings.Contains(se, "--out") {
		t.Errorf("xlsx failure should demand --out: %s", se)
	}
}
