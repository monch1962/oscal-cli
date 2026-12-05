package remediate

import (
	"encoding/json"
	"github.com/xuri/excelize/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/poam"
)

const stamp = "2026-12-05T09:00:00Z"

func basePOAM(t *testing.T) []byte {
	t.Helper()
	doc, err := poam.Build(poam.Options{
		SystemID:     "meridian",
		LastModified: "1970-01-01T00:00:00Z",
		Items: []poam.Item{
			{ControlID: "ism-0009", AssessorStatus: "Not Satisfied", Finding: "rotation is manual", Due: "2026-01-31"},
			{ControlID: "ism-0043", AssessorStatus: "Not Satisfied", Finding: "reporting timings unclear"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

type parsed struct {
	Plan struct {
		Risks []struct {
			UUID         string `json:"uuid"`
			Status       string `json:"status"`
			Remediations []struct {
				Lifecycle string `json:"lifecycle"`
			} `json:"remediations"`
			RiskLog struct {
				Entries []struct {
					UUID         string                         `json:"uuid"`
					Description  string                         `json:"description"`
					Start        string                         `json:"start"`
					End          string                         `json:"end"`
					StatusChange string                         `json:"status-change"`
					Props        []struct{ Name, Value string } `json:"props"`
				} `json:"entries"`
			} `json:"risk-log"`
		} `json:"risks"`
	} `json:"plan-of-action-and-milestones"`
}

func parse(t *testing.T, data []byte) parsed {
	t.Helper()
	var p parsed
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, data)
	}
	return p
}

// A response advances a risk and appends a log entry; closing one records the
// date, the evidence and a completed remediation.
func TestMergeAdvancesAndCloses(t *testing.T) {
	doc, res, err := Merge(Options{
		POAM:  basePOAM(t),
		Stamp: stamp,
		By:    "alice",
		Rows: []Row{
			{ControlID: "ism-0009", Status: "closed", CompletedOn: "2026-03-01",
				Evidence: "board-minute-2026-03", Note: "Rotation automated"},
			{ControlID: "ism-0043", Status: "investigating", Note: "Owner identified"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Closed) != 1 || len(res.Advanced) != 1 || res.Unchanged != nil {
		t.Errorf("result = %+v", res)
	}
	p := parse(t, doc)
	if len(p.Plan.Risks) != 2 {
		t.Fatalf("risks = %d", len(p.Plan.Risks))
	}
	closed, investigating := p.Plan.Risks[0], p.Plan.Risks[1]
	if closed.Status != "closed" || len(closed.RiskLog.Entries) != 1 {
		t.Errorf("closed risk = %+v", closed)
	}
	e := closed.RiskLog.Entries[0]
	if e.StatusChange != "closed" || e.Description != "Rotation automated" {
		t.Errorf("entry = %+v", e)
	}
	var by string
	for _, p := range e.Props {
		if p.Name == "recorded-by" || p.Name == "au:recorded-by" {
			by = p.Value
		}
	}
	if by != "alice" {
		t.Errorf("recorded-by = %q, want alice (logged-by is a party reference, not a name)", by)
	}
	if e.Start != stamp || e.End == "" {
		t.Errorf("timing = %q..%q (closed entries end at the completion date)", e.Start, e.End)
	}
	if len(closed.Remediations) != 2 || closed.Remediations[1].Lifecycle != "completed" {
		t.Errorf("remediations = %+v", closed.Remediations)
	}
	if investigating.Status != "investigating" || len(investigating.RiskLog.Entries) != 1 {
		t.Errorf("investigating risk = %+v", investigating)
	}

	// Idempotent: the same workbook again changes nothing and the bytes match.
	again, res2, err := Merge(Options{POAM: doc, Stamp: "2026-12-06T09:00:00Z", By: "alice", Rows: []Row{
		{ControlID: "ism-0009", Status: "closed", CompletedOn: "2026-03-01",
			Evidence: "board-minute-2026-03", Note: "Rotation automated"},
		{ControlID: "ism-0043", Status: "investigating", Note: "Owner identified"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.Unchanged) != 2 || len(res2.Closed) != 0 || len(res2.Advanced) != 0 {
		t.Errorf("second merge = %+v", res2)
	}
	if string(again) != string(doc) {
		t.Error("re-running the same response changed the document")
	}
}

func TestClosedRequiresEvidenceAndDate(t *testing.T) {
	_, _, err := Merge(Options{POAM: basePOAM(t), Stamp: stamp, Rows: []Row{
		{ControlID: "ism-0009", Status: "closed"},
	}})
	if err == nil {
		t.Fatal("closed accepted with no date or evidence")
	}
	for _, want := range []string{"completed_on", "evidence"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %q: %v", want, err)
		}
	}
}

func TestReopenNeedsANoteAndClosedToOpenIsRefused(t *testing.T) {
	closedDoc, _, err := Merge(Options{POAM: basePOAM(t), Stamp: stamp, Rows: []Row{
		{ControlID: "ism-0009", Status: "closed", CompletedOn: "2026-03-01", Evidence: "e"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	_, res, err := Merge(Options{POAM: closedDoc, Stamp: stamp, Rows: []Row{
		{ControlID: "ism-0009", Status: "remediating"},
	}})
	if err == nil || !strings.Contains(err.Error(), "note") {
		t.Errorf("reopen without a note: err = %v", err)
	}
	if len(res.Reopened) != 0 {
		t.Errorf("a refused reopen was recorded: %+v", res)
	}
	if _, _, err := Merge(Options{POAM: closedDoc, Stamp: stamp, Rows: []Row{
		{ControlID: "ism-0009", Status: "open", Note: "back to the start"},
	}}); err == nil {
		t.Error("closed -> open was accepted")
	}
}

func TestUnknownControlIsAnError(t *testing.T) {
	_, _, err := Merge(Options{POAM: basePOAM(t), Stamp: stamp, Rows: []Row{
		{ControlID: "ism-9999", Status: "closed", CompletedOn: "2026-03-01", Evidence: "e"},
	}})
	if err == nil || !strings.Contains(err.Error(), "ism-9999") {
		t.Errorf("err = %v, want it to name the control", err)
	}
}

func TestUnknownStatusIsAnError(t *testing.T) {
	_, _, err := Merge(Options{POAM: basePOAM(t), Stamp: stamp, Rows: []Row{
		{ControlID: "ism-0009", Status: "mostly done"},
	}})
	if err == nil || !strings.Contains(err.Error(), "remediating") {
		t.Errorf("err = %v, want it to list the allowed statuses", err)
	}
}

// Merging into somebody else's POA&M is how a client's register gets rewritten.
func TestRefusesAPOAMThisToolDidNotProduce(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(basePOAM(t), &doc); err != nil {
		t.Fatal(err)
	}
	plan := doc["plan-of-action-and-milestones"].(map[string]any)
	meta := plan["metadata"].(map[string]any)
	meta["props"] = []any{}
	stripped, _ := json.Marshal(doc)
	if _, _, err := Merge(Options{POAM: stripped, Stamp: stamp, Rows: []Row{
		{ControlID: "ism-0009", Status: "investigating", Note: "x"},
	}}); err == nil {
		t.Fatal("Merge accepted a POA&M with no generator")
	}
}

func TestReadResponses(t *testing.T) {
	f := excelize.NewFile()
	sh := f.GetSheetName(0)
	headers := []string{"control_id", "remediation_status", "completed_on", "evidence", "note"}
	for i, h := range headers {
		c, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sh, c, h)
	}
	row := []string{"ism-0009", "closed", "2026-03-01", "board-minute", "Rotation automated"}
	for i, v := range row {
		c, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue(sh, c, v)
	}
	// A spacer row must not become a response.
	c, _ := excelize.CoordinatesToCellName(1, 3)
	f.SetCellValue(sh, c, "")
	path := filepath.Join(t.TempDir(), "responses.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ReadResponses(data, "responses.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d", len(rows))
	}
	r := rows[0]
	if r.ControlID != "ism-0009" || r.Status != "closed" || r.CompletedOn != "2026-03-01" ||
		r.Evidence != "board-minute" || r.Note != "Rotation automated" {
		t.Errorf("row = %+v", r)
	}
}

func TestReadResponsesNeedsTheHeader(t *testing.T) {
	f := excelize.NewFile()
	c, _ := excelize.CoordinatesToCellName(1, 1)
	f.SetCellValue(f.GetSheetName(0), c, "something else")
	path := filepath.Join(t.TempDir(), "x.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if _, err := ReadResponses(data, "x.xlsx"); err == nil {
		t.Fatal("ReadResponses accepted a sheet with no header")
	}
}

// A merge must not strip the rating: it is the client's own number and the
// reason they open the tracker.
func TestMergeKeepsTheRiskRating(t *testing.T) {
	base, err := poam.Build(poam.Options{
		SystemID: "meridian", LastModified: "1970-01-01T00:00:00Z",
		Items: []poam.Item{{
			ControlID: "ism-0009", AssessorStatus: "Not Satisfied", Finding: "manual rotation",
			Severity: "High", Owner: "alice",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := Merge(Options{POAM: base, Stamp: stamp, Rows: []Row{
		{ControlID: "ism-0009", Status: "investigating", Note: "owner engaged"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Plan struct {
			Risks []struct {
				Props []struct{ Name, Value string } `json:"props"`
			} `json:"risks"`
		} `json:"plan-of-action-and-milestones"`
	}
	if err := json.Unmarshal(out, &p); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, prop := range p.Plan.Risks[0].Props {
		got[prop.Name] = prop.Value
	}
	if got["severity"] != "High" || got["owner"] != "alice" || got["control-id"] != "ism-0009" {
		t.Errorf("merge dropped the risk props: %+v", got)
	}
}
