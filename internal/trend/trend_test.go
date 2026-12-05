package trend

import (
	"strings"
	"testing"
)

func doc(findings ...string) []byte {
	return []byte(`{"assessment-results":{"uuid":"aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa",
"metadata":{"title":"AR","last-modified":"1970-01-01T00:00:00Z","version":"1","oscal-version":"1.2.3"},
"results":[{"uuid":"bbbbbbbb-2222-4222-8222-bbbbbbbbbbbb","title":"AR","description":"x",
"reviewed-controls":{"control-selections":[{"include-controls":[` + strings.Join(scopeOf(findings), ",") + `]}]},
"findings":[` + strings.Join(findings, ",") + `]}]}}`)
}

// scope lists every control the doc's findings mention, so a test document is
// self-consistent without repeating itself.
func scopeOf(findings []string) []string {
	var out []string
	for _, f := range findings {
		// the control id is the target-id of each finding literal
		for _, part := range strings.Split(f, `"target-id":"`) {
			if strings.HasPrefix(part, "ism-") {
				id := part[:strings.Index(part, `"`)]
				out = append(out, `{"control-id":"`+id+`"}`)
			}
		}
	}
	return out
}

func finding(id, state string, extra ...string) string {
	props := ""
	if len(extra) > 0 {
		props = `,"props":[` + strings.Join(extra, ",") + `]`
	}
	return `{"uuid":"cccccccc-3333-4333-8333-cccccccccccc","title":"` + id + `","description":"x"` + props +
		`,"target":{"type":"objective-id","target-id":"` + id + `","status":{"state":"` + state + `"}}}`
}

func prop(name, value string) string {
	return `{"name":"` + name + `","ns":"https://github.com/monch1962/oscal-cli/ns/au","value":"` + value + `"}`
}

// The four transitions that matter, plus scope entering and leaving.
func TestComparesTwoSnapshots(t *testing.T) {
	oldDoc := doc(
		finding("ism-1", "satisfied"),
		finding("ism-2", "not-satisfied"),
		finding("ism-3", "satisfied"),
		finding("ism-5", "not-satisfied", prop("severity", "high")),
	)
	newDoc := doc(
		finding("ism-1", "satisfied"),
		finding("ism-2", "satisfied"),
		finding("ism-4", "not-satisfied"),
		finding("ism-5", "not-satisfied", prop("severity", "high")),
	)
	r, err := Compare(oldDoc, newDoc)
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary.Closed != 1 || r.Summary.StillSatisfied != 1 || r.Summary.Dropped != 1 ||
		r.Summary.New != 1 || r.Summary.StillOpen != 1 || r.Summary.Reopened != 0 {
		t.Errorf("summary = %+v", r.Summary)
	}
	if len(r.Rows) != 5 {
		t.Fatalf("rows = %d, want 5 (union of both scopes)", len(r.Rows))
	}
	if r.Rows[0].ControlID != "ism-1" || r.Rows[0].Change != "still-satisfied" {
		t.Errorf("rows[0] = %+v", r.Rows[0])
	}
	for _, row := range r.Rows {
		if row.ControlID == "ism-5" {
			if row.Change != "still-open" || row.Severity != "high" {
				t.Errorf("still-open row = %+v (severity should survive)", row)
			}
		}
		if row.ControlID == "ism-3" && row.Change != "dropped" {
			t.Errorf("row = %+v, want dropped", row)
		}
		if row.ControlID == "ism-4" && row.Change != "new" {
			t.Errorf("row = %+v, want new", row)
		}
	}
}

func TestReopenedIsItsOwnTransition(t *testing.T) {
	oldDoc := doc(finding("ism-1", "satisfied"))
	newDoc := doc(finding("ism-1", "not-satisfied"))
	r, err := Compare(oldDoc, newDoc)
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary.Reopened != 1 || r.Rows[0].Change != "reopened" {
		t.Errorf("reopened = %d, row = %+v", r.Summary.Reopened, r.Rows[0])
	}
}

// Two findings for one control is a document defect: a trend cannot say which
// determination it is comparing.
func TestRejectsDuplicateDeterminations(t *testing.T) {
	bad := doc(finding("ism-1", "satisfied"), finding("ism-1", "not-satisfied"))
	if _, err := Compare(bad, doc(finding("ism-1", "satisfied"))); err == nil {
		t.Fatal("Compare accepted two findings for one control")
	}
}

func TestRejectsSomethingThatIsNotAssessmentResults(t *testing.T) {
	if _, err := Compare([]byte(`{"catalog":{}}`), doc(finding("ism-1", "satisfied"))); err == nil {
		t.Fatal("Compare accepted a catalogue")
	}
	if _, err := Compare(doc(finding("ism-1", "satisfied")), []byte("not json")); err == nil {
		t.Fatal("Compare accepted non-JSON")
	}
}
