package poam

import (
	"strings"
	"testing"
	"time"
)

// A deadline the model cannot carry is a prop, not a deadline; it must not be
// guessed into one, and it must not silently count as on time either.
func TestOverdueIgnoresDeadlinesItCannotRead(t *testing.T) {
	doc, err := Build(Options{SystemID: "s", LastModified: "1970-01-01T00:00:00Z",
		Items: []Item{
			{ControlID: "ism-0001", AssessorStatus: "Not Satisfied", Due: "end of Q1"},
			{ControlID: "ism-0002", AssessorStatus: "Not Satisfied"},
		}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Overdue(doc, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("overdue = %+v, want none: an unreadable due date is not a deadline", got)
	}
}

func TestOverdueNeedsARiskList(t *testing.T) {
	_, err := Overdue([]byte(`{"plan-of-action-and-milestones":{"risks":[]}}`), time.Now())
	if err == nil || !strings.Contains(err.Error(), "plan of action") {
		t.Errorf("err = %v, want it to say what the document is not", err)
	}
}

// A date-only deadline and a full timestamp are the same day.
func TestOverdueTreatsDateOnlyAndTimestampAlike(t *testing.T) {
	doc, err := Build(Options{SystemID: "s", LastModified: "1970-01-01T00:00:00Z",
		Items: []Item{{ControlID: "ism-0003", AssessorStatus: "Not Satisfied", Due: "2026-05-01"}}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Overdue(doc, time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DaysLate != 1 || got[0].Deadline != "2026-05-01" {
		t.Errorf("got %+v, want one risk one day late", got)
	}
}
