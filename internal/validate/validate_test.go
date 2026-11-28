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
    "metadata": {"title": "Meridian Core Banking", "version": "1.1"},
    "import-profile": {"href": "#ISM_PROTECTED"},
    "system-implementation": {"uuid": "33333333-3333-4333-8333-333333333333", "description": "x"},
    "control-implementation": {
      "description": "Implemented control requirements for meridian-prod.",
      "implemented-requirements": [
        {"control-id": "ism-1405", "description": "centralised event logging"}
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
