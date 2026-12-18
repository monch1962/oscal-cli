package render

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

func TestPackRowsSourceByIDPrefix(t *testing.T) {
	// A composite resolved list carries controls from three catalogues; the
	// source must be derivable from the id prefix (CIRMP- and SOCI- are the
	// statutory instruments; everything else is the AESCSF overlay).
	rows := PackRows([]oscal.Control{
		{ID: "CIRMP-S8", Title: "Cyber and information security hazards",
			Parts: []oscal.Part{{Name: "statement", Prose: "must do x"}}},
		{ID: "SOCI-30CD", Title: "Incident response plan",
			Parts: []oscal.Part{{Name: "statement", Prose: "must have a plan"}}},
		{ID: "access-1h", Title: "Phishing-resistant MFA",
			Parts: []oscal.Part{{Name: "statement", Prose: "apply MFA"}},
			Props: []oscal.Prop{{Name: "aescsf-contributes-to", Value: "access-ap4"}}},
	})
	if len(rows) != 3 {
		t.Fatalf("want 3 rows, got %d", len(rows))
	}

	// Group must be inherited from the enclosing OSCAL group title.
	if rows[0].Group != "" {
		t.Fatalf("group should be empty for flat control input, got %q", rows[0].Group)
	}
	wantSrc := []string{"CIRMP", "SOCI", "AESCSF"}
	for i, w := range wantSrc {
		if rows[i].Source != w {
			t.Errorf("row %d source = %q, want %q", i, rows[i].Source, w)
		}
	}
}

func TestPackRowsInheritsGroupFromCatalog(t *testing.T) {
	rows := PackRowsFromGroups([]oscal.Group{
		{ID: "cyber-enhanced", Title: "Cyber and information security (enhanced)",
			Controls: []oscal.Control{{ID: "CIRMP-S8", Title: "t"}}},
		{ID: "access", Title: "ACCESS",
			Controls: []oscal.Control{{ID: "access-1h", Title: "MFA",
				Props: []oscal.Prop{{Name: "aescsf-contributes-to", Value: "access-ap4"}}}}},
	})
	if len(rows) != 2 {
		t.Fatalf("want 2 rows, got %d", len(rows))
	}
	if rows[0].Group != "Cyber and information security (enhanced)" {
		t.Errorf("group = %q, want the enclosing group title", rows[0].Group)
	}
	if rows[1].Source != "AESCSF" {
		t.Errorf("source = %q, want AESCSF", rows[1].Source)
	}
}

func TestPackRowsCrosswalkFromProps(t *testing.T) {
	ctrl := oscal.Control{ID: "CIRMP-S8", Title: "t",
		Props: []oscal.Prop{{Name: "aescsf-contributes-to", Value: "access-1h, access-1i, access-ap4"}}}
	rows := PackRows([]oscal.Control{ctrl})
	if len(rows[0].Crosswalk) != 3 {
		t.Fatalf("crosswalk = %v, want 3 entries", rows[0].Crosswalk)
	}
	if rows[0].Crosswalk[0] != "access-1h" {
		t.Errorf("crosswalk[0] = %q", rows[0].Crosswalk[0])
	}
}

func TestPackRowsStatementFromParts(t *testing.T) {
	ctrl := oscal.Control{ID: "SOCI-30AG", Title: "Annual report",
		Parts: []oscal.Part{
			{Name: "statement", Prose: "must report annually"},
			{Name: "citation", Prose: "s.30AG"},
		}}
	rows := PackRows([]oscal.Control{ctrl})
	if rows[0].Statement != "must report annually" {
		t.Errorf("statement = %q", rows[0].Statement)
	}
	if rows[0].Citation != "s.30AG" {
		t.Errorf("citation = %q", rows[0].Citation)
	}
}

func TestPackRowsEditableColumnsBlank(t *testing.T) {
	ctrl := oscal.Control{ID: "access-1g", Title: "t"}
	rows := PackRows([]oscal.Control{ctrl})
	if rows[0].Implementation != "" || rows[0].Evidence != "" ||
		rows[0].AssessorFinding != "" || rows[0].AuditorNotes != "" {
		t.Errorf("editable columns must start blank, got %+v", rows[0])
	}
}

