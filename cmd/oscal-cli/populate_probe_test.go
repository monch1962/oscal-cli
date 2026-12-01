package main_test

import (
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
	// The auditor's recorded values must land in the right OSCAL fields.
	for _, want := range []string{
		`"control-id": "ism-0009"`, `"evidence": "S3 audit log"`,
		`"control-id": "ism-0043"`, `"assessor-status": "Satisfied"`,
		`"evidence": "Evidence review 2026-12"`,
	} {
		if !strings.Contains(so, want) {
			t.Errorf("populated AR missing %q:\n%s", want, so)
		}
	}
	// ism-0009 has a blank status: that key must be ABSENT (nothing asserted).
	if strings.Contains(so, `"assessor-status": ""`) {
		t.Errorf("blank assessor-status must not be emitted:\n%s", so)
	}
}
