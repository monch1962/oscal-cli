package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/monch1962/oscal-cli/internal/ar"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/render"
	"github.com/monch1962/oscal-cli/internal/ssp"
	"github.com/monch1962/oscal-cli/internal/validate"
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
	for _, ep := range []string{"/apply", "/diff", "/matrix", "/matrix/irap", "/map", "/ssp", "/findings", "/components", "/component-def", "/assess", "/legacy", "/validate", "/resolve", "/overdue", "/fetch"} {
		if !strings.Contains(string(body), ep) {
			t.Errorf("index missing %s", ep)
		}
	}
}

// TestServeWebUI: GET / serves the web UI (HTML), not the plain endpoint
// list. The page must still advertise every endpoint (the old index's job),
// carry the six persona names the wizards are built around, and expose the
// gated publish flow's dry-run/confirm vocabulary.
func TestServeWebUI(t *testing.T) {
	srv := newServer(t)
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	text := string(body)
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("content-type = %q, want text/html", ct)
	}
	for _, ep := range []string{"/apply", "/diff", "/matrix", "/matrix/irap", "/map", "/ssp", "/findings", "/components", "/component-def", "/assess", "/legacy", "/validate", "/resolve", "/overdue", "/fetch", "/report", "/publish", "/profile", "/catalog", "/plan", "/rollup", "/stale", "/trend", "/remediate"} {
		if !strings.Contains(text, ep) {
			t.Errorf("web UI missing endpoint %s", ep)
		}
	}
	for _, persona := range []string{"Architect", "Assessor", "Authorising Officer", "Baseline", "DevOps", "Instance"} {
		if !strings.Contains(text, persona) {
			t.Errorf("web UI missing persona %s", persona)
		}
	}
	for _, word := range []string{"dry-run", "confirm", "validate"} {
		if !strings.Contains(text, word) {
			t.Errorf("web UI missing %q", word)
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

// TestServeValidateFull: /validate accepts a `full` field that runs the strict
// NIST schema conformance, so a structurally-fine catalog missing mandatory
// metadata is rejected over HTTP exactly as it is on the CLI.
func TestServeValidateFull(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/validate", map[string]any{
		"document": map[string]any{
			"catalog": map[string]any{
				"uuid":     "11111111-1111-4111-8111-111111111111",
				"metadata": map[string]any{"title": "ISM", "version": "v2026.09.4"},
				"controls": []any{map[string]any{"id": "ism-1405", "title": "event logging"}},
			},
		},
		"full": true,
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
	if res.OK {
		t.Errorf("full validate should reject missing oscal-version/last-modified, got OK:\n%s", body)
	}
}

// TestServeMapOscal: POST /map with format:oscal emits the OSCAL Mapping
// model (mapping-collection root), not a traceability matrix — the portable
// form the web UI's cross-walk step produces.
func TestServeMapOscal(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/map", map[string]any{
		"controls": catalog(t, "testdata/controls-au-frameworks.json"),
		"policy":   "package au.mapping\nmaps[\"every\"] { true }\n",
		"format":   "oscal",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, body)
	}
	if _, ok := doc["mapping-collection"]; !ok {
		t.Fatalf("output has no mapping-collection root:\n%s", body)
	}
	// the strict gate: a served mapping must pass FullValidate against the
	// pinned NIST Mapping schema — the mapping element for every control must
	// carry non-empty targets, exactly as with the CLI's --format oscal.
	if st := validate.FullValidate(body); !st.OK {
		text, _ := validate.ProblemsText(st)
		t.Errorf("served map format=oscal failed FullValidate:\n%s", text)
	}
}