func TestPackXLSXWritesScaffold(t *testing.T) {
	rows := PackRows([]oscal.Control{
		{ID: "CIRMP-S8", Title: "Cyber and information security hazards",
			Parts: []oscal.Part{{Name: "statement", Prose: "must do x"}},
			Props: []oscal.Prop{{Name: "aescsf-contributes-to", Value: "access-1h, access-1i"}}},
	})
	data, err := PackXLSX(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("empty xlsx bytes")
	}
	// The shared scaffold writer is already covered by the IRAP tests; here we
	// assert the pack bytes are a real zip/office workbook (xlsx = zip magic).
	if data[0] != 0x50 || data[1] != 0x4b {
		t.Errorf("xlsx must start with PK zip magic, got %x %x", data[0], data[1])
	}
}

// Direct unit coverage for the pack render helpers — the subprocess harness
// exercises them too, but Go coverage only sees in-process calls.

func TestPackTextIncludesCitationAndHonestyLine(t *testing.T) {
	rows := PackRows([]oscal.Control{
		{ID: "SOCI-30AC", Title: "Must have a CIRMP",
			Parts: []oscal.Part{{Name: "statement", Prose: "must have one"},
				{Name: "citation", Prose: "s.30AC"}}},
		{ID: "access-ap1", Title: "Anti-pattern",
			Props: []oscal.Prop{{Name: "aescsf-contributes-to", Value: "access-1h"}}},
	})
	out := PackText(rows)
	for _, want := range []string{"SOCI SOCI-30AC", "citation: s.30AC", "AESCSF access-ap1",
		"crosswalk: access-1h", "does not assert implementation or certification"} {
		if !strings.Contains(out, want) {
			t.Errorf("PackText missing %q:\n%s", want, out)
		}
	}
}

func TestPackCSVQuotesPerRFC4180(t *testing.T) {
	rows := []PackRow{
		{ControlID: "plain-1", Source: "CIRMP", Title: "no specials",
			Statement: "clean text"},
		{ControlID: "q-1", Source: "SOCI", Title: "has,comma",
			Statement: "quote \" inside", Citation: "s.1"},
	}
	csv := PackCSV(rows)
	lines := strings.Split(strings.TrimRight(csv, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want header + 2 rows, got %d:\n%s", len(lines), csv)
	}
	if !strings.HasPrefix(lines[0], "control_id,source,group,title,statement,citation,crosswalk,") {
		t.Errorf("unexpected header: %q", lines[0])
	}
	// The comma-containing fields must be double-quoted, embedded quotes escaped.
	if !strings.Contains(lines[2], `"has,comma"`) {
		t.Errorf("comma field not quoted: %q", lines[2])
	}
	if !strings.Contains(lines[2], `"quote "" inside"`) {
		t.Errorf("embedded quote not escaped: %q", lines[2])
	}
}

func TestCSVCellEscaping(t *testing.T) {
	cases := []struct{ in, want string }{
		{"plain", "plain"},
		{"has,comma", `"has,comma"`},
		{`has "quote"`, `"has ""quote"""`},
		{"line\nbreak", `"line` + "\n" + `break"`},
		{"", ""},
	}
	for _, c := range cases {
		if got := csvCell(c.in); got != c.want {
			t.Errorf("csvCell(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPackJSONHasBlankCellsAndNote(t *testing.T) {
	rows := PackRows([]oscal.Control{{ID: "CIRMP-S8", Title: "t"}})
	data, err := PackJSON(rows)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Note string    `json:"note"`
		Rows []PackRow `json:"rows"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.Note, "does not assert implementation") {
		t.Errorf("note missing honesty boundary: %q", doc.Note)
	}
	if doc.Rows[0].AssessorFinding != "" {
		t.Errorf("assessor_finding must be blank in the scaffold")
	}
}
