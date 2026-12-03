package render_test

import (
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/componentdef"
	"github.com/monch1962/oscal-cli/internal/render"
)

func TestAssessorXLSXBuildsReadableWorkbook(t *testing.T) {
	reqs := []componentdef.ControlReq{
		{Domain: "Seccomp", ControlID: "cis-4.2.14", SourceID: "4.2.14",
			Source: "CIS Kubernetes Benchmark v2.0", Description: "Ensure seccomp-default is true"},
		{Domain: "Secrets", ControlID: "cis-5.4.1", SourceID: "5.4.1",
			Source: "CIS Kubernetes Benchmark v2.0", Description: "Prefer Secrets as files"},
	}
	bs, err := render.AssessorXLSX(reqs)
	if err != nil {
		t.Fatalf("AssessorXLSX error: %v", err)
	}
	if len(bs) == 0 {
		t.Fatal("AssessorXLSX returned empty bytes")
	}

	grid, _ := sheetOf(t, bs, "Assessor Scaffold")
	// grid[0] is the header row; grid[1] and [2] are the two data rows.
	header := strings.Join(grid[0], ",")
	if !strings.Contains(header, "domain") ||
		!strings.Contains(header, "control_id") ||
		!strings.Contains(header, "source_id") ||
		!strings.Contains(header, "assessor_finding") {
		t.Fatalf("expected core headers, got %q", header)
	}
	if len(grid) < 3 {
		t.Fatalf("expected header + 2 data rows, got %d rows", len(grid))
	}
	row1 := strings.Join(grid[1], "|")
	if !strings.Contains(row1, "Seccomp") || !strings.Contains(row1, "cis-4.2.14") {
		t.Errorf("expected Seccomp row to survive, got %q", row1)
	}
	if !strings.Contains(row1, "CIS Kubernetes Benchmark v2.0") {
		t.Errorf("expected source provenance in row, got %q", row1)
	}
}

func TestAssessorXLSXEmptyRowsStillValid(t *testing.T) {
	bs, err := render.AssessorXLSX([]componentdef.ControlReq{})
	if err != nil {
		t.Fatalf("AssessorXLSX on empty: %v", err)
	}
	if len(bs) == 0 {
		t.Fatal("empty input should still produce a workbook (headers + instructions)")
	}
	grid, _ := sheetOf(t, bs, "Assessor Scaffold")
	if len(grid) < 1 {
		t.Fatalf("empty input should still carry the header row")
	}
}
