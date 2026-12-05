package ar

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAssembleBuildsMinimalDocument(t *testing.T) {
	doc, err := Assemble(Options{SystemUUID: "00000000-0000-4000-8000-000000000001", ControlUUIDs: map[string]string{"ism-0009": "00000000-0000-4000-8000-000000000009"}, Title: "Meridian IRAP 2026-12", Version: "1"})
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatalf("AR is not JSON: %v", err)
	}
	if _, ok := out["assessment-results"]; !ok {
		t.Fatal("top-level key must be assessment-results")
	}
}

func TestUnknownControlIDRejected(t *testing.T) {
	_, err := Assemble(Options{SystemUUID: "00000000-0000-4000-8000-000000000001", ControlUUIDs: map[string]string{"ism-0009": "00000000-0000-4000-8000-000000000009"}, Findings: []Finding{{ControlID: "ism-9999", AssessorStatus: "Satisfied"}}})
	if err == nil {
		t.Fatal("expected error for unknown control id")
	}
}

func TestFindingUUIDDeterministicAndStable(t *testing.T) {
	a := FindingUUID("sys-1", "ism-0009", "")
	b := FindingUUID("sys-1", "ism-0009", "")
	if a != b {
		t.Fatalf("expected deterministic uuid, got %s vs %s", a, b)
	}
	c := FindingUUID("sys-1", "ism-0009", "gateway")
	if c == a {
		t.Fatal("component must change the uuid")
	}
}

