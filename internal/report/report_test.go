package report

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/digest"
	"github.com/monch1962/oscal-cli/internal/rollup"
)

// arFixture is a minimal assessment-results with three controls in scope: one
// satisfied, one not, one the assessor never reached.
const arFixture = `{
  "assessment-results": {
    "uuid": "aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa",
    "metadata": {
      "title": "Assessment results", "last-modified": "1970-01-01T00:00:00Z",
      "version": "1", "oscal-version": "1.2.3",
      "props": [{"name": "system-id", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "meridian"}]
    },
    "import-ap": {"href": "./meridian.assessment-plan.json"},
    "results": [{
      "uuid": "bbbbbbbb-2222-4222-8222-bbbbbbbbbbbb",
      "title": "Assessment results",
      "description": "Recorded from the workbook.",
      "reviewed-controls": {"control-selections": [{"include-controls": [
        {"control-id": "ism-0001"}, {"control-id": "ism-0002"}, {"control-id": "ism-0003"}
      ]}]},
      "findings": [
        {"uuid": "cccccccc-3333-4333-8333-cccccccccccc",
         "title": "ism-0001 — Implement access control",
         "description": "Evidence reviewed.",
         "target": {"type": "objective-id", "target-id": "ism-0001",
                    "status": {"state": "satisfied"}}},
        {"uuid": "dddddddd-4444-4444-8444-dddddddddddd",
         "title": "ism-0002 — Patch applications",
         "description": "Not Satisfied",
         "props": [
           {"name": "implementation", "ns": "https://github.com/monch1962/oscal-cli/ns/au",
            "value": "Old builds remain deployed on two application servers."},
           {"name": "evidence", "ns": "https://github.com/monch1962/oscal-cli/ns/au",
            "value": "Patch register export"}
         ],
         "target": {"type": "objective-id", "target-id": "ism-0002",
                    "status": {"state": "not-satisfied", "remarks": "Assessor recorded Partially Satisfied."}}}
      ]
    }]
  }
}`

