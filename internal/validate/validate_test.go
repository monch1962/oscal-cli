// Test-first for the oscal-cli validate verb: structural conformance of an
// OSCAL document against the model fields the CLI consumes and emits. This is
// what makes "emits OSCAL" defensible rather than marketing: a plan or catalog
// that is missing required elements is rejected, deterministically.
package validate

import (
	"strings"
	"testing"
)

const validCatalog = `{
  "catalog": {
    "uuid": "11111111-1111-4111-8111-111111111111",
    "metadata": {"title": "ISM", "version": "v2026.09.4"},
    "controls": [
      {"id": "ism-1405", "title": "A centralised event logging facility is implemented"}
    ]
  }
}`

const validSSP = `{
  "system-security-plan": {
    "uuid": "22222222-2222-4222-8222-222222222222",
    "metadata": {"title": "Meridian Core Banking", "version": "1.1", "last-modified": "2026-11-01T00:00:00Z", "oscal-version": "1.2.3"},
    "import-profile": {"href": "#ISM_PROTECTED"},
    "system-characteristics": {
      "system-ids": [{"id": "meridian-prod"}],
      "system-name": "Meridian Core Banking",
      "description": "System security plan for meridian-prod.",
      "system-information": {"information-types": [{"uuid": "44444444-4444-4444-8444-444444444444", "title": "t", "description": "d"}]},
      "status": {"state": "under-development"},
      "authorization-boundary": {"description": "The system boundary."}
    },
    "system-implementation": {
      "components": [{"uuid": "33333333-3333-4333-8333-333333333333", "type": "this-system", "title": "meridian-prod", "description": "d", "status": {"state": "under-development"}}]
    },
    "control-implementation": {
      "description": "Implemented control requirements for meridian-prod.",
      "implemented-requirements": [
        {"uuid": "55555555-5555-4555-8555-555555555555", "control-id": "ism-1405", "remarks": "centralised event logging"}
      ]
    }
  }
}`

func TestValidCatalogPasses(t *testing.T) {
	res := Validate([]byte(validCatalog))
	if !res.OK {
		t.Fatalf("expected valid catalog to pass, problems: %v", res.Problems)
	}
	if res.Kind != "catalog" {
		t.Errorf("kind = %q, want catalog", res.Kind)
	}
}

func TestNestedGroupsCatalogPasses(t *testing.T) {
	// The real ISM OSCAL ships controls under deeply nested `groups`, not a
	// flat `controls` array. The validator must accept both shapes, exactly as
	// the ingest layer does, or it would reject a catalog the CLI consumes.
	doc := `{
      "catalog": {
        "uuid": "44444444-4444-4444-8444-444444444444",
        "metadata": {"title": "ISM", "version": "v2026.09.4"},
        "groups": [
          {
            "title": "Guidelines",
            "groups": [
              {"title": "Logging", "controls": [
                {"id": "ism-1405", "title": "centralised logging"},
                {"id": "ism-1984", "title": "logs encrypted in transit"}
              ]}
            ]
          }
        ]
      }
    }`
	res := Validate([]byte(doc))
	if !res.OK {
		t.Fatalf("expected nested-groups catalog to pass, problems: %v", res.Problems)
	}
}

func TestValidSSPPasses(t *testing.T) {
	res := Validate([]byte(validSSP))
	if !res.OK {
		t.Fatalf("expected valid ssp to pass, problems: %v", res.Problems)
	}
	if res.Kind != "system-security-plan" {
		t.Errorf("kind = %q, want system-security-plan", res.Kind)
	}
}

func TestUnknownTopLevelKindRejected(t *testing.T) {
	res := Validate([]byte(`{"widget": {}}`))
	if res.OK {
		t.Error("expected unknown top-level kind to fail")
	}
	if res.Kind != "unknown" {
		t.Errorf("kind = %q, want unknown", res.Kind)
	}
}

func TestMalformedJSONFails(t *testing.T) {
	res := Validate([]byte(`{`))
	if res.OK {
		t.Error("expected malformed JSON to fail")
	}
}

func TestCatalogMissingMetadataFails(t *testing.T) {
	res := Validate([]byte(`{"catalog": {"uuid": "11111111-1111-4111-8111-111111111111", "controls": []}}`))
	if res.OK {
		t.Error("expected missing metadata to fail")
	}
}

