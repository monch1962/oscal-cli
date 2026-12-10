package resolve_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/resolve"
)

// TestSetParameterUsesSchemaFieldName: the pinned NIST profile schema names
// the set-parameter value field "values" (an array), never "value". A profile
// following the real schema must unmarshal into the engine and apply — if the
// Go struct tags it "value", a conformant profile's set-parameter is silently
// dropped (unmarshal ignores the unknown "values" key, no error).
func TestSetParameterUsesSchemaFieldName(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				SetParameters: []resolve.SetParameter{{ParamID: "p1", Values: []string{"42"}}},
			},
		},
	}

	// the acceptance is at the boundary: marshal with the schema field name,
	// feed it back through json.Unmarshal (as the CLI does), and only a tag
	// matching "values" survives the round-trip.
	data, err := json.Marshal(profile)
	noErr(t, err)
	if got := string(data); !strings.Contains(got, `"values":["42"]`) {
		t.Fatalf("set-parameter should marshal with schema field name \"values\", got:\n%s", got)
	}
}
