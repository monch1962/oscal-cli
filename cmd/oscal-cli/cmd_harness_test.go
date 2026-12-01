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
	"encoding/json"
	"fmt"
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
	// Same for PDF: mutool must be on PATH for the extraction step. If it is
	// missing, the verb fails with a clear error rather than producing rows.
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
	for _, want := range []string{"apply", "diff", "matrix", "ssp", "map", "validate", "legacy", "fetch"} {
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

func TestNoArgsPrintsUsageAndFails(t *testing.T) {
	_, se, code := run(t, nil, "")
	if code == 0 {
		t.Fatal("expected non-zero exit for no arguments")
	}
	if !strings.Contains(se, "Usage:") {
		t.Errorf("stderr missing usage:\n%s", se)
	}
}
