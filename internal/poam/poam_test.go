package poam

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A remediation item has to carry the three things an authorising officer acts
// on: which control, who owns it, and when it is due — plus enough provenance to
// find it in the assessment that raised it.
func TestBuildEmitsOneItemPerRemediation(t *testing.T) {
	opts := Options{
		SystemID:              "meridian",
		Title:                 "Plan of action and milestones",
		Version:               "1",
		AssessmentResultsUUID: "11111111-1111-4111-8111-111111111111",
		Items: []Item{{
			ControlID:      "ism-0043",
			ControlTitle:   "Incident response plan is exercised",
			AssessorStatus: "Not Satisfied",
			Finding:        "Incident response plan exercised; gap on cloud provider reporting timings.",
			Evidence:       "Exercise report, plan v3",
			Owner:          "jane.doe",
			Due:            "2027-03-31",
		}},
	}

	out, err := Build(opts)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var doc struct {
		Plan struct {
			UUID     string `json:"uuid"`
			Metadata struct {
				Title        string `json:"title"`
				OscalVersion string `json:"oscal-version"`
				Props        []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"props"`
			} `json:"metadata"`
			SystemID struct {
				ID string `json:"id"`
			} `json:"system-id"`
			PoamItems []struct {
				UUID        string `json:"uuid"`
				Title       string `json:"title"`
				Description string `json:"description"`
				Props       []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"props"`
			} `json:"poam-items"`
		} `json:"plan-of-action-and-milestones"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("emitted document is not JSON: %v\n%s", err, out)
	}

	p := doc.Plan
	if p.UUID == "" {
		t.Error("document uuid is empty")
	}
	if doc.Plan.SystemID.ID != "meridian" {
		t.Errorf("system-id = %q, want meridian", doc.Plan.SystemID.ID)
	}
	if p.Metadata.OscalVersion == "" {
		t.Error("metadata.oscal-version is empty")
	}
	var generator string
	for _, prop := range p.Metadata.Props {
		if prop.Name == "generator" {
			generator = prop.Value
		}
	}
	if generator == "" {
		t.Error("metadata has no generator prop")
	}

	if len(p.PoamItems) != 1 {
		t.Fatalf("poam-items len = %d, want 1", len(p.PoamItems))
	}
	item := p.PoamItems[0]
	if item.UUID == "" {
		t.Error("poam-item uuid is empty")
	}
	if item.Title != "Remediate ism-0043" {
		t.Errorf("title = %q, want %q", item.Title, "Remediate ism-0043")
	}
	if item.Description == "" {
		t.Error("poam-item description is empty: the assessor's finding must not be lost")
	}
	props := map[string]string{}
	for _, prop := range item.Props {
		props[prop.Name] = prop.Value
	}
	for name, want := range map[string]string{
		"control-id":              "ism-0043",
		"assessor-status":         "Not Satisfied",
		"owner":                   "jane.doe",
		"due":                     "2027-03-31",
		"evidence":                "Exercise report, plan v3",
		"assessment-results-uuid": "11111111-1111-4111-8111-111111111111",
	} {
		if props[name] != want {
			t.Errorf("prop %s = %q, want %q", name, props[name], want)
		}
	}
}

// Same input, same bytes: a plan of action is a document a pipeline diffs.
func TestBuildIsDeterministic(t *testing.T) {
	opts := Options{
		SystemID: "meridian", Title: "t", Version: "1",
		Items: []Item{{ControlID: "ism-0009", Finding: "x", Owner: "a", Due: "2027-01-01"}},
	}
	a, err := Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("two builds of the same input differ")
	}
}

// An item with neither owner nor due is still recorded: the finding exists, and
// inventing an owner would be worse than showing the gap.
func TestBuildKeepsAnUnownedItem(t *testing.T) {
	out, err := Build(Options{
		SystemID: "meridian", Title: "t", Version: "1",
		Items: []Item{{ControlID: "ism-0009", Finding: "x"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	items := doc["plan-of-action-and-milestones"].(map[string]any)["poam-items"].([]any)
	if len(items) != 1 {
		t.Fatalf("poam-items len = %d, want 1", len(items))
	}
	props := items[0].(map[string]any)["props"].([]any)
	for _, p := range props {
		if p.(map[string]any)["name"] == "owner" {
			t.Error("an item with no owner emitted an owner prop")
		}
	}
}

// A POA&M that only lists items is a to-do list. The model carries risks with a
// status, a deadline and a remediation, so the document says how bad each one is
// and when it must be resolved — and the item points at its risk.
func TestBuildEmitsRisksAndLinksThem(t *testing.T) {
	items := []Item{
		{ControlID: "ism-0009", ControlTitle: "Crypto", AssessorStatus: "Not Satisfied",
			Finding: "Key rotation is manual.", Owner: "alice", Due: "2026-01-31"},
		{ControlID: "ism-0043", AssessorStatus: "Not Satisfied",
			Finding: "Reporting timings unclear.", Due: "next quarter"},
	}
	data, err := Build(Options{SystemID: "meridian", LastModified: "1970-01-01T00:00:00Z", Items: items})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Plan struct {
			SystemID struct {
				ID string `json:"id"`
			} `json:"system-id"`
			Risks []struct {
				UUID         string `json:"uuid"`
				Title        string `json:"title"`
				Statement    string `json:"statement"`
				Status       string `json:"status"`
				Deadline     string `json:"deadline"`
				Remediations []struct {
					UUID      string `json:"uuid"`
					Lifecycle string `json:"lifecycle"`
					Title     string `json:"title"`
				} `json:"remediations"`
			} `json:"risks"`
			PoamItems []struct {
				UUID         string `json:"uuid"`
				RelatedRisks []struct {
					RiskUUID string `json:"risk-uuid"`
				} `json:"related-risks"`
			} `json:"poam-items"`
		} `json:"plan-of-action-and-milestones"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Plan.Risks) != 2 {
		t.Fatalf("risks = %d, want 2", len(doc.Plan.Risks))
	}
	r := doc.Plan.Risks[0]
	if doc.Plan.SystemID.ID != "meridian" {
		t.Errorf("system-id = %+v, want an object carrying the id", doc.Plan.SystemID)
	}
	if r.Status != "open" || r.Title == "" || r.Statement == "" || r.Deadline != "2026-01-31T00:00:00Z" {
		t.Errorf("risk = %+v", r)
	}
	if len(r.Remediations) != 1 || r.Remediations[0].Lifecycle != "planned" || r.Remediations[0].UUID == "" {
		t.Errorf("remediation = %+v", r.Remediations)
	}
	if doc.Plan.Risks[1].Deadline != "" {
		t.Errorf("non-ISO due produced a deadline: %q", doc.Plan.Risks[1].Deadline)
	}
	if len(doc.Plan.PoamItems) != 2 || len(doc.Plan.PoamItems[0].RelatedRisks) != 1 ||
		doc.Plan.PoamItems[0].RelatedRisks[0].RiskUUID != r.UUID {
		t.Errorf("item does not point at its risk: %+v", doc.Plan.PoamItems)
	}

	again, err := Build(Options{SystemID: "meridian", LastModified: "1970-01-01T00:00:00Z", Items: items})
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(data) {
		t.Error("two builds of the same items differ")
	}
}