// TestServeReportRendered: /report with a rendered format (md) returns the
// brand-pack document rather than the model, and a bad brand/format is a 400.
func TestServeReportRendered(t *testing.T) {
	ar, err := os.ReadFile(filepath.Join("..", "..", "demo", "docs", "meridian.assessment-results.oscal.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/report", map[string]any{
		"ar":     json.RawMessage(ar),
		"client": "Example Client",
		"brand":  "standard",
		"format": "md",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	text := string(body)
	if !strings.HasPrefix(text, "#") {
		t.Errorf("markdown body should start with the title heading:\n%s", text)
	}
	if !strings.Contains(text, "Example Client") {
		t.Errorf("markdown body should carry the client fact:\n%s", text)
	}
	if !strings.Contains(text, "Generated by") {
		t.Errorf("markdown body should carry the provenance table:\n%s", text)
	}

	// a brand the server cannot find is a 400, and an unknown format is a 400
	resp2, body2 := postJSON(t, srv, "/report", map[string]any{"ar": json.RawMessage(ar), "brand": "nope", "format": "md"})
	if resp2.StatusCode != 400 {
		t.Errorf("missing brand status = %d, want 400; body: %s", resp2.StatusCode, body2)
	}
	resp3, _ := postJSON(t, srv, "/report", map[string]any{"ar": json.RawMessage(ar), "brand": "standard", "format": "frobnicate"})
	if resp3.StatusCode != 400 {
		t.Errorf("unknown format status = %d, want 400; got %d", resp3.StatusCode, resp3.StatusCode)
	}
}

// TestServePublishGates exercises the gated /publish flow without touching a
// live Confluence host:
//   - dry_run returns the plan (title, body bytes, content sha, target) and
//     needs no token (the token comes from env, never the body);
//   - a confirm before any dry-run is refused (nothing was armed);
//   - a confirm of unarmed content after a dry-run of different content is
//     refused;
//   - a confirm of armed content with no CONFLUENCE_TOKEN in the server env is
//     refused (credential rule: token is read from env, never accepted in the
//     request body).
func TestServePublishGates(t *testing.T) {
	ar, err := os.ReadFile(filepath.Join("..", "..", "demo", "docs", "meridian.assessment-results.oscal.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(t)

	// dry-run: plan, no token required, nothing written
	resp, body := postJSON(t, srv, "/publish", map[string]any{
		"dry_run": true, "format": "json",
		"ar": json.RawMessage(ar), "brand": "standard", "space": "SEC",
		"base": "https://acme.atlassian.net", "title": "Meridian security assessment",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("dry-run status = %d, body: %s", resp.StatusCode, body)
	}
	var plan struct {
		WouldPublish string `json:"would_publish"`
		ContentSHA   string `json:"content_sha256"`
		BodyBytes    int    `json:"body_bytes"`
	}
	if err := json.Unmarshal(body, &plan); err != nil {
		t.Fatalf("dry-run not a plan: %v\n%s", err, body)
	}
	if plan.WouldPublish == "" || plan.ContentSHA == "" || plan.BodyBytes == 0 {
		t.Errorf("dry-run plan incomplete: %s", body)
	}

	// confirm with no token in env must be refused — the armed gate and the
	// token gate together guarantee a real publish never happens without a
	// server-side credential.
	// (only the exact dry-run content gets armed)
	tokenBackup := os.Getenv("CONFLUENCE_TOKEN")
	os.Unsetenv("CONFLUENCE_TOKEN")
	t.Cleanup(func() {
		if tokenBackup != "" {
			os.Setenv("CONFLUENCE_TOKEN", tokenBackup)
		} else {
			os.Unsetenv("CONFLUENCE_TOKEN")
		}
	})
	respC, bodyC := postJSON(t, srv, "/publish", map[string]any{
		"dry_run": false, "format": "json",
		"ar": json.RawMessage(ar), "brand": "standard", "space": "SEC",
		"base": "https://acme.atlassian.net", "title": "Meridian security assessment",
	})
	// Either the arming gate or the token gate fires; it must NOT be a 200
	// (a real publish must never happen without a token in env).
	if respC.StatusCode == 200 {
		t.Fatalf("confirm succeeded without a token in env — the credential rule is broken:\n%s", bodyC)
	}

	// The arming gate independently holds: with a token present but the content
	// never dry-run-armed, the confirm is still refused before any network call.
	os.Setenv("CONFLUENCE_TOKEN", "dummy")
	os.Setenv("CONFLUENCE_EMAIL", "dummy@example.com")
	publishArmed.Lock()
	for k := range publishArmed.content {
		delete(publishArmed.content, k)
	}
	publishArmed.Unlock()
	respU, bodyU := postJSON(t, srv, "/publish", map[string]any{
		"dry_run": false, "format": "json",
		"ar": json.RawMessage(ar), "brand": "standard", "space": "SEC",
		"base": "https://acme.atlassian.net", "title": "Meridian security assessment",
	})
	if respU.StatusCode != http.StatusForbidden {
		t.Fatalf("confirm of never-dry-run content = %d, want 403 (arming gate must hold even with a token); body: %s", respU.StatusCode, bodyU)
	}
	if !strings.Contains(string(bodyU), "dry-run first") {
		t.Errorf("arming-gate response should say the content was not dry-run first: %s", bodyU)
	}
}

// TestServeCatalogFromScratch: POST /catalog turns a {title, controls:[...]}
// list into a from-scratch OSCAL catalog — the wizard's "Build a catalogue"
// mode. Prose lands in each control's statement part, and the emitted document
// must satisfy the same full schema conformance the CLI's catalog verb and
// resolve require.
func TestServeCatalogFromScratch(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/catalog", map[string]any{
		"title": "Org controls",
		"controls": []map[string]any{
			{"id": "org-1", "title": "Restrict access", "prose": "Access is restricted to authorised personnel."},
			{"id": "org-2", "title": "Event logging", "prose": "Security events are logged."},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var out struct {
		Catalog struct {
			UUID     string `json:"uuid"`
			Metadata struct {
				Title string `json:"title"`
			} `json:"metadata"`
			Controls []struct {
				ID    string `json:"id"`
				Parts []struct {
					Name  string `json:"name"`
					Prose string `json:"prose"`
				} `json:"parts"`
			} `json:"controls"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if out.Catalog.UUID == "" {
		t.Error("catalog has no uuid")
	}
	if out.Catalog.Metadata.Title != "Org controls" {
		t.Errorf("title = %q, want Org controls", out.Catalog.Metadata.Title)
	}
	if len(out.Catalog.Controls) != 2 || out.Catalog.Controls[0].Parts[0].Name != "statement" || out.Catalog.Controls[0].Parts[0].Prose == "" {
		t.Errorf("controls missing statement prose: %+v", out.Catalog.Controls)
	}
	if st := validate.FullValidate(body); !st.OK {
		text, _ := validate.ProblemsText(st)
		t.Errorf("served /catalog failed FullValidate:\n%s", text)
	}

	// a control with an empty id is a 400
	resp2, body2 := postJSON(t, srv, "/catalog", map[string]any{
		"title":    "t",
		"controls": []map[string]any{{"id": "", "title": "x"}},
	})
	if resp2.StatusCode != 400 {
		t.Fatalf("empty-id control: status = %d, want 400; body: %s", resp2.StatusCode, body2)
	}
}

// TestServeProfile authors an OSCAL profile over HTTP from a catalogue
// document in the body + a control pick list. The import href is the
// client-supplied workspace catalogue id, not a disk basename, and a pick the
// catalogue does not carry is a 400 (anti-dangling gate).
func TestServeProfile(t *testing.T) {
	cat := `{"catalog":{"uuid":"c1","metadata":{"title":"c","version":"1"},
		"controls":[{"id":"CIRMP-S6","title":"Material risk"},{"id":"CIRMP-S8","title":"Cyber hazards"}]}}`
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/profile", map[string]any{
		"catalog":     json.RawMessage(cat),
		"catalog_id":  "coresys",
		"title":       "Supplier baseline",
		"version":     "2026-12",
		"control_ids": []string{"CIRMP-S6", "CIRMP-S8"},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var out struct {
		Profile struct {
			UUID     string `json:"uuid"`
			Metadata struct {
				Title   string `json:"title"`
				Version string `json:"version"`
			} `json:"metadata"`
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if out.Profile.UUID == "" {
		t.Error("profile has no uuid")
	}
	if out.Profile.Metadata.Title != "Supplier baseline" || out.Profile.Metadata.Version != "2026-12" {
		t.Errorf("metadata = %+v", out.Profile.Metadata)
	}
	if len(out.Profile.Imports) != 1 {
		t.Fatalf("imports = %+v, want one import", out.Profile.Imports)
	}
	if out.Profile.Imports[0].Href != "coresys" {
		t.Errorf("import href = %q, want the workspace catalogue id coresys", out.Profile.Imports[0].Href)
	}
	if len(out.Profile.Imports[0].Include) != 1 {
		t.Fatalf("include-controls = %+v", out.Profile.Imports[0].Include)
	}
	if got := strings.Join(out.Profile.Imports[0].Include[0].WithIDs, ","); got != "CIRMP-S6,CIRMP-S8" {
		t.Errorf("with-ids = %q, want CIRMP-S6,CIRMP-S8", got)
	}

	// a dropped required field is a 400
	resp2, body2 := postJSON(t, srv, "/profile", map[string]any{"catalog": json.RawMessage(cat)})
	if resp2.StatusCode != 400 {
		t.Fatalf("missing-field status = %d, want 400; body: %s", resp2.StatusCode, body2)
	}

	// a dangling pick is a 400
	resp3, body3 := postJSON(t, srv, "/profile", map[string]any{
		"catalog": json.RawMessage(cat), "catalog_id": "coresys",
		"title": "b", "version": "1", "control_ids": []string{"NOPE-X"},
	})
	if resp3.StatusCode != 400 {
		t.Fatalf("dangling pick status = %d, want 400; body: %s", resp3.StatusCode, body3)
	}
	if !strings.Contains(string(body3), "NOPE-X") {
		t.Errorf("400 body should name the dangling control: %s", body3)
	}
}

// TestServeProfileMultiCatalogue: POST /profile with a `catalogues` pick-set
// (each entry its own catalogue + control pick) emits an N-import profile with
// a per-source merge.custom — the wizard's "pick several catalogues" flow.
func TestServeProfileMultiCatalogue(t *testing.T) {
	ism := `{"catalog":{"uuid":"ism","metadata":{"title":"ISM","version":"v"},
  "controls":[{"id":"ism-1","title":"Logging"},{"id":"ism-2","title":"Identity"}]}}`
	aes := `{"catalog":{"uuid":"aes","metadata":{"title":"AESCSF","version":"2"},
  "controls":[{"id":"threat-1l","title":"Vuln monitoring"}]}}`
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/profile", map[string]any{
		"title":   "Combined baseline",
		"version": "2026-12",
		"catalogues": []map[string]any{
			{"catalog": json.RawMessage(ism), "catalog_id": "ism-ws", "control_ids": []string{"ism-1"}},
			{"catalog": json.RawMessage(aes), "catalog_id": "aes-ws", "control_ids": []string{"threat-1l"}},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var out struct {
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
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(out.Profile.Imports) != 2 {
		t.Fatalf("imports = %d, want 2: %s", len(out.Profile.Imports), body)
	}
	if out.Profile.Imports[0].Href != "ism-ws" || out.Profile.Imports[1].Href != "aes-ws" {
		t.Errorf("import hrefs = %q/%q, want the workspace ids in pick order", out.Profile.Imports[0].Href, out.Profile.Imports[1].Href)
	}
	if got := strings.Join(out.Profile.Imports[0].Include[0].WithIDs, ","); got != "ism-1" {
		t.Errorf("first import with-ids = %q, want ism-1", got)
	}
	if len(out.Profile.Merge.Custom.Groups) != 2 {
		t.Errorf("multi-source profile needs a merge.custom per source, got %d", len(out.Profile.Merge.Custom.Groups))
	}

	// a dangling pick in ANY catalogue is a 400
	resp2, body2 := postJSON(t, srv, "/profile", map[string]any{
		"title": "t", "version": "1",
		"catalogues": []map[string]any{
			{"catalog": json.RawMessage(ism), "catalog_id": "ism-ws", "control_ids": []string{"NOPE-X"}},
		},
	})
	if resp2.StatusCode != 400 || !strings.Contains(string(body2), "NOPE-X") {
		t.Errorf("dangling multi pick: status = %d, body: %s", resp2.StatusCode, body2)
	}
}

// TestServeProfileBespoke: a `bespoke` companion catalogue in the pick-set is
// imported as a final source selecting all its controls — the legal OSCAL home
// for organisation-specific controls the wizard lets a user add.
func TestServeProfileBespoke(t *testing.T) {
	ism := `{"catalog":{"uuid":"ism","metadata":{"title":"ISM","version":"v"},
  "controls":[{"id":"ism-1","title":"Logging"}]}}`
	bespoke := `{"catalog":{"uuid":"b1","metadata":{"title":"Org","version":"1"},
  "controls":[{"id":"org-1","title":"SecOps runbook"}]}}`
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/profile", map[string]any{
		"title": "t", "version": "1",
		"catalogues": []map[string]any{
			{"catalog": json.RawMessage(ism), "catalog_id": "ism-ws", "control_ids": []string{"ism-1"}},
		},
		"bespoke": map[string]any{"catalog": json.RawMessage(bespoke), "catalog_id": "org-ws"},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var out struct {
		Profile struct {
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(out.Profile.Imports) != 2 {
		t.Fatalf("imports = %d, want 2 (source + bespoke): %s", len(out.Profile.Imports), body)
	}
	last := out.Profile.Imports[len(out.Profile.Imports)-1]
	if last.Href != "org-ws" {
		t.Errorf("bespoke href = %q, want org-ws", last.Href)
	}
	if got := strings.Join(last.Include[0].WithIDs, ","); got != "org-1" {
		t.Errorf("bespoke should select all its controls, got %q", got)
	}
}

// TestServeBespoke (above) covers a pasted bespoke catalogue. This covers
// the parity paths: an empty control_ids pick means "the whole baseline" (the
// CLI's --import CATA with no ids), and a typed bespoke.controls list builds
// the companion catalogue server-side instead of pasting it.
func TestServeProfileWholeBaselineAndTypedBespoke(t *testing.T) {
	ism := `{"catalog":{"uuid":"ism","metadata":{"title":"ISM","version":"v"},
  "controls":[{"id":"ism-1","title":"Logging"},{"id":"ism-2","title":"Identity"}]}}`
	aes := `{"catalog":{"uuid":"aes","metadata":{"title":"AESCSF","version":"2"},
  "controls":[{"id":"threat-1l","title":"Vuln monitoring"}]}}`
	srv := newServer(t)

	// Whole baseline: catalogues entry with NO control_ids selects every control.
	resp, body := postJSON(t, srv, "/profile", map[string]any{
		"title": "t", "version": "1",
		"catalogues": []map[string]any{
			{"catalog": json.RawMessage(ism), "catalog_id": "ism-ws", "control_ids": []string{}},
			{"catalog": json.RawMessage(aes), "catalog_id": "aes-ws", "control_ids": []string{"threat-1l"}},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("whole-baseline pick: status = %d, body: %s", resp.StatusCode, body)
	}
	var out struct {
		Profile struct {
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	got0 := strings.Join(out.Profile.Imports[0].Include[0].WithIDs, ",")
	if got0 != "ism-1,ism-2" {
		t.Errorf("empty control_ids should select the whole baseline, got %q", got0)
	}

	// Typed bespoke controls: bespoke.controls builds the companion catalogue.
	resp2, body2 := postJSON(t, srv, "/profile", map[string]any{
		"title": "t", "version": "1",
		"catalogues": []map[string]any{
			{"catalog": json.RawMessage(ism), "catalog_id": "ism-ws", "control_ids": []string{"ism-1"}},
		},
		"bespoke": map[string]any{
			"catalog_id": "org-ws",
			"controls": []map[string]string{
				{"id": "org-1", "title": "SecOps runbook"},
				{"id": "org-2", "title": "Vendor let-slips"},
			},
		},
	})
	if resp2.StatusCode != 200 {
		t.Fatalf("typed bespoke: status = %d, body: %s", resp2.StatusCode, body2)
	}
	var out2 struct {
		Profile struct {
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(body2, &out2); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body2)
	}
	if len(out2.Profile.Imports) != 2 {
		t.Fatalf("typed bespoke should add a 2nd import, got %d\n%s", len(out2.Profile.Imports), body2)
	}
	last := out2.Profile.Imports[1]
	if last.Href != "org-ws" {
		t.Errorf("typed bespoke import href = %q, want org-ws", last.Href)
	}
	if got := strings.Join(last.Include[0].WithIDs, ","); got != "org-1,org-2" {
		t.Errorf("typed bespoke should select all its controls, got %q", got)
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

// TestHashEvidenceSlugCollision pins that two evidence files whose names
// normalise to the same slug are rejected: silently hashing one file for both
// evidence strings would point a finding's digest at the wrong artefact.
func TestHashEvidenceSlugCollision(t *testing.T) {
	dir := t.TempDir()
	files := []string{"Board Minutes.pdf", "board-minutes.txt"}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	findings := []ar.Finding{{Evidence: "Board Minutes", AssessorStatus: "Not Satisfied"}}
	if _, err := hashEvidence(dir, findings); err == nil {
		t.Fatal("want error for two evidence files matching the same slug, got nil")
	}
}

// TestSSPSystemID pins the helper that names a plan in machine-readable output:
// it must read the system id from the document, not from the path it arrived on.
func TestSSPSystemID(t *testing.T) {
	data, err := ssp.Build([]oscal.Control{{ID: "ism-0001"}}, ssp.Options{
		SystemID: "core-banking",
		Profile:  "#ISM_PROTECTED",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := sspSystemID(data); got != "core-banking" {
		t.Errorf("sspSystemID = %q, want core-banking", got)
	}
}

// TestServeNewEndpoints covers the verbs that postdate the original API: plan,
// rollup, stale and version, plus the poam mode of /findings.
func TestServePlanJSON(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/plan", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"system":   "core-banking",
		"ssp":      "meridian.ssp.oscal.json",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var doc struct {
		Plan json.RawMessage `json:"assessment-plan"`
	}
	if err := json.Unmarshal(body, &doc); err != nil || doc.Plan == nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
}

func TestServeRollupJSON(t *testing.T) {
	// One AR document, built through the real findings flow, then rolled up.
	rows := []render.IRAPRow{
		{ControlID: "ism-0009", Label: "NC", Title: "Control: ism-0009", Statement: "st.",
			Implementation: "done", AssessorFinding: "Satisfied"},
	}
	wb, err := render.IRAPXLSX(rows)
	if err != nil {
		t.Fatal(err)
	}
	arResp, arBody := postJSON(t, newServer(t), "/findings", map[string]any{
		"catalog":  catalog(t, "testdata/ism-catalog-irap.json"),
		"system":   "core-banking",
		"workbook": base64.StdEncoding.EncodeToString(wb),
	})
	if arResp.StatusCode != 200 {
		t.Fatalf("findings status = %d: %s", arResp.StatusCode, arBody)
	}
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/rollup", map[string]any{
		"ars": []map[string]any{{"name": "a.json", "data": json.RawMessage(arBody)}},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var rowsOut []struct {
		System string `json:"System"`
		Scope  int    `json:"Scope"`
	}
	if err := json.Unmarshal(body, &rowsOut); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(rowsOut) != 1 || rowsOut[0].System != "core-banking" {
		t.Errorf("rollup rows = %+v, want one core-banking row", rowsOut)
	}
}

func TestServeStaleJSON(t *testing.T) {
	srv := newServer(t)
	sspResp, sspBody := postJSON(t, srv, "/ssp", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"system":   "core-banking",
		"profile":  "#ISM_PROTECTED",
	})
	if sspResp.StatusCode != 200 {
		t.Fatalf("ssp status = %d: %s", sspResp.StatusCode, sspBody)
	}
	resp, body := postJSON(t, srv, "/stale", map[string]any{
		"ssp":    json.RawMessage(sspBody),
		"latest": "v2026.09.4",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var out struct {
		System   string `json:"system"`
		Stale    bool   `json:"stale"`
		Recorded string `json:"recorded-baseline"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if out.System != "core-banking" {
		t.Errorf("system = %q, want core-banking (the plan's id, not a path)", out.System)
	}
}

func TestServeVersion(t *testing.T) {
	srv := newServer(t)
	resp, err := http.Get(srv.URL + "/version")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.HasPrefix(string(body), "oscal-cli ") {
		t.Errorf("version = %q, status %d", body, resp.StatusCode)
	}
}

func TestServeFindingsPoam(t *testing.T) {
	rows := []render.IRAPRow{
		{ControlID: "ism-0009", Label: "NC", Title: "Control: ism-0009", Statement: "st.",
			Implementation: "missing", AssessorFinding: "Not Satisfied"},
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
		"poam":     true,
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var doc struct {
		Poam json.RawMessage `json:"plan-of-action-and-milestones"`
	}
	if err := json.Unmarshal(body, &doc); err != nil || doc.Poam == nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
}

// A loopback-bound API is still reachable by any page the user visits: a
// cross-origin GET needs no preflight, and a hostile DNS name can rebind to
// 127.0.0.1. The gate refuses browser-initiated requests from FOREIGN origins
// (the DNS-rebinding protection), and refuses a foreign Host only while the
// server is bound to loopback — binding beyond loopback is the operator's
// documented decision. A request from a LOOPBACK origin is the web UI itself
// (a page this server served), so it is admitted like a CLI client.
func TestServeGate(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	cases := []struct {
		name          string
		boundLoopback bool
		host          string
		origin        string
		want          int
	}{
		{"loopback host, loopback bind", true, "127.0.0.1:8080", "", http.StatusOK},
		{"localhost host, loopback bind", true, "localhost:8080", "", http.StatusOK},
		{"foreign host, loopback bind", true, "evil.example:8080", "", http.StatusForbidden},
		{"origin present, loopback bind", true, "127.0.0.1:8080", "https://evil.example", http.StatusForbidden},
		{"foreign host, public bind", false, "evil.example:8080", "", http.StatusOK},
		{"origin present, public bind", false, "evil.example:8080", "https://evil.example", http.StatusForbidden},
		{"loopback origin, loopback bind", true, "127.0.0.1:8080", "http://127.0.0.1:8080", http.StatusOK},
		{"loopback origin localhost", true, "127.0.0.1:8080", "http://localhost:8080", http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/fetch?classification=PROTECTED", nil)
			req.Host = c.host
			if c.origin != "" {
				req.Header.Set("Origin", c.origin)
			}
			serveGate(c.boundLoopback, "", ok).ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Errorf("status = %d, want %d", rec.Code, c.want)
			}
		})
	}
}

// A client that opens a connection and sends nothing must not hold it. The
// test drives the real server over a real socket with the header timeout
// shrunk, so it proves the setting is wired, not that a struct has a field.
func TestServeClosesAStalledHeader(t *testing.T) {
	old := serveReadHeaderTimeout
	serveReadHeaderTimeout = 100 * time.Millisecond
	defer func() { serveReadHeaderTimeout = old }()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := newServeServer(ln.Addr().String(), "")
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))

	// Not a byte is written: the server must close the connection itself.
	if _, err := conn.Read(make([]byte, 1)); err == nil {
		t.Fatal("server kept a stalled header open past the read timeout")
	}
}

// Headers alone do not bound a request: a client can send a Content-Length and
// then dribble the body. The read timeout must end that request, or one client
// holds a handler (and its 64 MB budget) indefinitely.
func TestServeClosesAStalledBody(t *testing.T) {
	old := serveReadTimeout
	serveReadTimeout = 100 * time.Millisecond
	defer func() { serveReadTimeout = old }()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := newServeServer(ln.Addr().String(), "")
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// Headers complete, body promised and never sent.
	_, _ = conn.Write([]byte("POST /validate HTTP/1.1\r\nHost: 127.0.0.1\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n"))
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	if _, err := conn.Read(make([]byte, 1)); err == nil {
		return // the server answered or closed: the read timeout is doing its job
	} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Fatal("server left a stalled body open past the read timeout")
	}
}

// Each in-flight request may hold up to 64 MB, so saturation has to answer
// immediately with 503 rather than queue a 9th body behind eight.
func TestLimitConcurrentRefusesWhenSaturated(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	h := limitConcurrent(1, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		w.WriteHeader(http.StatusOK)
	}))

	go func() { h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/validate", nil)) }()
	<-started

	done := make(chan int, 1)
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/validate", nil))
		done <- rec.Code
	}()

	select {
	case code := <-done:
		if code != http.StatusServiceUnavailable {
			t.Fatalf("second request got %d, want 503", code)
		}
	case <-time.After(time.Second):
		t.Fatal("second request was queued while the server was saturated, want an immediate 503")
	}
	close(release)
}

// The serve cache holds downloaded baselines, so it belongs with the user's
// other caches rather than a predictable path in a shared /tmp, and nothing
// outside the user's account should be able to read it.
func TestServeCacheDirIsPrivate(t *testing.T) {
	dir, err := serveCacheDir()
	if err != nil {
		t.Fatalf("serveCacheDir: %v", err)
	}
	base, err := os.UserCacheDir()
	if err != nil {
		t.Skip("no user cache dir on this platform")
	}
	if !strings.HasPrefix(dir, base+string(os.PathSeparator)) {
		t.Errorf("cache dir = %q, want it under %q", dir, base)
	}
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("cache dir not created: %v", err)
	}
	if perm := fi.Mode().Perm(); perm != 0o700 {
		t.Errorf("cache dir mode = %o, want 700", perm)
	}
}

// A keep-alive connection that goes quiet must not be held forever: idle
// connections are how a handful of clients pin a server's file descriptors.
func TestServeClosesAnIdleKeepAlive(t *testing.T) {
	old := serveIdleTimeout
	serveIdleTimeout = 100 * time.Millisecond
	defer func() { serveIdleTimeout = old }()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := newServeServer(ln.Addr().String(), "")
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// One complete request, read to the end, leaves the connection idle.
	if _, err := fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, err = conn.Read(make([]byte, 1))
	switch {
	case err == nil:
		t.Fatal("server sent data on an idle connection")
	case isTimeout(err):
		// Still open: the read deadline fired before the server closed it.
		t.Fatal("server kept an idle keep-alive connection open past the idle timeout")
	}
	// Any other error is the close being seen (usually io.EOF): that is a pass.
}

// isTimeout reports whether err is a deadline that fired, as opposed to the
// connection being closed by the other end.
func isTimeout(err error) bool {
	ne, ok := err.(net.Error)
	return ok && ne.Timeout()
}

// serve is becoming an interface, not a demo, so the token is the difference
// between "anyone on the network can evaluate our overlay policy" and a
// service. A missing or wrong token is a 401; the browser/rebinding refusals
// still apply even with a valid one.
func TestServeGateRequiresTheToken(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	gate := serveGate(true, "s3cret-token", ok)

	cases := []struct {
		name   string
		header string
		origin string
		want   int
	}{
		{"no token", "", "", http.StatusUnauthorized},
		{"wrong token", "Bearer nope", "", http.StatusUnauthorized},
		{"right token", "Bearer s3cret-token", "", http.StatusOK},
		{"right token, browser origin", "Bearer s3cret-token", "https://evil.example", http.StatusForbidden},
		{"right token, foreign host", "Bearer s3cret-token", "", http.StatusOK}, // host rule tested separately
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/fetch?classification=PROTECTED", nil)
			req.Host = "127.0.0.1:8080"
			if c.header != "" {
				req.Header.Set("Authorization", c.header)
			}
			if c.origin != "" {
				req.Header.Set("Origin", c.origin)
			}
			gate.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d", rec.Code, c.want)
			}
			if c.want == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") == "" {
				t.Error("401 without a WWW-Authenticate header")
			}
		})
	}
}

