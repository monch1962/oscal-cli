package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/render"
)

// fixture returns the absolute path of a repo fixture file. The test working
// directory is this package's dir (<root>/cmd/oscal-cli/), so the repo root is
// two levels up — the same convention as the subprocess harness.
func fixture(rel string) string {
	wd, _ := os.Getwd()
	return filepath.Join(filepath.Dir(filepath.Dir(wd)), rel)
}

// catalog reads a fixture OSCAL document as json.RawMessage so it can be
// embedded verbatim in a request body.
func catalog(t *testing.T, rel string) json.RawMessage {
	t.Helper()
	b, err := os.ReadFile(fixture(rel))
	if err != nil {
		t.Fatal(err)
	}
	return json.RawMessage(b)
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(serveMux())
	t.Cleanup(srv.Close)
	return srv
}

// postJSON sends one JSON request and returns the response plus its body.
func postJSON(t *testing.T, srv *httptest.Server, path string, body any) (*http.Response, []byte) {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(srv.URL+path, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, data
}

func TestServeIndex(t *testing.T) {
	srv := newServer(t)
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	for _, ep := range []string{"/apply", "/diff", "/matrix", "/matrix/irap", "/map", "/ssp", "/findings", "/components", "/component-def", "/assess", "/legacy", "/validate", "/fetch"} {
		if !strings.Contains(string(body), ep) {
			t.Errorf("index missing %s", ep)
		}
	}
}

func TestServeApplyJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/apply", map[string]any{
		"catalog":        catalog(t, "testdata/ism-catalog.json"),
		"classification": "PROTECTED",
		"format":         "json",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var controls []struct{ ID string }
	if err := json.Unmarshal(body, &controls); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(controls) == 0 {
		t.Fatal("no controls returned")
	}
	found := false
	for _, c := range controls {
		if c.ID == "ism-1637" {
			found = true
		}
	}
	if !found {
		t.Errorf("PROTECTED baseline missing ism-1637:\n%s", body)
	}
}

func TestServeApplyRequiresCatalogOrMirror(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/apply", map[string]any{"classification": "PROTECTED"})
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400: %s", resp.StatusCode, body)
	}
}

func TestServeDiffJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/diff", map[string]any{
		"old": catalog(t, "testdata/ism-catalog-old.json"),
		"new": catalog(t, "testdata/ism-catalog.json"),
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var res struct {
		Changed []string `json:"changed"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(res.Changed) != 1 || res.Changed[0] != "ism-1637" {
		t.Errorf("changed = %v, want [ism-1637]", res.Changed)
	}
}

func TestServeMatrixCSV(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/matrix", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"format":   "csv",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content-type = %q, want text/csv", ct)
	}
	if !strings.HasPrefix(string(body), "id,title,classification") {
		t.Errorf("csv missing header:\n%s", body)
	}
}

func TestServeIRAPXLSX(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/matrix/irap", map[string]any{
		"catalog": catalog(t, "testdata/ism-catalog-irap.json"),
		"format":  "xlsx",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/vnd.openxmlformats") {
		t.Errorf("content-type = %q, want xlsx", ct)
	}
	if len(body) == 0 {
		t.Error("empty xlsx body")
	}
	// An xlsx is a ZIP: the first two bytes are the PK magic.
	if len(body) < 2 || body[0] != 'P' || body[1] != 'K' {
		t.Errorf("body does not start with the ZIP magic: % x", body[:2])
	}
}

func TestServeMapJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/map", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"policy":   "package au.mapping\nmaps[\"every\"] { true }\n",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var rows []struct {
		ID               string   `json:"id"`
		MappedFrameworks []string `json:"mapped_frameworks"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(rows) == 0 {
		t.Fatal("no rows returned")
	}
	for _, r := range rows {
		if len(r.MappedFrameworks) != 1 || r.MappedFrameworks[0] != "every" {
			t.Errorf("control %s mapped_frameworks = %v, want [every]", r.ID, r.MappedFrameworks)
		}
	}
}

func TestServeMapInvalidPolicy(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/map", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"policy":   "package not valid rego",
	})
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400: %s", resp.StatusCode, body)
	}
}

func TestServeSSPJSONAndDeterminism(t *testing.T) {
	srv := newServer(t)
	req := map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"system":   "core-banking",
		"profile":  "#ISM_PROTECTED",
	}
	resp, body := postJSON(t, srv, "/ssp", req)
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var doc struct {
		SystemSecurityPlan json.RawMessage `json:"system-security-plan"`
	}
	if err := json.Unmarshal(body, &doc); err != nil || doc.SystemSecurityPlan == nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	_, body2 := postJSON(t, srv, "/ssp", req)
	if !bytes.Equal(body, body2) {
		t.Error("ssp output is not deterministic across calls")
	}
}

