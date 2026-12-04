package rollup

import (
	"strings"
	"testing"
)

func doc(system string, scope []string, satisfied, notSatisfied int) Document {
	var findings []string
	for i := 0; i < satisfied; i++ {
		findings = append(findings, `{"uuid":"s`+string(rune('a'+i))+`","target":{"status":{"state":"satisfied"}}}`)
	}
	for i := 0; i < notSatisfied; i++ {
		findings = append(findings, `{"uuid":"n`+string(rune('a'+i))+`","target":{"status":{"state":"not-satisfied"}}}`)
	}
	var includes []string
	for _, id := range scope {
		includes = append(includes, `{"control-id":"`+id+`"}`)
	}
	body := `{"assessment-results":{"metadata":{"last-modified":"1970-01-01T00:00:00Z","props":[{"name":"system-id","value":"` + system + `"}]},"results":[{"reviewed-controls":{"control-selections":[{"include-controls":[` + strings.Join(includes, ",") + `]}]},"findings":[` + strings.Join(findings, ",") + `]}]}}`
	return Document{Name: system + ".json", Data: []byte(body)}
}

// The point of a rollup is one row per system, with the counts an authorising
// officer actually asks for: how many in scope, how many failed, how many nobody
// determined.
func TestSummarizeCountsOneRowPerSystem(t *testing.T) {
	rows, err := Summarize([]Document{
		doc("zeta", []string{"a", "b", "c"}, 1, 1),
		doc("alpha", []string{"a", "b"}, 2, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0].System != "alpha" || rows[1].System != "zeta" {
		t.Fatalf("rows not sorted by system: %+v", rows)
	}
	alpha := rows[0]
	if alpha.Scope != 2 || alpha.Satisfied != 2 || alpha.NotSatisfied != 0 || alpha.Undetermined != 0 {
		t.Errorf("alpha row = %+v", alpha)
	}
	zeta := rows[1]
	if zeta.Scope != 3 || zeta.Satisfied != 1 || zeta.NotSatisfied != 1 || zeta.Undetermined != 1 {
		t.Errorf("zeta row = %+v, want scope 3, 1/1 determined, 1 undetermined", zeta)
	}
	if zeta.LastModified != "1970-01-01T00:00:00Z" {
		t.Errorf("last-modified = %q", zeta.LastModified)
	}
}

// An older document without a system-id still appears: refusing to load the
// portfolio because one file lacks a label helps nobody.
func TestSummarizeToleratesAMissingSystemID(t *testing.T) {
	d := doc("", []string{"a"}, 1, 0)
	rows, err := Summarize([]Document{d})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].System != "(unidentified)" {
		t.Fatalf("rows = %+v, want one unidentified row", rows)
	}
}

// A file that is not an assessment-results is an error, and the error names it:
// silent omission would make the portfolio look complete.
func TestSummarizeRejectsAMalformedDocument(t *testing.T) {
	if _, err := Summarize([]Document{{Name: "broken.json", Data: []byte(`not json`)}}); err == nil {
		t.Fatal("Summarize accepted a non-JSON document")
	}
	if _, err := Summarize([]Document{{Name: "ssp.json", Data: []byte(`{"system-security-plan":{}}`)}}); err == nil {
		t.Fatal("Summarize accepted a document that is not assessment-results")
	}
}