func TestAssembleIsDeterministic(t *testing.T) {
	opts := Options{
		SystemUUID:   "00000000-0000-4000-8000-000000000001",
		ControlUUIDs: map[string]string{"ism-0009": "00000000-0000-4000-8000-000000000009"},
		Findings:     []Finding{{ControlID: "ism-0009", AssessorStatus: "Satisfied", Evidence: "S3 audit log"}},
	}
	a, err := Assemble(opts)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Assemble(opts)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatal("Assemble is not deterministic: same input produced different bytes")
	}
	// The honesty note must be carried inside the document so the record can
	// never be read as a certification.
	var doc Document
	if err := json.Unmarshal(a, &doc); err != nil {
		t.Fatal(err)
	}
	note := doc.AssessmentResults.Results[0].Remarks
	if note == "" {
		t.Fatal("assessment-results carries no honesty note")
	}
	if !strings.Contains(note, "does not assert") {
		t.Fatalf("honesty note missing 'does not assert': %q", note)
	}
	// The finding uuid is the finding's stable identity (system+control+component):
	// editing the evidence must keep the SAME uuid (that is what keeps re-ingest
	// byte-stable and lets a git diff show which finding changed) while the
	// evidence field itself updates.
	c, err := Assemble(Options{
		SystemUUID:   opts.SystemUUID,
		ControlUUIDs: opts.ControlUUIDs,
		Findings:     []Finding{{ControlID: "ism-0009", AssessorStatus: "Satisfied", Evidence: "updated evidence"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc1, docC Document
	_ = json.Unmarshal(a, &doc1)
	_ = json.Unmarshal(c, &docC)
	f1 := doc1.AssessmentResults.Results[0].Findings[0]
	fC := docC.AssessmentResults.Results[0].Findings[0]
	if f1.UUID != fC.UUID {
		t.Fatal("finding uuid must be stable across evidence edits (it is the finding's identity)")
	}
	evidence := func(f DocumentFinding) string {
		for _, p := range f.Props {
			if p.Name == "au:evidence" { // namespaced prop, canonical form
				return p.Value
			}
		}
		return ""
	}
	if evidence(f1) != "S3 audit log" || evidence(fC) != "updated evidence" {
		t.Fatalf("evidence must update under a stable finding uuid: got %q -> %q", evidence(f1), evidence(fC))
	}
}

// The identity of the assessment-results document must be derivable by a caller
// that wants to refer to it (the plan of action does) without re-implementing
// the defaulting rules Assemble applies.
func TestDocumentUUIDMatchesAssemble(t *testing.T) {
	opts := Options{
		SystemUUID:   "meridian",
		ControlUUIDs: map[string]string{"ism-0009": "ism-0009"},
		ControlIDs:   []string{"ism-0009"},
		Findings:     []Finding{{ControlID: "ism-0009", AssessorStatus: "Satisfied"}},
	}
	out, err := Assemble(opts)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AR struct {
			UUID string `json:"uuid"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if got := UUID(opts); got != doc.AR.UUID {
		t.Errorf("UUID(opts) = %q, document says %q", got, doc.AR.UUID)
	}
}

// Evidence is a string the assessor typed. It cannot be verified — there are no
// bytes — but it can be given an identity the finding points at, and, when the
// caller does supply an artefact, a hash and a date beside it. Both cases say
// which they are.
func TestEvidenceBecomesBackMatterResources(t *testing.T) {
	opts := Options{
		SystemUUID:   "meridian",
		ControlUUIDs: map[string]string{"ism-0009": "ism-0009", "ism-0043": "ism-0043"},
		ControlIDs:   []string{"ism-0009", "ism-0043"},
		Findings: []Finding{
			{ControlID: "ism-0009", AssessorStatus: "Satisfied", Evidence: "Exercise report, plan v3"},
			{ControlID: "ism-0043", AssessorStatus: "Not Satisfied", Evidence: "Exercise report, plan v3"},
		},
	}
	out, err := Assemble(opts)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AR struct {
			BackMatter struct {
				Resources []struct {
					UUID  string                         `json:"uuid"`
					Title string                         `json:"title"`
					Props []struct{ Name, Value string } `json:"props"`
				} `json:"resources"`
			} `json:"back-matter"`
			Results []struct {
				Findings []struct {
					UUID  string `json:"uuid"`
					Links []struct {
						Href string `json:"href"`
						Rel  string `json:"rel"`
					} `json:"links"`
				} `json:"findings"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}

	resources := doc.AR.BackMatter.Resources
	if len(resources) != 1 {
		t.Fatalf("resources = %d, want 1 (the same evidence string is one artefact)", len(resources))
	}
	if resources[0].Title != "Exercise report, plan v3" {
		t.Errorf("resource title = %q, want the assessor's evidence text", resources[0].Title)
	}

	// Both findings point at that one resource.
	linked := 0
	for _, r := range doc.AR.Results {
		for _, f := range r.Findings {
			for _, l := range f.Links {
				if l.Rel == "evidence" && l.Href == "#"+resources[0].UUID {
					linked++
				}
			}
		}
	}
	if linked != 2 {
		t.Errorf("findings linked to the evidence resource = %d, want 2", linked)
	}
}

// When the caller actually holds the artefact, the resource says so: a digest, a
// date, and a status that distinguishes proof from a typed string.
func TestEvidenceWithADigestSaysSo(t *testing.T) {
	opts := Options{
		SystemUUID:   "meridian",
		ControlUUIDs: map[string]string{"ism-0009": "ism-0009"},
		ControlIDs:   []string{"ism-0009"},
		Findings:     []Finding{{ControlID: "ism-0009", AssessorStatus: "Satisfied", Evidence: "Board minutes 2026-Q3"}},
		EvidenceHashes: map[string]EvidenceHash{
			"Board minutes 2026-Q3": {SHA256: "abc123", RecordedAt: "2026-09-30T00:00:00Z"},
		},
	}
	out, err := Assemble(opts)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AR struct {
			BackMatter struct {
				Resources []struct {
					Props []struct{ Name, Value, NS string } `json:"props"`
				} `json:"resources"`
			} `json:"back-matter"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	props := map[string]string{}
	for _, p := range doc.AR.BackMatter.Resources[0].Props {
		props[p.Name] = p.Value
	}
	if props["evidence-status"] != "verified-artefact" {
		t.Errorf("evidence-status = %q, want verified-artefact", props["evidence-status"])
	}
	if props["sha256"] != "abc123" {
		t.Errorf("sha256 = %q, want abc123", props["sha256"])
	}
	if props["recorded-at"] != "2026-09-30T00:00:00Z" {
		t.Errorf("recorded-at = %q", props["recorded-at"])
	}
}

// Without a digest the resource is still useful, and says exactly what it is.
func TestEvidenceWithoutADigestSaysSo(t *testing.T) {
	out, err := Assemble(Options{
		SystemUUID:   "meridian",
		ControlUUIDs: map[string]string{"ism-0009": "ism-0009"},
		ControlIDs:   []string{"ism-0009"},
		Findings:     []Finding{{ControlID: "ism-0009", AssessorStatus: "Satisfied", Evidence: "typed"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AR struct {
			BackMatter struct {
				Resources []struct {
					Props []struct{ Name, Value string } `json:"props"`
				} `json:"resources"`
			} `json:"back-matter"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	var status string
	for _, p := range doc.AR.BackMatter.Resources[0].Props {
		if p.Name == "evidence-status" {
			status = p.Value
		}
		if p.Name == "sha256" {
			t.Error("an unverified reference carries a sha256")
		}
	}
	if status != "assessor-recorded" {
		t.Errorf("evidence-status = %q, want assessor-recorded", status)
	}
}

// A results document should be attributable: which catalogue, which workbook,
// which plan, which build. Digests, not paths — a path says where a file sat on
// one machine, and an AR is supposed to travel.
func TestAssembleRecordsItsInputs(t *testing.T) {
	opts := Options{
		SystemUUID:   "meridian",
		ControlUUIDs: map[string]string{"ism-0009": "ism-0009"},
		ControlIDs:   []string{"ism-0009"},
		Findings:     []Finding{{ControlID: "ism-0009", AssessorStatus: "Satisfied"}},
		Inputs: []InputDigest{
			{Label: "workbook", SHA256: "aaa"},
			{Label: "catalogue", SHA256: "bbb"},
		},
	}
	out, err := Assemble(opts)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AR struct {
			Metadata struct {
				Props []struct{ Name, Value, NS string } `json:"props"`
			} `json:"metadata"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range doc.AR.Metadata.Props {
		got[p.Name] = p.Value
	}
	if got["input-workbook"] != "aaa" {
		t.Errorf("input-workbook = %q, want aaa", got["input-workbook"])
	}
	if got["input-catalogue"] != "bbb" {
		t.Errorf("input-catalogue = %q, want bbb", got["input-catalogue"])
	}
	if got["generator"] == "" {
		t.Error("generator prop went missing")
	}
	// No filesystem paths in the document: the digest travels, the location does not.
	if strings.Contains(string(out), "/Users/") || strings.Contains(string(out), "testdata/") {
		t.Error("the document carries a filesystem path")
	}
}

// A results document has to name the system it is about, as a key rather than
// prose: a portfolio view is only possible if ten documents can be told apart.
func TestAssembleNamesTheSystem(t *testing.T) {
	out, err := Assemble(Options{
		SystemUUID:   "meridian",
		ControlUUIDs: map[string]string{"ism-0009": "ism-0009"},
		ControlIDs:   []string{"ism-0009"},
		Findings:     []Finding{{ControlID: "ism-0009", AssessorStatus: "Satisfied"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AR struct {
			Metadata struct {
				Props []struct{ Name, Value string } `json:"props"`
			} `json:"metadata"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	var system string
	for _, p := range doc.AR.Metadata.Props {
		if p.Name == "system-id" {
			system = p.Value
		}
	}
	if system != "meridian" {
		t.Errorf("system-id prop = %q, want meridian", system)
	}
}

func TestFindingsCarryRiskAndRemediationProps(t *testing.T) {
	out, err := Assemble(Options{
		SystemUUID:   "sys",
		ControlUUIDs: map[string]string{"ism-0009": "ism-0009"},
		ControlIDs:   []string{"ism-0009"},
		Findings: []Finding{{
			ControlID: "ism-0009", AssessorStatus: "Not Satisfied", Implementation: "i",
			Owner: "alice", Due: "2026-01-31", Severity: "high", Likelihood: "High", Impact: "Medium",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{`"name": "owner"`, `"value": "alice"`, `"name": "due"`,
		`"name": "severity"`, `"value": "high"`, `"name": "likelihood"`, `"name": "impact"`} {
		if !strings.Contains(s, want) {
			t.Errorf("AR missing %s", want)
		}
	}
}
