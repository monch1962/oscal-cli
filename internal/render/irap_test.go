package render

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// controlWithProps builds a Control carrying raw ISM props (applicability /
// essential-eight-applicability) as the real resolved baseline does.
func controlWithProps(id, title string, partsProse string, props ...oscal.Prop) oscal.Control {
	c := oscal.Control{ID: id, Title: title, Props: props}
	if partsProse != "" {
		c.Parts = []oscal.Part{{Name: "statement", Prose: partsProse}}
	}
	return c
}

func TestIRAPRowsFromRawISM(t *testing.T) {
	controls := []oscal.Control{
		controlWithProps("ism-0009", "Control: ism-0009",
			"System owners, in consultation with each system's authorising officer, identify any supplementary security controls required.",
			oscal.Prop{Name: "applicability", Value: "NC", NSU: "https://cyber.gov.au/ns/ism/oscal/3.0"},
			oscal.Prop{Name: "applicability", Value: "P", NSU: "https://cyber.gov.au/ns/ism/oscal/3.0"},
			oscal.Prop{Name: "essential-eight-applicability", Value: "ML2", NSU: "https://cyber.gov.au/ns/ism/oscal/3.0"},
		),
	}
	rows := IRAPRows(controls)
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	r := rows[0]
	if r.ControlID != "ism-0009" {
		t.Errorf("ControlID = %q, want ism-0009", r.ControlID)
	}
	if strings.Join(r.Applicability, ",") != "NC,P" {
		t.Errorf("Applicability = %v, want [NC P]", r.Applicability)
	}
	if strings.Join(r.EssentialEight, ",") != "ML2" {
		t.Errorf("EssentialEight = %v, want [ML2]", r.EssentialEight)
	}
	if !strings.Contains(r.Statement, "supplementary security controls") {
		t.Errorf("Statement missing prose: %q", r.Statement)
	}
}

func TestIRAPRowsFromAdaptedProps(t *testing.T) {
	// The toolchain's flat shape uses au: props; IRAPRows must map them onto the
	// same columns so `--controls` and `--catalog` produce the same output.
	controls := []oscal.Control{
		{
			ID:    "ism-1637",
			Title: "An outsourced cloud service register is developed, implemented and maintained",
			Props: []oscal.Prop{
				{Name: "au:classification", Value: "PROTECTED"},
				{Name: "au:essential-eight", Value: "ML2"},
				{Name: "au:regulator", Value: "asd, apra"},
			},
		},
	}
	rows := IRAPRows(controls)
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	r := rows[0]
	if strings.Join(r.Applicability, ",") != "PROTECTED" {
		t.Errorf("Applicability = %v, want [PROTECTED]", r.Applicability)
	}
	if strings.Join(r.EssentialEight, ",") != "ML2" {
		t.Errorf("EssentialEight = %v, want [ML2]", r.EssentialEight)
	}
	// Blank cells for author/assessor.
	if r.Implementation != "" || r.Evidence != "" || r.AssessorFinding != "" {
		t.Errorf("implementation/evidence/assessor_finding must be blank, got %q/%q/%q",
			r.Implementation, r.Evidence, r.AssessorFinding)
	}
}

func TestIRAPRowsStatementFromParts(t *testing.T) {
	controls := []oscal.Control{
		controlWithProps("ism-0043", "Control: ism-0043",
			"Systems have a cyber security incident response plan that covers the following:\n- guidance on how staff report incidents",
		),
	}
	rows := IRAPRows(controls)
	if !strings.Contains(rows[0].Statement, "incident response plan") {
		t.Errorf("statement = %q, want prose from parts", rows[0].Statement)
	}
	if !strings.Contains(rows[0].Statement, "\n") {
		t.Error("expected newline to be preserved in the row statement (verbatim), got flattened")
	}
}

func TestIRAPTextHasFooterAndSafeCell(t *testing.T) {
	controls := []oscal.Control{
		controlWithProps("ism-0043", "Control: ism-0043",
			"plan covers the following:\n- how staff report incidents\n- who triages",
		),
	}
	text := IRAPText(controls)
	// The markdown table must stay one row — no raw newline inside the cell.
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if strings.HasPrefix(line, "| ism-0043") {
			want := "| ism-0043 | — | plan covers the following: - how staff report incidents - who triages | _(to complete)_ | _(to complete)_ |"
			if line != want {
				t.Errorf("unexpected table row:\n got %q\nwant %q", line, want)
			}
		}
	}
}

func TestEllipsisWords(t *testing.T) {
	cases := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{"shorter than limit returned as-is", "short text", 90, "short text"},
		{"exactly the limit not ellipsised", "abcdefghij", 10, "abcdefghij"},
		{"longer cuts at word boundary", "one two three four five six", 12, "one two…"},
		{"no space in window cuts whole window", "abcdefghijklmnopqrstuvwxyz", 10, "abcdefghij…"},
		{"empty string stays empty", "", 5, ""},
		{"multi-byte rune never split", "ab€cd", 4, "ab€c…"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ellipsisWords(tc.in, tc.n); got != tc.want {
				t.Errorf("ellipsisWords(%q,%d) = %q, want %q", tc.in, tc.n, got, tc.want)
			}
			if got := ellipsisWords(tc.in, tc.n); !utf8.ValidString(got) {
				t.Errorf("ellipsisWords(%q,%d) = %q, invalid UTF-8", tc.in, tc.n, got)
			}
		})
	}
}

func TestIRAPJSONHasBlankCellsAndNote(t *testing.T) {
	controls := []oscal.Control{
		controlWithProps("ism-0009", "Control: ism-0009", "some statement"),
	}
	b, err := IRAPJSON(controls)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, field := range []string{`"implementation": ""`, `"evidence": ""`, `"assessor_finding": ""`, `"note":`} {
		if !strings.Contains(s, field) {
			t.Errorf("IRAPJSON missing %s\n%s", field, s)
		}
	}
}

func TestIRAPCSVHeaderAndBlankTrailing(t *testing.T) {
	controls := []oscal.Control{
		controlWithProps("ism-0039", "Control: ism-0039", "A cyber security strategy is developed."),
	}
	csv := IRAPCSV(controls)
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if !strings.HasPrefix(lines[0], "control_id,label,title,statement,applicability,essential_eight,implementation,evidence,assessor_finding") {
		t.Errorf("bad csv header: %q", lines[0])
	}
	if !strings.HasSuffix(lines[1], ",,,") {
		t.Errorf("expected blank implementation/evidence/assessor_finding cells, got: %q", lines[1])
	}
}