// A 4xx is the caller's own mistake, so the message is theirs to read. A 5xx is
// ours or an upstream's, and its text can name cache paths and hosts that the
// caller has no business seeing: the body stays stable, the detail goes to the
// server's own log.
func TestErrorBodyDoesNotLeakInternalDetail(t *testing.T) {
	rec := httptest.NewRecorder()
	apiError(rec, http.StatusBadGateway, errors.New("fetch https://mirror: open /Users/someone/Library/Caches/oscal-cli/serve/v1/ISM.json.sha256: permission denied"))
	body := rec.Body.String()
	if strings.Contains(body, "/Users/") || strings.Contains(body, "sha256") {
		t.Errorf("502 body leaks internal detail: %s", body)
	}
	if !strings.Contains(body, "upstream fetch failed") {
		t.Errorf("502 body = %s, want a stable message", body)
	}

	rec = httptest.NewRecorder()
	apiError(rec, http.StatusBadRequest, errors.New(`invalid format "yaml" (allowed: json, text)`))
	if !strings.Contains(rec.Body.String(), "invalid format") {
		t.Errorf("400 body = %s, want the caller's own error to survive", rec.Body.String())
	}
}

// The CLI refuses a workbook whose rows fall outside the plan it answers. The
// API accepted them, which made the two surfaces disagree about what an
// assessment-results document may contain.
func TestServeFindingsRejectsRowsOutsideThePlanScope(t *testing.T) {
	rows := []render.IRAPRow{
		{ControlID: "ism-0009", Label: "NC", Title: "Control: ism-0009", Statement: "st.",
			Implementation: "implemented", Evidence: "evidence", AssessorFinding: "Satisfied"},
	}
	wb, err := render.IRAPXLSX(rows)
	if err != nil {
		t.Fatal(err)
	}
	plan := map[string]any{"assessment-plan": map[string]any{
		"uuid":       "aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa",
		"metadata":   map[string]any{"title": "plan", "last-modified": "1970-01-01T00:00:00Z", "version": "1", "oscal-version": "1.2.3"},
		"import-ssp": map[string]any{"href": "./meridian.ssp.json"},
		"reviewed-controls": map[string]any{
			"control-selections": []any{map[string]any{
				"include-controls": []any{map[string]any{"control-id": "ism-0043"}},
			}},
		},
	}}
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/findings", map[string]any{
		"catalog":  catalog(t, "testdata/ism-catalog-irap.json"),
		"system":   "core-banking",
		"workbook": base64.StdEncoding.EncodeToString(wb),
		"plan":     plan,
	})
	if resp.StatusCode != 400 {
		t.Fatalf("status = %d, want 400 (rows outside the plan's scope); body: %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "outside the plan's scope") {
		t.Errorf("error does not name the breach: %s", body)
	}
}

