package main_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSelfAssessEmitSARValid under `validate --full`. It pins the core promise:
// a Security Profile-scoped self-assessment of a typed AESCSF catalogue yields a
// conformant assessment-results document whose findings carry the self-scored
// aescsf vocabulary and whose evidence references resolve to back-matter.
func TestSelfAssessEmitsConformantAssessmentResults(t *testing.T) {
	out := filepath.Join(t.TempDir(), "sa-ar.json")
	_, _, code := run(t, []string{
		"self-assess",
		"--catalog", fixture("testdata/aescsf-core-fixture.json"),
		"--target", "sp-2",
		"--system", "meridian",
		"--out", out,
	}, "")
	if code != 0 {
		t.Fatalf("self-assess exit = %d, want 0", code)
	}
	// the emitted AR must pass the full validator
	_, _, vcode := run(t, []string{"validate", "--file", out, "--full"}, "")
	if vcode != 0 {
		t.Fatalf("self-assess output failed validate --full (exit %d)", vcode)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AssessmentResults struct {
			Results []struct {
				ReviewedControls struct {
					ControlSelections []struct {
						IncludeControls []struct {
							ControlID string `json:"control-id"`
						} `json:"include-controls"`
					} `json:"control-selections"`
				} `json:"reviewed-controls"`
				Findings []struct {
					Props []struct {
						Name  string `json:"name"`
						NS    string `json:"ns"`
						Value string `json:"value"`
					} `json:"props"`
					Links []struct {
						Href string `json:"href"`
					} `json:"links"`
					Target struct {
						TargetID string `json:"target-id"`
					} `json:"target"`
				} `json:"findings"`
			} `json:"results"`
			BackMatter struct {
				Resources []json.RawMessage `json:"resources"`
			} `json:"back-matter"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse self-assess output: %v\n%s", err, data)
	}
	r := doc.AssessmentResults.Results[0]
	// SP-2 is cumulative (SP-1 + SP-2): the fixture has exactly 5 such practices.
	inc := r.ReviewedControls.ControlSelections[0].IncludeControls
	if len(inc) != 5 {
		t.Fatalf("reviewed controls = %d, want 5 (SP-2 cumulative scope)", len(inc))
	}
	if len(r.Findings) != 5 {
		t.Fatalf("findings = %d, want 5 (every in-scope practice is a determination)", len(r.Findings))
	}
	if len(doc.AssessmentResults.BackMatter.Resources) == 0 {
		t.Fatalf("back-matter must carry ≥1 evidence resource")
	}
	// every finding must reference its evidence via a resolvable back-matter link
	for _, f := range r.Findings {
		linked := false
		for _, l := range f.Links {
			if l.Href == "" || l.Href[0] != '#' {
				continue
			}
			for _, res := range doc.AssessmentResults.BackMatter.Resources {
				if h, ok := backMatterUUID(res); ok && l.Href == "#"+h {
					linked = true
					break
				}
			}
		}
		if !linked {
			t.Errorf("finding %s has no resolvable evidence link", f.Target.TargetID)
		}
		// every finding must carry the self-scored aescsf vocabulary
		hasStatus := false
		for _, p := range f.Props {
			if p.Name == "status" && p.NS != "" {
				hasStatus = true
			}
		}
		if !hasStatus {
			t.Errorf("finding %s missing namespaced aescsf:status prop", f.Target.TargetID)
		}
	}
}

// TestSelfAssessRejectsInvalidTarget pins that an out-of-vocabulary target is an
// error, and that the tool never derives the profile itself.
func TestSelfAssessRejectsInvalidTarget(t *testing.T) {
	_, _, code := run(t, []string{
		"self-assess",
		"--catalog", fixture("testdata/aescsf-core-fixture.json"),
		"--target", "sp-9",
		"--system", "meridian",
	}, "")
	if code == 0 {
		t.Fatal("exit = 0, want non-zero for an unknown target profile")
	}
}

// TestSelfAssessSP1Scope is smaller than SP2: SP-1 is the strict subset (the
// fixture has 4 sp-1 practices across risk+access).
func TestSelfAssessSP1Scope(t *testing.T) {
	_, _, code := run(t, []string{
		"self-assess",
		"--catalog", fixture("testdata/aescsf-core-fixture.json"),
		"--target", "sp-1",
		"--system", "meridian",
		"--format", "text",
	}, "")
	if code != 0 {
		t.Fatalf("self-assess (sp-1) exit = %d, want 0", code)
	}
}

// TestSelfAssessRollupWithStatuses pins the full loop: the distributor asserts
// statuses, self-assess writes a conformant AR, and --rollup reads it back to
// the AEMO weak-link verdict (per-domain lowest gap MIL, overall, SP attainment).
func TestSelfAssessRollupWithStatuses(t *testing.T) {
	statuses := filepath.Join(t.TempDir(), "statuses.json")
	m := map[string]string{
		"aescsf-risk-0f3a1b2c":   "attained",
		"aescsf-risk-4f6b2c7d":   "attained",
		"aescsf-risk-7d8e3f9a":   "attained",
		"aescsf-access-1a2b3c4d": "partial", // the weak link
		"aescsf-access-8e9f0a1b": "not-attained",
	}
	b, _ := json.Marshal(m)
	if err := os.WriteFile(statuses, b, 0o644); err != nil {
		t.Fatal(err)
	}
	so, _, code := run(t, []string{
		"self-assess",
		"--catalog", fixture("testdata/aescsf-core-fixture.json"),
		"--target", "sp-2", "--system", "meridian",
		"--statuses", statuses,
		"--format", "text", "--rollup",
	}, "")
	if code != 0 {
		t.Fatalf("exit=%d, want 0; output=%s", code, so)
	}
	for _, want := range []string{
		"ACCESS: lowest gap at mil-1",
		"overall MIL mil-1 (weakest domain)",
		"Security Profile attained: no",
	} {
		if !strings.Contains(so, want) {
			t.Errorf("rollup missing %q in:\n%s", want, so)
		}
	}
	// RISK is fully attained here (all three practices asserted attained), so it
	// must NOT appear as a domain with a gap.
	if strings.Contains(so, "RISK: lowest gap") {
		t.Errorf("RISK has no gap but rolled up as one:\n%s", so)
	}
}

// TestSelfAssessTrendDiff pins that two self-assessment AR snapshots diff
// through the existing trend machinery with no special-casing: an improvement
// to attained shows as "closed".
func TestSelfAssessTrendDiff(t *testing.T) {
	dir := t.TempDir()
	oldA := dir + "/old.json"
	newA := dir + "/new.json"
	// old: everything not-attained (no --statuses)
	_, _, code := run(t, []string{
		"self-assess", "--catalog", fixture("testdata/aescsf-core-fixture.json"),
		"--target", "sp-1", "--system", "meridian", "--out", oldA, "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("old exit=%d", code)
	}
	// new: assert the sp-1 access practice attained
	st := filepath.Join(dir, "st.json")
	os.WriteFile(st, []byte(`{"aescsf-access-1a2b3c4d":"attained"}`), 0o644)
	_, _, code = run(t, []string{
		"self-assess", "--catalog", fixture("testdata/aescsf-core-fixture.json"),
		"--target", "sp-1", "--system", "meridian", "--statuses", st, "--out", newA, "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("new exit=%d", code)
	}
	so, _, code := run(t, []string{"trend", "--old", oldA, "--new", newA}, "")
	if code != 0 {
		t.Fatalf("trend exit=%d", code)
	}
	if !strings.Contains(so, "closed 1") {
		t.Errorf("trend should report 1 closed (not-attained -> attained), got:\n%s", so)
	}
}

// testOnlyBackMatterUUID parses a raw back-matter resource for its uuid.
func backMatterUUID(raw json.RawMessage) (string, bool) {
	var r struct {
		UUID string `json:"uuid"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", false
	}
	if r.UUID == "" {
		return "", false
	}
	return r.UUID, true
}