func TestCatalogDuplicateControlIDsFail(t *testing.T) {
	doc := `{
      "catalog": {
        "uuid": "11111111-1111-4111-8111-111111111111",
        "metadata": {"title": "ISM", "version": "v1"},
        "controls": [
          {"id": "ism-1405", "title": "a"},
          {"id": "ism-1405", "title": "b"}
        ]
      }
    }`
	res := Validate([]byte(doc))
	if res.OK {
		t.Error("expected duplicate control IDs to fail")
	}
	found := false
	for _, p := range res.Problems {
		if strings.Contains(p, "duplicate") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a duplicate-id problem, got %v", res.Problems)
	}
}

func TestSSPMissingImplementedRequirementsFails(t *testing.T) {
	doc := `{
      "system-security-plan": {
        "uuid": "22222222-2222-4222-8222-222222222222",
        "metadata": {"title": "Meridian", "version": "1.0"},
        "import-profile": {"href": "#ISM_PROTECTED"},
        "control-implementation": {"description": "x", "implemented-requirements": []}
      }
    }`
	res := Validate([]byte(doc))
	if res.OK {
		t.Error("expected empty implemented-requirements to fail")
	}
}

func TestSSPRequirementMissingControlIDFails(t *testing.T) {
	doc := `{
      "system-security-plan": {
        "uuid": "22222222-2222-4222-8222-222222222222",
        "metadata": {"title": "Meridian", "version": "1.0"},
        "import-profile": {"href": "#ISM_PROTECTED"},
        "control-implementation": {
          "implemented-requirements": [{"description": "no control id"}]
        }
      }
    }`
	res := Validate([]byte(doc))
	if res.OK {
		t.Error("expected requirement missing control-id to fail")
	}
}

func TestDeterministicProblemOrder(t *testing.T) {
	bad := `{
      "catalog": {
        "uuid": "11111111-1111-4111-8111-111111111111",
        "controls": [
          {"id": "ism-1405", "title": "a"},
          {"id": "ism-1405", "title": "b"}
        ]
      }
    }`
	a := Validate([]byte(bad))
	b := Validate([]byte(bad))
	if a.OK || b.OK {
		t.Fatal("expected the malformed doc to fail")
	}
	pa, _ := ProblemsText(a)
	pb, _ := ProblemsText(b)
	if pa != pb {
		t.Errorf("problem output not deterministic:\n%q\n%q", pa, pb)
	}
}

