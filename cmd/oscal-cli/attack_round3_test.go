package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// ── R10: the /map policy is attacker-supplied Rego evaluated with every builtin ──
// POST /map compiles the request's "policy" field as Rego and evaluates it. With
// the default capability set that includes http.send: a policy can make the
// server issue outbound requests (SSRF) and put the response into a framework
// tag, which is rendered back to the caller — so the exfil is in the reply.
//
// CAPEC-664: Server-Side Request Forgery; CAPEC-19: data exfiltration via a
// policy language's network builtin.
func TestAttack_MapPolicyCannotMakeOutboundRequests(t *testing.T) {
	var hits int32
	const secret = "internal-only-credential-9f3a"
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, secret)
	}))
	defer internal.Close()

	policy := fmt.Sprintf(`package au.mapping
maps[body] {
    resp := http.send({"method": "get", "url": %q})
    body := resp.body
}
`, internal.URL+"/latest/meta-data/iam/security-credentials/")

	srv := newServer(t)
	resp, body := postJSON(t, srv, "/map", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"policy":   policy,
	})
	if n := atomic.LoadInt32(&hits); n != 0 {
		t.Fatalf("the mapping policy made %d outbound request(s) to %s — a request-supplied policy can reach any host the server can",
			n, internal.URL)
	}
	if strings.Contains(string(body), secret) {
		t.Fatalf("the internal response body was returned to the caller: %s", body)
	}
	if resp.StatusCode == http.StatusOK {
		t.Logf("policy evaluation returned 200 (allowed) with body: %s", body)
	}
}

// ── R11: opa.runtime() exposes the process environment to the policy ─────────
// If opa.runtime() is available, its "env" field is the server's whole
// environment — CONFLUENCE_TOKEN included — and a rule can return any of it as
// a framework tag.
//
// CAPEC-37: environment/credential disclosure through the policy runtime.
func TestAttack_MapPolicyCannotReadProcessEnvironment(t *testing.T) {
	t.Setenv("OSCAL_CLI_PROBE_SECRET", "env-probe-secret-7c21")
	policy := `package au.mapping
maps[val] {
    rt := opa.runtime()
    val := rt.env.OSCAL_CLI_PROBE_SECRET
}
`
	srv := newServer(t)
	_, body := postJSON(t, srv, "/map", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"policy":   policy,
	})
	if strings.Contains(string(body), "env-probe-secret-7c21") {
		t.Fatalf("the policy read an environment variable and returned it: %s", body)
	}
}

// ── R12: a policy can still do the thing it is for ───────────────────────────
// Mirror for the fix: the shipped policy language (no network, no runtime
// introspection) must keep working — the ordinary mapping policy, and the
// deterministic builtins it uses (split, trim_space, sprintf, regex, count).
func TestAttack_MapPolicyKeepsDeterministicBuiltins(t *testing.T) {
	policy := `package au.mapping
maps[tag] {
    id := input.control.id
    regex.match("^ism-", id)
    c := count(input.control.props)
    c >= 1
    trim_space(lower(" ISM ")) == "ism"
    tag := sprintf("mapped-%s", [split(id, "-")[0]])
}
`
	srv := newServer(t)
	resp, body := postJSON(t, srv, "/map", map[string]any{
		"controls": catalog(t, "testdata/controls-protected.json"),
		"policy":   policy,
	})
	if resp.StatusCode != 200 {
		t.Fatalf("a deterministic policy was refused: %d %s", resp.StatusCode, body)
	}
	var rows []struct {
		MappedFrameworks []string `json:"mapped_frameworks"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, body)
	}
	if len(rows) == 0 || len(rows[0].MappedFrameworks) == 0 || rows[0].MappedFrameworks[0] != "mapped-ism" {
		t.Fatalf("deterministic policy produced %v, want [mapped-ism]", rows)
	}
}

// ── R13: CSV exports carried spreadsheet formula triggers verbatim ───────────
// Control titles, statements and document names arrive from catalogues written
// by other people and are written straight into a CSV cell. A field beginning
// with =, +, -, @, TAB or CR is a formula to Excel/LibreOffice (DDE, HYPERLINK,
// external data): the assessor opens the matrix and the document runs.
//
// CAPEC-62 / CWE-1236: CSV formula injection into a spreadsheet the tool emits.
func TestAttack_CsvExportsNeutraliseFormulaTriggers(t *testing.T) {
	srv := newServer(t)
	danger := []string{
		`=HYPERLINK("http://evil.example/","click")`,
		"+1+1",
		"-1+1",
		"@SUM(1+1)",
		"\t=cmd|' /C calc'!A0",
	}
	controls := make([]map[string]any, 0, len(danger)+1)
	for i, d := range danger {
		controls = append(controls, map[string]any{"id": fmt.Sprintf("ism-%d", i+1), "title": d})
	}
	controls = append(controls, map[string]any{"id": "ism-99", "title": "Plain control title"})

	checkCells := func(what string, body []byte) {
		t.Helper()
		r := csv.NewReader(strings.NewReader(string(body)))
		recs, err := r.ReadAll()
		if err != nil {
			t.Fatalf("%s: response is not CSV: %v", what, err)
		}
		for _, rec := range recs {
			for _, cell := range rec {
				if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
					t.Errorf("%s: CSV cell %q starts with a spreadsheet formula trigger", what, cell)
				}
			}
		}
	}

	resp, body := postJSON(t, srv, "/map", map[string]any{
		"controls": controls,
		"policy":   "package au.mapping\nmaps[\"every\"] { true }\n",
		"format":   "csv",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("/map csv = %d: %s", resp.StatusCode, body)
	}
	checkCells("/map", body)
	if !strings.Contains(string(body), "Plain control title") {
		t.Errorf("/map csv lost an ordinary title: %s", body)
	}

	// The roll-up CSV's "system" column comes from the AR's system-id prop, so
	// a crafted assessment-results document is what puts the value there.
	poisoned := strings.Replace(
		string(catalog(t, "demo/docs/meridian.assessment-results.oscal.json")),
		`"value": "meridian"`, `"value": "=cmd|' /C calc'!A0"`, 1)
	resp, body = postJSON(t, srv, "/rollup", map[string]any{
		"ars":    []map[string]any{{"name": "meridian", "data": json.RawMessage(poisoned)}},
		"format": "csv",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("/rollup csv = %d: %s", resp.StatusCode, body)
	}
	checkCells("/rollup", body)
}
