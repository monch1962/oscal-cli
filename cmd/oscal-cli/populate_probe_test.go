package main_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/render"
)

// TestFindingsPopulatedRoundTrip writes a populated IRAP scaffold via the
// production writer, then ingests it back with the findings verb, asserting
// the auditor's recorded values land in the correct OSCAL fields. The ism-0009
// row exercises the sparse-row hazard (a blank implementation cell next to a
// populated evidence cell), and its blank status must stay absent (honesty:
// nothing fabricated).
func TestFindingsPopulatedRoundTrip(t *testing.T) {
	rows := []render.IRAPRow{
		{
			ControlID:       "ism-0009",
			Label:           "ISM-0009",
			Title:           "Audit logs",
			Statement:       "Audit logs are maintained and protected.",
			Applicability:   []string{"all systems"},
			EssentialEight:  []string{"AC"},
			Implementation:  "", // left blank (sparse-row hazard in play)
			Evidence:        "S3 audit log",
			AssessorFinding: "",
		},
		{
			ControlID:       "ism-0043",
			Label:           "ISM-0043",
			Title:           "Access to system",
			Statement:       "Access is restricted.",
			Applicability:   []string{"all systems"},
			EssentialEight:  []string{"PS"},
			Implementation:  "Automated access control",
			Evidence:        "Evidence review 2026-12",
			AssessorFinding: "Satisfied", // a recorded status
		},
	}
	data, err := render.IRAPXLSX(rows)
	if err != nil {
		t.Fatal(err)
	}
	wb := filepath.Join(t.TempDir(), "populated.xlsx")
	if err := os.WriteFile(wb, data, 0o644); err != nil {
		t.Fatal(err)
	}
	so, se, code := run(t, []string{
		"findings", "--catalog", fixture("testdata/ism-catalog-irap.json"),
		"--system", "core-banking", "--input", wb, "--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("findings exit = %d, want 0: %s", code, se)
	}
	// The auditor's recorded values must land in the OSCAL finding shape: the
	// control becomes a target, and their prose rides as props.
	var doc struct {
		AssessmentResults struct {
			Results []struct {
				Findings []struct {
					Target struct {
						Type     string `json:"type"`
						TargetID string `json:"target-id"`
						Status   struct {
							State string `json:"state"`
						} `json:"status"`
					} `json:"target"`
					Props []struct {
						Name  string `json:"name"`
						Value string `json:"value"`
					} `json:"props"`
				} `json:"findings"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("populated AR is not valid JSON: %v\n%s", err, so)
	}
	findings := doc.AssessmentResults.Results[0].Findings
	// One populated row recorded a determination (ism-0043); the other carries
	// evidence but a blank status, and OSCAL has no "not assessed" finding — so
	// it stays in scope without becoming a determination, and the result remarks
	// say so. Dropping it is the honest option: inventing a state would assert
	// something the assessor did not.
	if len(findings) != 1 {
		t.Fatalf("findings = %d, want 1 (only the row with a recorded determination)", len(findings))
	}
	byControl := map[string]map[string]string{}
	for _, f := range findings {
		props := map[string]string{}
		for _, p := range f.Props {
			props[p.Name] = p.Value
		}
		if f.Target.Type != "objective-id" || f.Target.Status.State == "" {
			t.Errorf("finding %s has no target type/status: %+v", f.Target.TargetID, f.Target)
		}
		byControl[f.Target.TargetID] = props
	}
	if _, ok := byControl["ism-0009"]; ok {
		t.Error("a row with no recorded determination produced a finding")
	}
	if got := byControl["ism-0043"]["assessor-status"]; got != "Satisfied" {
		t.Errorf("ism-0043 assessor-status = %q, want Satisfied", got)
	}
	if got := byControl["ism-0043"]["evidence"]; got != "Evidence review 2026-12" {
		t.Errorf("ism-0043 evidence = %q, want the recorded value", got)
	}
	// A blank cell records nothing, so no empty prop may be emitted.
	if strings.Contains(so, `"value": ""`) {
		t.Errorf("empty prop value emitted:\n%s", so)
	}
}
