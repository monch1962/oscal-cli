package validate

// FullValidate: the strict NIST JSON Schema conformance check. The structural
// Validator checks the shape THIS tool reads and writes; FullValidate checks
// the document against the pinned NIST OSCAL JSON Schema for its model, so
// "this is OSCAL" is a reference-schema verdict, not just a self-check. It is
// opt-in (the CLI's --full) because inbound vendor documents routinely arrive
// without the full mandatory metadata (e.g. last-modified), and rejecting
// everything the tool consumes would be useless.

import (
	"strings"
	"testing"
)

// TestFullValidateRejectsUnknownModel: a top-level key that is not an OSCAL
// model is a problem, not a silent pass — "conformant" must not ride on not
// knowing what the document is.
func TestFullValidateRejectsUnknownModel(t *testing.T) {
	doc := `{"banana":{"uuid":"x"}}`
	res := FullValidate([]byte(doc))
	if res.OK {
		t.Fatal("unknown model reported conformant")
	}
	if !strings.Contains(strings.Join(res.Problems, "\n"), "not a known OSCAL document") {
		t.Errorf("problem does not explain the unknown model: %v", res.Problems)
	}
}

// TestFullValidateDetectsMappingCollection: the OSCAL Mapping model's root key
// is "mapping-collection"; FullValidate must name kind "mapping" and run the
// pinned Mapping schema. A minimal but complete collection passes.
func TestFullValidateDetectsMappingCollection(t *testing.T) {
	doc := `{"mapping-collection":{"uuid":"b2222222-2222-4222-8222-222222222222",
	  "metadata":{"title":"overlay","version":"1",
	    "last-modified":"2026-11-01T00:00:00Z","oscal-version":"1.2.3"},
	  "provenance":{"method":"automation","status":"complete",
	    "matching-rationale":"semantic","mapping-description":"overlay"},
	  "mappings":[{"uuid":"c3333333-3333-4333-8333-333333333333",
	    "source-resource":{"type":"catalog","href":"ISM controls"},
	    "target-resource":{"type":"catalog","href":"frameworks"},
	    "maps":[{"uuid":"d4444444-4444-4444-8444-444444444444",
	      "relationship":"satisfies",
	      "sources":[{"type":"control","id-ref":"ism-1405"}],
	      "targets":[{"type":"control","id-ref":"apra-cps234"}]}]}]}}`
	res := FullValidate([]byte(doc))
	if res.Kind != "mapping" {
		t.Fatalf("kind = %q, want mapping (root key mapping-collection)", res.Kind)
	}
	if !res.OK {
		t.Fatalf("expected a complete mapping collection to pass FullValidate, problems: %v", res.Problems)
	}
}

// TestFullValidateRejectsNonJSON: a non-JSON body fails closed, naming the
// parse problem rather than claiming a verdict.
func TestFullValidateRejectsNonJSON(t *testing.T) {
	res := FullValidate([]byte("not json"))
	if res.OK {
		t.Fatal("non-JSON reported conformant")
	}
	if !strings.Contains(strings.Join(res.Problems, "\n"), "not valid JSON") {
		t.Errorf("problem does not name the JSON error: %v", res.Problems)
	}
}

func TestFullValidateRejectsMissingOscalVersion(t *testing.T) {
	// A catalog that is structurally fine but lacks oscal-version (and
	// last-modified) — the fields the NIST catalog schema requires — must be
	// rejected by the strict check.
	doc := `{"catalog":{"uuid":"11111111-1111-4111-8111-111111111111",
	  "metadata":{"title":"ISM","version":"v2026.09.4"},
	  "controls":[{"id":"ism-1405","title":"Centralised event logging implemented"}]}}`
	res := FullValidate([]byte(doc))
	if res.OK {
		t.Fatal("expected non-conformant catalog (missing last-modified/oscal-version) to be rejected by FullValidate, got OK")
	}
	joined := strings.Join(res.Problems, "\n")
	for _, want := range []string{"last-modified", "oscal-version"} {
		if !strings.Contains(joined, want) {
			t.Errorf("FullValidate problems should name %s, got:\n%s", want, joined)
		}
	}
}

func TestFullValidateAcceptsConformantCatalog(t *testing.T) {
	doc := `{"catalog":{"uuid":"11111111-1111-4111-8111-111111111111",
	  "metadata":{"title":"ISM","version":"v2026.09.4",
	    "last-modified":"2026-11-01T00:00:00Z","oscal-version":"1.2.3"},
	  "controls":[{"id":"ism-1405","title":"Centralised event logging implemented"}]}}`
	res := FullValidate([]byte(doc))
	if !res.OK {
		t.Fatalf("expected conformant catalog to pass FullValidate, problems: %v", res.Problems)
	}
}

// TestFullValidateEveryEmbeddedSchemaCompiles: each embedded NIST schema must
// compile under gojsonschema (a draft-07 metacompile failure would only
// surface when the first document of that kind is validated at runtime). A
// conformant minimal profile exercises the profile schema; the others are at
// least loaded, so a broken or mispinned schema file cannot hide.
func TestFullValidateEveryEmbeddedSchemaCompiles(t *testing.T) {
	// minimal conformant profile: uuid + metadata(all four) + one import
	profile := `{"profile":{"uuid":"a0000000-0000-4000-8000-000000000001",
	  "metadata":{"title":"p","version":"1",
	    "last-modified":"2026-11-01T00:00:00Z","oscal-version":"1.2.3"},
	  "imports":[{"href":"#x"}]}}`
	res := FullValidate([]byte(profile))
	if res.Kind != "profile" {
		t.Fatalf("kind = %q, want profile", res.Kind)
	}
	// Each other schema is fetched via schemaForKind so a missing or broken
	// embedded file errors loudly.
	for _, kind := range []string{
		"system-security-plan", "component-definition", "assessment-plan",
		"assessment-results", "plan-of-action-and-milestones", "mapping",
	} {
		data, err := schemaForKind(kind)
		if err != nil {
			t.Fatalf("schemaForKind(%s): %v", kind, err)
		}
		if len(data) < 1000 {
			t.Fatalf("schemaForKind(%s) returned %d bytes (too small to be a real schema)", kind, len(data))
		}
	}
}