func buildFixture(t *testing.T) Model {
	t.Helper()
	m, err := Build(Options{
		AR:      []byte(arFixture),
		ARName:  "meridian.assessment-results.json",
		Client:  "Example Client Pty Ltd",
		Marking: "PROTECTED",
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// The body of the report is the exceptions plus a summary; the appendix carries
// the whole scope so the document can be read without the AR.
func TestModelIsExceptionsLedWithAFullAppendix(t *testing.T) {
	m := buildFixture(t)
	if got := m.Report.Summary; got.Scope != 3 || got.Satisfied != 1 || got.NotSatisfied != 1 || got.Undetermined != 1 {
		t.Errorf("summary = %+v, want scope 3 / satisfied 1 / not-satisfied 1 / undetermined 1", got)
	}
	if len(m.Report.Exceptions) != 1 {
		t.Fatalf("exceptions = %d, want 1", len(m.Report.Exceptions))
	}
	ex := m.Report.Exceptions[0]
	if ex.ControlID != "ism-0002" || ex.Status != "not-satisfied" {
		t.Errorf("exception = %+v", ex)
	}
	if !strings.Contains(ex.Remarks, "Partially Satisfied") {
		t.Errorf("exception lost the assessor's words: %q", ex.Remarks)
	}
	if !strings.Contains(ex.Text, "Old builds remain deployed") {
		t.Errorf("exception lost the assessor's note: %q", ex.Text)
	}
	if len(ex.Evidence) != 1 || ex.Evidence[0] != "Patch register export" {
		t.Errorf("exception evidence = %v", ex.Evidence)
	}
	if len(m.Report.Appendix) != 3 {
		t.Fatalf("appendix = %d entries, want the full scope (3)", len(m.Report.Appendix))
	}
	for i, id := range []string{"ism-0001", "ism-0002", "ism-0003"} {
		if m.Report.Appendix[i].ControlID != id {
			t.Errorf("appendix[%d] = %q, want %q (control-id order)", i, m.Report.Appendix[i].ControlID, id)
		}
		if m.Report.Appendix[i].Status == "" {
			t.Errorf("appendix[%d] (%s) has no status", i, id)
		}
	}
	if m.Report.Client != "Example Client Pty Ltd" || m.Report.Marking != "PROTECTED" {
		t.Errorf("client/marking not carried: %+v", m.Report)
	}
}

// The report's counts must be the portfolio view's counts. Two classifications
// of the same document is how a summary and a rollup start to disagree.
func TestSummaryAgreesWithRollup(t *testing.T) {
	m := buildFixture(t)
	rows, err := rollup.Summarize([]rollup.Document{{Name: "ar", Data: []byte(arFixture)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d", len(rows))
	}
	r := rows[0]
	if m.Report.Summary.Scope != r.Scope || m.Report.Summary.Satisfied != r.Satisfied ||
		m.Report.Summary.NotSatisfied != r.NotSatisfied || m.Report.Summary.Undetermined != r.Undetermined {
		t.Errorf("report summary %+v disagrees with rollup %+v", m.Report.Summary, r)
	}
}

func TestModelIsDeterministicAndRecordsItsInputs(t *testing.T) {
	a, _ := json.Marshal(buildFixture(t))
	b, _ := json.Marshal(buildFixture(t))
	if string(a) != string(b) {
		t.Error("two builds of the same document differ")
	}
	m := buildFixture(t)
	if len(m.Report.Provenance.Inputs) != 1 {
		t.Fatalf("inputs = %d, want 1", len(m.Report.Provenance.Inputs))
	}
	in := m.Report.Provenance.Inputs[0]
	if in.Label != "assessment-results" || in.SHA256 != digest.Bytes([]byte(arFixture)) {
		t.Errorf("input record = %+v", in)
	}
	if m.Report.Provenance.Generator == "" {
		t.Error("no generator recorded")
	}
}

// The model carries what the assessor recorded. An opinion does not enter here —
// templates render claims, and an assertion in the data is a claim the tool has
// no evidence for.
func TestModelCarriesNoAssertionVocabulary(t *testing.T) {
	raw, err := json.Marshal(buildFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(raw), buildFixture(t).Report.Notice, "", 1)
	if m := regexp.MustCompile(`(?i)compliant|certif`).FindString(body); m != "" {
		t.Errorf("report body asserts %q; assertions belong to the assessor, not the tool", m)
	}
}

func TestBuildRejectsSomethingThatIsNotAssessmentResults(t *testing.T) {
	if _, err := Build(Options{AR: []byte(`{"catalog":{}}`), ARName: "x.json"}); err == nil {
		t.Fatal("Build accepted a catalogue as assessment results")
	}
	if _, err := Build(Options{AR: []byte(`not json`), ARName: "x.json"}); err == nil {
		t.Fatal("Build accepted non-JSON")
	}
}

func TestAPOAMIsRecordedAsAnInput(t *testing.T) {
	poam := []byte(`{"plan-of-action-and-milestones":{"uuid":"x"}}`)
	m, err := Build(Options{AR: []byte(arFixture), ARName: "ar", POAM: poam})
	if err != nil {
		t.Fatal(err)
	}
	in := m.Report.Provenance.Inputs
	if len(in) != 2 || in[1].Label != "plan-of-action-and-milestones" || in[1].SHA256 != digest.Bytes(poam) {
		t.Errorf("inputs = %+v", in)
	}
}

// A risk rating and a remediation owner are facts the AR carries as props; the
// model shows them so the report can be the client's register, not a copy of it.
func TestModelCarriesSeverityAndRemediation(t *testing.T) {
	ar := strings.Replace(arFixture,
		`"props": [`+"\n"+`           {"name": "implementation"`,
		`"props": [
           {"name": "severity", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "high"},
           {"name": "owner", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "alice"},
           {"name": "due", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "2026-01-31"},
           {"name": "implementation"`, 1)
	m, err := Build(Options{AR: []byte(ar), ARName: "ar.json"})
	if err != nil {
		t.Fatal(err)
	}
	ex := m.Report.Exceptions[0]
	if ex.Severity != "high" || ex.Owner != "alice" || ex.Due != "2026-01-31" {
		t.Errorf("exception = %+v", ex)
	}
}