func TestServeFindingsJSON(t *testing.T) {
	rows := []render.IRAPRow{
		{ControlID: "ism-0009", Label: "NC", Title: "Control: ism-0009", Statement: "st.",
			Implementation: "implemented", Evidence: "evidence", AssessorFinding: "Satisfied"},
	}
	wb, err := render.IRAPXLSX(rows)
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/findings", map[string]any{
		"catalog":  catalog(t, "testdata/ism-catalog-irap.json"),
		"system":   "core-banking",
		"workbook": base64.StdEncoding.EncodeToString(wb),
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var doc struct {
		AssessmentResults struct {
			Results []struct {
				Findings json.RawMessage `json:"findings"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(doc.AssessmentResults.Results) == 0 {
		t.Fatal("no results in assessment-results document")
	}
	findings := string(doc.AssessmentResults.Results[0].Findings)
	if !strings.Contains(findings, "ism-0009") {
		t.Errorf("findings missing ism-0009:\n%s", findings)
	}
}

func TestServeFindingsBadWorkbook(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/findings", map[string]any{
		"catalog":  catalog(t, "testdata/ism-catalog-irap.json"),
		"system":   "core-banking",
		"workbook": base64.StdEncoding.EncodeToString([]byte("not an xlsx")),
	})
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400: %s", resp.StatusCode, body)
	}
}

func TestServeComponentsJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/components", map[string]any{
		"register": []map[string]string{{"name": "db", "type": "rds"}},
		"state":    []map[string]string{{"name": "db", "type": "ec2"}},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var res struct {
		Changed []string `json:"changed"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(res.Changed) != 1 || res.Changed[0] != "db" {
		t.Errorf("changed = %v, want [db]", res.Changed)
	}
}

func TestServeComponentDefJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/component-def", map[string]any{
		"manifest": []map[string]any{
			{"name": "kms", "type": "service", "controls": []string{"ism-0001"}, "source": "#ISM_PROTECTED"},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var doc struct {
		ComponentDefinition json.RawMessage `json:"component-definition"`
	}
	if err := json.Unmarshal(body, &doc); err != nil || doc.ComponentDefinition == nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
}

func TestServeAssessJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/assess", map[string]any{
		"component_definition": catalog(t, "data/work/kubernetes-hardening.component-definition.json"),
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var res struct {
		Rows []struct {
			ControlID string `json:"ControlID"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(res.Rows) == 0 {
		t.Error("no rows harvested")
	}
}

func TestServeLegacyJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/legacy", map[string]any{
		"rows": []map[string]any{
			{"system": "core-banking", "control_id": "ism-0001", "confidence": 0.9},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var res struct {
		Accepted []json.RawMessage `json:"accepted"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(res.Accepted) != 1 {
		t.Errorf("accepted = %d, want 1", len(res.Accepted))
	}
}

func TestServeValidateOK(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/validate", map[string]any{
		"document": catalog(t, "testdata/ism-catalog.json"),
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var res struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if !res.OK {
		t.Errorf("catalog should validate ok:\n%s", body)
	}
}

func TestServeValidateReportsProblems(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/validate", map[string]any{
		"document": map[string]any{"catalog": map[string]any{"uuid": "x"}},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var res struct {
		OK       bool     `json:"ok"`
		Problems []string `json:"problems"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if res.OK {
		t.Error("broken catalog reported ok")
	}
	if len(res.Problems) == 0 {
		t.Error("broken catalog reported no problems")
	}
}

func TestServeBadRequestAndUnknownPath(t *testing.T) {
	srv := newServer(t)
	resp, _ := postJSON(t, srv, "/apply", []byte("{not json"))
	if resp.StatusCode != 400 {
		t.Errorf("malformed body status = %d, want 400", resp.StatusCode)
	}
	resp, _ = postJSON(t, srv, "/apply", map[string]any{
		"catalog": catalog(t, "testdata/ism-catalog.json"),
		"format":  "bogus",
	})
	if resp.StatusCode != 400 {
		t.Errorf("unknown format status = %d, want 400", resp.StatusCode)
	}
	resp, err := http.Get(srv.URL + "/does-not-exist")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Errorf("unknown path status = %d, want 404", resp.StatusCode)
	}
}

// TestServeApplyMirrorBadSelectorIsClientError pins that an unknown mirror
// selector is the client's fault (400), not an upstream failure (502).
func TestServeApplyMirrorBadSelectorIsClientError(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/apply", map[string]any{
		"mirror": map[string]string{"classification": "BOGUS"},
	})
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400: %s", resp.StatusCode, body)
	}
}

func TestServeFetchBadSelectorIsClientError(t *testing.T) {
	srv := newServer(t)
	resp, err := http.Get(srv.URL + "/fetch?classification=BOGUS")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400: %s", resp.StatusCode, body)
	}
}

// TestServeRejectsTrailingJSON pins that a request body carrying two JSON
// values is rejected, not silently truncated to the first.
func TestServeRejectsTrailingJSON(t *testing.T) {
	srv := newServer(t)
	resp, err := http.Post(srv.URL+"/apply", "application/json",
		strings.NewReader(`{"classification":"PROTECTED"}{"second":true}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400 for a double-document body", resp.StatusCode)
	}
}

func TestLoopbackAddr(t *testing.T) {
	cases := []struct {
		addr string
		want bool
	}{
		{"127.0.0.1:8080", true},
		{"localhost:8080", true},
		{"[::1]:8080", true},
		{"0.0.0.0:8080", false},
		{":8080", false}, // empty host binds every interface
		{"10.0.0.1:8080", false},
	}
	for _, c := range cases {
		if got := loopbackAddr(c.addr); got != c.want {
			t.Errorf("loopbackAddr(%q) = %v, want %v", c.addr, got, c.want)
		}
	}
}