// The workbook's rating is the client's own risk number. The POA&M is the
// document the client works from, so dropping the rating there means the
// tracker cannot rank itself.
func TestRiskCarriesTheRatingTheAssessorRecorded(t *testing.T) {
	doc, err := Build(Options{
		SystemID: "meridian", LastModified: "1970-01-01T00:00:00Z",
		Items: []Item{{
			ControlID: "ism-0043", AssessorStatus: "Not Satisfied", Finding: "timings unclear",
			Severity: "High", Likelihood: "Likely", Impact: "Major",
		}},
	})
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
	if err := json.Unmarshal(doc, &p); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, prop := range p.Plan.Risks[0].Props {
		got[prop.Name] = prop.Value
	}
	for name, want := range map[string]string{"severity": "High", "likelihood": "Likely", "impact": "Major"} {
		if got[name] != want {
			t.Errorf("risk prop %q = %q, want %q", name, got[name], want)
		}
	}
}

func TestEmptyRatingIsOmittedNotInvented(t *testing.T) {
	doc, err := Build(Options{
		SystemID: "meridian", LastModified: "1970-01-01T00:00:00Z",
		Items: []Item{{ControlID: "ism-0009", AssessorStatus: "Not Satisfied", Finding: "manual rotation"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"severity", "likelihood", "impact"} {
		if strings.Contains(string(doc), `"name": "`+name+`"`) {
			t.Errorf("a risk with no %s recorded still emitted a %s prop", name, name)
		}
	}
}

func TestOverdueRanksRisksByDaysLate(t *testing.T) {
	doc, err := Build(Options{
		SystemID: "meridian", LastModified: "1970-01-01T00:00:00Z",
		Items: []Item{
			{ControlID: "ism-0009", AssessorStatus: "Not Satisfied", Due: "2026-01-31", Owner: "alice", Severity: "High"},
			{ControlID: "ism-0043", AssessorStatus: "Not Satisfied", Due: "2026-03-15", Owner: "bob"},
			{ControlID: "ism-1405", AssessorStatus: "Not Satisfied", Due: "2027-01-01"},
			{ControlID: "ism-2001", AssessorStatus: "Not Satisfied", Due: "2025-12-01"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	asOf := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	got, err := Overdue(doc, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("overdue = %d, want 3 (the future one is not late): %+v", len(got), got)
	}
	if got[0].ControlID != "ism-2001" || got[1].ControlID != "ism-0009" || got[2].ControlID != "ism-0043" {
		t.Errorf("order = %s, %s, %s; want most late first", got[0].ControlID, got[1].ControlID, got[2].ControlID)
	}
	if got[1].DaysLate != 60 {
		t.Errorf("ism-0009 days late = %d, want 60", got[1].DaysLate)
	}
	if got[1].Owner != "alice" || got[1].Severity != "High" {
		t.Errorf("owner/severity lost: %+v", got[1])
	}
}