func TestProblemsJSONIsStable(t *testing.T) {
	data, err := ProblemsJSON(Validate([]byte(`{"catalog": {}}`)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "metadata") {
		t.Errorf("expected problems JSON to reference metadata, got %s", data)
	}
}

func TestCatalogMetadataNotObjectFails(t *testing.T) {
	res := Validate([]byte(`{"catalog": {"uuid": "u", "metadata": "not-an-object", "controls": []}}`))
	if res.OK {
		t.Fatal("expected non-object metadata to fail")
	}
	found := false
	for _, p := range res.Problems {
		if strings.Contains(p, "catalog.metadata") && strings.Contains(p, "not an object") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected catalog.metadata-is-not-an-object problem, got %v", res.Problems)
	}
}

func TestCatalogMetadataEmptyTitleFails(t *testing.T) {
	res := Validate([]byte(`{"catalog": {"uuid": "u", "metadata": {"title": "", "version": "v1"}, "controls": []}}`))
	if res.OK {
		t.Fatal("expected empty metadata title to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "catalog.metadata.title") {
			return
		}
	}
	t.Errorf("expected catalog.metadata.title problem, got %v", res.Problems)
}

func TestCatalogEmptyControlTitleFails(t *testing.T) {
	res := Validate([]byte(`{"catalog": {"uuid": "u", "metadata": {"title": "ISM", "version": "v1"}, "controls": [{"id": "ism-1405", "title": ""}]}}`))
	if res.OK {
		t.Fatal("expected empty control title to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, ".title is empty") {
			return
		}
	}
	t.Errorf("expected empty-title problem, got %v", res.Problems)
}

func TestSSPMetadataNotObjectFails(t *testing.T) {
	res := Validate([]byte(`{"system-security-plan": {"uuid": "u", "metadata": 42}}`))
	if res.OK {
		t.Fatal("expected non-object metadata to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "system-security-plan.metadata") && strings.Contains(p, "not an object") {
			return
		}
	}
	t.Errorf("expected metadata-not-an-object problem, got %v", res.Problems)
}

func TestSSPMissingImportProfileFails(t *testing.T) {
	res := Validate([]byte(`{"system-security-plan": {"uuid": "u", "metadata": {"title": "t", "version": "v"}, "control-implementation": {"description": "x"}}}`))
	if res.OK {
		t.Fatal("expected missing import-profile to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "import-profile is missing") {
			return
		}
	}
	t.Errorf("expected import-profile-missing problem, got %v", res.Problems)
}

func TestSSPImportProfileNotObjectFails(t *testing.T) {
	res := Validate([]byte(`{"system-security-plan": {"uuid": "u", "metadata": {"title": "t", "version": "v"}, "import-profile": "plain-string"}}`))
	if res.OK {
		t.Fatal("expected non-object import-profile to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "import-profile is not an object") {
			return
		}
	}
	t.Errorf("expected import-profile-not-an-object problem, got %v", res.Problems)
}

func TestSSPControlImplementationNotObjectFails(t *testing.T) {
	res := Validate([]byte(`{"system-security-plan": {"uuid": "u", "metadata": {"title": "t", "version": "v"}, "import-profile": {"href": "#x"}, "control-implementation": []}}`))
	if res.OK {
		t.Fatal("expected non-object control-implementation to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "control-implementation is not an object") {
			return
		}
	}
	t.Errorf("expected control-implementation-not-an-object problem, got %v", res.Problems)
}

func TestSSPImplementedRequirementsNotArrayFails(t *testing.T) {
	res := Validate([]byte(`{"system-security-plan": {"uuid": "u", "metadata": {"title": "t", "version": "v"}, "import-profile": {"href": "#x"}, "control-implementation": {"implemented-requirements": "nope"}}}`))
	if res.OK {
		t.Fatal("expected non-array implemented-requirements to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "not an array") {
			return
		}
	}
	t.Errorf("expected not-an-array problem, got %v", res.Problems)
}

func TestNonStringFieldValueFails(t *testing.T) {
	// requireString must reject a field whose value is not a string (here uuid
	// is a number), not treat it as present-and-valid.
	res := Validate([]byte(`{"catalog": {"uuid": 123, "metadata": {"title": "ISM", "version": "v1"}, "controls": []}}`))
	if res.OK {
		t.Fatal("expected non-string uuid to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "catalog.uuid must be a non-empty string") {
			return
		}
	}
	t.Errorf("expected non-string-uuid problem, got %v", res.Problems)
}

const validComponentDef = `{
  "component-definition": {
    "uuid": "55555555-5555-4555-8555-555555555555",
    "metadata": {"title": "Cloud Services", "version": "0.1.0", "last-modified": "2026-11-01T00:00:00Z", "oscal-version": "1.2.3"},
    "components": [
      {"uuid": "66666666-6666-4666-8666-666666666666", "type": "service", "title": "aws-kms"}
    ]
  }
}`

func TestValidComponentDefinitionPasses(t *testing.T) {
	res := Validate([]byte(validComponentDef))
	if !res.OK {
		t.Fatalf("expected valid component-definition to pass, problems: %v", res.Problems)
	}
	if res.Kind != "component-definition" {
		t.Errorf("kind = %q, want component-definition", res.Kind)
	}
}

func TestComponentDefinitionRequiresComponents(t *testing.T) {
	res := Validate([]byte(`{"component-definition": {"uuid": "55555555-5555-4555-8555-555555555555", "metadata": {"title": "C", "version": "1"}, "components": []}}`))
	if res.OK {
		t.Fatal("expected empty components array to fail")
	}
}

func TestCatalogStillRejectedUnlessKnownKind(t *testing.T) {
	// A non-component-definition root key must still be rejected (unknown),
	// not accidentally accepted by the component-definition branch.
	res := Validate([]byte(`{"widget": {"components": [{}]}}`))
	if res.OK {
		t.Fatal("expected unknown root widget to fail")
	}
	if res.Kind != "unknown" {
		t.Errorf("kind = %q, want unknown", res.Kind)
	}
}

const validAR = `{
  "assessment-results": {
    "uuid": "77777777-7777-4777-8777-777777777777",
    "metadata": {"title": "Meridian Mutual", "version": "1", "last-modified": "2026-11-01T00:00:00Z", "oscal-version": "1.2.3"},
    "import-ap": {"href": "urn:oscal-cli:assessment-instrument"},
    "results": [
      {
        "uuid": "88888888-8888-4888-8888-888888888888",
        "title": "Assessment results",
        "description": "Assessment results recorded for meridian.",
        "start": "2026-11-01T00:00:00Z",
        "reviewed-controls": {"control-selections": [{"include-controls": [{"control-id": "ism-0009"}, {"control-id": "ism-0043"}]}]},
        "remarks": "Records the assessor's recorded view.",
        "findings": [
          {
            "uuid": "99999999-9999-4999-8999-999999999999",
            "title": "Finding for ism-0009",
            "description": "Assessor recorded Satisfied.",
            "target": {"type": "objective-id", "target-id": "ism-0009", "status": {"state": "satisfied"}}
          },
          {
            "uuid": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
            "title": "Finding for ism-0043",
            "description": "Assessor recorded Not Satisfied.",
            "target": {"type": "objective-id", "target-id": "ism-0043", "status": {"state": "not-satisfied"}}
          }
        ]
      }
    ]
  }
}`

func TestValidAssessmentResultsPasses(t *testing.T) {
	res := Validate([]byte(validAR))
	if !res.OK {
		t.Fatalf("expected valid assessment-results to pass, problems: %v", res.Problems)
	}
	if res.Kind != "assessment-results" {
		t.Errorf("kind = %q, want assessment-results", res.Kind)
	}
}

func TestAssessmentResultsFindingWithoutTargetFails(t *testing.T) {
	doc := `{
      "assessment-results": {
        "uuid": "77777777-7777-4777-8777-777777777777",
        "metadata": {"title": "Meridian", "version": "1"},
        "import-ap": {"href": "urn:oscal-cli:assessment-instrument"},
        "results": [{
          "uuid": "88888888-8888-4888-8888-888888888888",
          "title": "R", "description": "D", "start": "2026-11-01T00:00:00Z",
          "reviewed-controls": {"control-selections": [{"include-controls": [{"control-id": "ism-0009"}]}]},
          "findings": [{"uuid": "99999999-9999-4999-8999-999999999999", "title": "T", "description": "D"}]
        }]
      }
    }`
	res := Validate([]byte(doc))
	if res.OK {
		t.Fatal("expected a finding with no target to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, ".target is missing") {
			return
		}
	}
	t.Errorf("expected a missing-target problem, got %v", res.Problems)
}

func TestAssessmentResultsEmptyResultsFails(t *testing.T) {
	res := Validate([]byte(`{"assessment-results": {"uuid": "u", "metadata": {"title": "Meridian", "version": "1"}, "results": []}}`))
	if res.OK {
		t.Fatal("expected empty results array to fail")
	}
	for _, p := range res.Problems {
		if strings.Contains(p, "results is empty") {
			return
		}
	}
	t.Errorf("expected empty-results problem, got %v", res.Problems)
}

// TestMappingCollectionStructuralRejects: the structural validator recognises
// the Mapping model and rejects a collection missing its required elements,
// exactly as it does for the other authored types.
func TestMappingCollectionStructuralRejects(t *testing.T) {
	// no uuid, no provenance, no mappings — structurally unusable
	bad := `{"mapping-collection":{"metadata":{"title":"t","version":"1"}}}`
	res := Validate([]byte(bad))
	if res.OK {
		t.Fatal("expected a mapping collection missing uuid/provenance/mappings to be rejected")
	}
	joined := strings.Join(res.Problems, "\n")
	for _, want := range []string{"mapping-collection.uuid", "provenance", "mappings"} {
		if !strings.Contains(joined, want) {
			t.Errorf("problems should name %q, got:\n%s", want, joined)
		}
	}
	if res.Kind != "mapping" {
		t.Errorf("kind = %q, want mapping", res.Kind)
	}
}

// TestMappingCollectionStructuralAccepts: a complete minimal mapping collection
// passes the structural check, so the tool's own map --format oscal output is
// accepted without needing the strict schema.
func TestMappingCollectionStructuralAccepts(t *testing.T) {
	good := `{"mapping-collection":{"uuid":"b2222222-2222-4222-8222-222222222222",
	  "metadata":{"title":"overlay","version":"1","last-modified":"2026-11-01T00:00:00Z","oscal-version":"1.2.3"},
	  "provenance":{"method":"automation","status":"complete","matching-rationale":"semantic","mapping-description":"overlay"},
	  "mappings":[{"uuid":"c3333333-3333-4333-8333-333333333333",
	    "maps":[{"uuid":"d4444444-4444-4444-8444-444444444444","relationship":"satisfies",
	      "sources":[{"type":"control","id-ref":"x"}],"targets":[{"type":"control","id-ref":"y"}]}]}]}}`
	res := Validate([]byte(good))
	if !res.OK {
		t.Fatalf("expected a complete mapping collection to pass, problems: %v", res.Problems)
	}
}

// TestValidateAcceptsDocumentArray pins the framing component-def --dir emits
// for a provider tree: one JSON array carrying one document per provider.
// validate used to reject the container as "document is not valid JSON", so the
// tool could not check a document it had just authored.
func TestValidateAcceptsDocumentArray(t *testing.T) {
	doc := func(uuid, comp string) string {
		return `{"component-definition":{"uuid":"` + uuid + `","metadata":{"title":"t","version":"1","last-modified":"2026-11-01T00:00:00Z","oscal-version":"1.2.3"},` +
			`"components":[{"uuid":"` + comp + `","title":"` + comp + `"}]}}`
	}
	arr := "[" + doc("d1", "aws-kms") + "," + doc("d2", "gcs") + "]"

	res := Validate([]byte(arr))
	if !res.OK {
		t.Fatalf("valid document array reported problems: %v", res.Problems)
	}
	if res.Kind != "component-definition" {
		t.Errorf("kind = %q, want component-definition", res.Kind)
	}
}

// TestValidateArrayReportsPerDocumentProblems keeps the aggregate honest: one
// bad document fails the array, and the problem says which one.
func TestValidateArrayReportsPerDocumentProblems(t *testing.T) {
	good := `{"component-definition":{"uuid":"d1","metadata":{"title":"t","version":"1","last-modified":"2026-11-01T00:00:00Z","oscal-version":"1.2.3"},"components":[{"uuid":"c1","title":"c1"}]}}`
	bad := `{"component-definition":{"metadata":{"title":"t","version":"1"},"components":[{"uuid":"c2","title":"c2"}]}}`

	res := Validate([]byte("[" + good + "," + bad + "]"))
	if res.OK {
		t.Fatal("array with one invalid document reported ok")
	}
	found := false
	for _, p := range res.Problems {
		if strings.Contains(p, "document[1]") {
			found = true
		}
	}
	if !found {
		t.Errorf("problems do not name the offending document: %v", res.Problems)
	}
}

// TestValidateEmptyArrayIsAnError keeps a framing mistake visible rather than
// trivially conformant.
func TestValidateEmptyArrayIsAnError(t *testing.T) {
	if res := Validate([]byte("[]")); res.OK {
		t.Error("empty document array reported ok")
	}
}

// TestAuthoredTypesRequireFullMetadata pins the deliberate asymmetry: the
// document types this toolchain writes must carry all four OSCAL metadata keys
// (title, last-modified, version, oscal-version), while a catalog — an inbound
// artifact — stays on the looser check so a hand-built fixture is not rejected
// for a field the tool never authors.
func TestAuthoredTypesRequireFullMetadata(t *testing.T) {
	noStamp := `{"component-definition":{"uuid":"u","metadata":{"title":"t","version":"1"},` +
		`"components":[{"uuid":"c","title":"c"}]}}`
	res := Validate([]byte(noStamp))
	if res.OK {
		t.Fatal("a component-definition without last-modified/oscal-version passed")
	}
	for _, want := range []string{"component-definition.metadata.last-modified", "component-definition.metadata.oscal-version"} {
		found := false
		for _, p := range res.Problems {
			if strings.Contains(p, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing problem about %q in %v", want, res.Problems)
		}
	}

	catalogNoStamp := `{"catalog":{"uuid":"u","metadata":{"title":"t","version":"1"},"controls":[{"id":"c","title":"t"}]}}`
	if res := Validate([]byte(catalogNoStamp)); !res.OK {
		t.Errorf("catalog without a stamp should still pass this structural check: %v", res.Problems)
	}
}