func TestServeReportJSON(t *testing.T) {
	ar, err := os.ReadFile(filepath.Join("..", "..", "demo", "docs", "meridian.assessment-results.oscal.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/report", map[string]any{
		"ar": json.RawMessage(ar), "client": "Example Client", "marking": "PROTECTED",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var m struct {
		SchemaVersion int `json:"schema-version"`
		Report        struct {
			Client     string `json:"client"`
			Exceptions []any  `json:"exceptions"`
			Appendix   []any  `json:"appendix"`
			Summary    struct {
				Scope int `json:"scope"`
			} `json:"summary"`
			Notice string `json:"notice"`
		} `json:"report"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("not a report model: %v: %s", err, body)
	}
	if m.SchemaVersion != 1 || m.Report.Client != "Example Client" || m.Report.Notice == "" {
		t.Errorf("model = %+v", m)
	}
	if m.Report.Summary.Scope != len(m.Report.Appendix) {
		t.Errorf("appendix (%d) does not cover the scope (%d)", len(m.Report.Appendix), m.Report.Summary.Scope)
	}

	resp, _ = postJSON(t, srv, "/report", map[string]any{"format": "json"})
	if resp.StatusCode != 400 {
		t.Errorf("missing ar: status = %d, want 400", resp.StatusCode)
	}
}

func TestServeTrendJSON(t *testing.T) {
	ar := func(findings string) map[string]any {
		return map[string]any{"assessment-results": map[string]any{
			"uuid": "aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa",
			"metadata": map[string]any{"title": "AR", "last-modified": "1970-01-01T00:00:00Z",
				"version": "1", "oscal-version": "1.2.3"},
			"results": []any{map[string]any{
				"uuid": "bbbbbbbb-2222-4222-8222-bbbbbbbbbbbb", "title": "AR", "description": "x",
				"reviewed-controls": map[string]any{"control-selections": []any{map[string]any{
					"include-controls": []any{map[string]any{"control-id": "ism-1"}}}}},
				"findings": json.RawMessage(findings),
			}},
		}}
	}
	f := `[{"uuid":"cccccccc-3333-4333-8333-cccccccccccc","title":"ism-1","description":"x","target":{"type":"objective-id","target-id":"ism-1","status":{"state":"not-satisfied"}}}]`
	g := `[{"uuid":"cccccccc-3333-4333-8333-cccccccccccc","title":"ism-1","description":"x","target":{"type":"objective-id","target-id":"ism-1","status":{"state":"satisfied"}}}]`
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/trend", map[string]any{"old": ar(f), "new": ar(g)})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, body: %s", resp.StatusCode, body)
	}
	var r struct {
		Summary struct {
			Closed int `json:"closed"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("not JSON: %v: %s", err, body)
	}
	if r.Summary.Closed != 1 {
		t.Errorf("closed = %d, want 1", r.Summary.Closed)
	}
}

// TestServeSummariseBadInput: POST /summarise enforces the CLI's
// exactly-one-of catalog|controls contract: no inputs -> 400, both inputs -> 400.
func TestServeSummariseBadInput(t *testing.T) {
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/summarise", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("no inputs: status = %d, want 400; body: %s", resp.StatusCode, body)
	}
	resp, body = postJSON(t, srv, "/summarise", map[string]any{
		"catalog":  json.RawMessage(`{"catalog":{"metadata":{"title":"t","version":"1"}}}`),
		"controls": json.RawMessage(`[]`),
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("both inputs: status = %d, want 400; body: %s", resp.StatusCode, body)
	}
}

// TestCatalogDoc: the serve-side catalogue loader unmarshals a request-body
// OSCAL catalog and rejects empty/malformed input.
func TestCatalogDoc(t *testing.T) {
	cat := `{"catalog":{"metadata":{"title":"sample","version":"1"},"groups":[]}}`
	got, err := catalogDoc(json.RawMessage(cat))
	if err != nil {
		t.Fatalf("catalogDoc: %v", err)
	}
	if got.Catalog.Metadata.Title != "sample" {
		t.Errorf("title = %q, want sample", got.Catalog.Metadata.Title)
	}
	if _, err := catalogDoc(json.RawMessage(``)); err == nil {
		t.Error("empty raw should error")
	}
	if _, err := catalogDoc(json.RawMessage(`{"bogus":`)); err == nil {
		t.Error("malformed json should error")
	}
}

// TestServeSummarise: POST /summarise renders the human framework summary
// from a catalog body (text) and the machine rows (json) — the wizard's
// "view the catalogue as a page" step.
func TestServeSummarise(t *testing.T) {
	cat := `{"catalog":{"metadata":{"title":"t","version":"1"},"groups":[
		{"id":"g1","title":"Pillar A","controls":[
			{"id":"ctl-1","title":"First control","parts":[
				{"id":"p1","name":"statement","prose":"The statement"}],
				"props":[{"name":"pillar","value":"Pillar A"}]}]}]}}`
	srv := newServer(t)

	resp, body := postJSON(t, srv, "/summarise", map[string]any{
		"catalog": json.RawMessage(cat),
		"format":  "text",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("text: status = %d, body: %s", resp.StatusCode, body)
	}
	text := string(body)
	if !strings.Contains(text, "Pillar A") || !strings.Contains(text, "First control") {
		t.Errorf("text summary missing expected content:\n%s", text)
	}

	resp, body = postJSON(t, srv, "/summarise", map[string]any{
		"catalog": json.RawMessage(cat),
		"format":  "json",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("json: status = %d, body: %s", resp.StatusCode, body)
	}
	var rows []map[string]any
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatalf("json output not an array: %v\n%s", err, body)
	}
	if len(rows) != 1 || rows[0]["id"] != "ctl-1" {
		t.Errorf("json rows = %+v, want one row for ctl-1", rows)
	}

	// controls form: a flat control array works the same way.
	resp, body = postJSON(t, srv, "/summarise", map[string]any{
		"controls": json.RawMessage(`[{"id":"ctl-2","title":"Second","parts":[{"id":"p1","name":"statement","prose":"s"}]}]`),
	})
	if resp.StatusCode != 200 || !strings.Contains(string(body), "ctl-2") {
		t.Errorf("controls form: status = %d, body: %s", resp.StatusCode, body)
	}
}

// TestServeReportPDFDegrades: a /report pdf request on a machine without a
// PDF engine (pandoc/libreoffice) must fail as a clean 4xx with a
// diagnostic, never a 500 — the H4 "render pre-flight" contract: the
// wizard's Render button gets an actionable error, not a crash.
func TestServeReportPDFDegrades(t *testing.T) {
	ar, err := os.ReadFile(filepath.Join("..", "..", "demo", "docs", "meridian.assessment-results.oscal.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/report", map[string]any{
		"ar":     json.RawMessage(ar),
		"client": "Example Client",
		"brand":  "standard",
		"format": "pdf",
	})
	if resp.StatusCode == http.StatusInternalServerError {
		t.Fatalf("pdf with no engine must not 500: status = %d, body: %s", resp.StatusCode, body)
	}
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status = %d, body: %s", resp.StatusCode, body)
	}
	if resp.StatusCode == http.StatusBadRequest {
		// The body should say *why* (engine/renderer missing) — actionable.
		text := string(body)
		if !strings.Contains(strings.ToLower(text), "engine") && !strings.Contains(strings.ToLower(text), "pandoc") &&
			!strings.Contains(strings.ToLower(text), "libreoffice") && !strings.Contains(strings.ToLower(text), "soffice") &&
			!strings.Contains(strings.ToLower(text), "doctor") {
			t.Errorf("pdf failure should name the missing engine, got: %s", text)
		}
	}
}

// TestServeDemoRoute: POST /demo runs the guided run-demo.sh tour and streams
// its transcript. The route must (a) exist (not 404), (b) reject GETs with 405,
// and (c) either return the demo transcript (200) or a clean, bounded error
// when the demo script is not resolvable from the working directory — never a
// hang and never a 500. The six-hats recommendation was a one-click guided
// demo; this is its server half.
func TestServeDemoRoute(t *testing.T) {
	srv := newServer(t)
	// Wrong method -> 405 (route registered under POST only).
	resp, _ := http.Get(srv.URL + "/demo")
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /demo = %d, want 405", resp.StatusCode)
	}

	resp, body := postJSON(t, srv, "/demo", map[string]any{})
	switch {
	case resp.StatusCode == http.StatusInternalServerError:
		t.Fatalf("demo must never 500: status=%d body=%s", resp.StatusCode, body)
	case resp.StatusCode == http.StatusOK:
		text := string(body)
		if !strings.Contains(text, "OSCAL-cli") && !strings.Contains(text, "Meridian") &&
			!strings.Contains(strings.ToLower(text), "demo") {
			t.Errorf("demo transcript looked wrong: %.200s", text)
		}
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusBadRequest:
		if !strings.Contains(strings.ToLower(string(body)), "demo") {
			t.Errorf("demo-not-resolvable error should say so: %s", body)
		}
	default:
		t.Fatalf("unexpected status = %d, body: %s", resp.StatusCode, body)
	}
}
