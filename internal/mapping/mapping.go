// Package mapping evaluates cross-framework mapping rules written in Rego
// against each ISM control. The policy decides, from a control's AU props,
// which framework obligations it satisfies (APRA CPS 234, SOCI CIRMP, PSPF,
// etc.). This is the "one control satisfies several frameworks" step that
// gives the traceability matrix its meaning.
//
// The policy ships in Rego v0 syntax (the form the OPA CLI's `opa check`
// accept), so this package deliberately uses the v0-compatibility `opa/rego`
// entry point rather than `opa/v1/rego` (which defaults to the newer v1
// syntax). The deprecation on that package is accepted trade-off for now:
// converting the shared policy to v1 syntax would change evaluation behaviour
// and lives outside this refactor.
package mapping

import (
	"context"
	"fmt"
	"sort"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/open-policy-agent/opa/rego" // lint:ignore SA1019 v0-compat entry point; see package doc
)

// Mapper holds a compiled Rego policy that maps controls to framework tags.
type Mapper struct {
	query rego.PreparedEvalQuery
}

// New compiles a Rego policy (the package must define a `maps[tag]` rule).
func New(policy string) (*Mapper, error) {
	q, err := rego.New(
		rego.Query("data.au.mapping.maps"),
		rego.Module("au_mapping.rego", policy),
	).PrepareForEval(context.Background())
	if err != nil {
		return nil, fmt.Errorf("compile mapping policy: %w", err)
	}
	return &Mapper{query: q}, nil
}

// FrameworksFor evaluates the policy against one control and returns the
// framework tags it maps to (sorted, deduplicated). An evaluation error is
// returned, not swallowed: a control that fails evaluation must surface rather
// than silently vanish from the matrix.
// shortcut: OPA 1.x's v0-compat evaluator surfaces runtime rule failures as
// undefined, not errors, so this error path is unreachable today; it becomes
// reachable with a stricter evaluator or an eval timeout, when silently
// dropping the control would be the wrong outcome.
func (m *Mapper) FrameworksFor(c oscal.Control) ([]string, error) {
	rs, err := m.query.Eval(context.Background(), rego.EvalInput(map[string]interface{}{
		"control": controlToInput(c),
	}))
	if err != nil {
		return nil, fmt.Errorf("evaluate mapping policy for %s: %w", c.ID, err)
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range rs {
		vals, ok := r.Expressions[0].Value.([]interface{})
		if !ok {
			continue
		}
		for _, v := range vals {
			s, ok := v.(string)
			if !ok || seen[s] {
				continue
			}
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out, nil
}

// All evaluates the policy against every control and returns a map of control
// ID to its framework tags, stopping at the first evaluation error.
func (m *Mapper) All(controls []oscal.Control) (map[string][]string, error) {
	res := make(map[string][]string, len(controls))
	for _, c := range controls {
		fw, err := m.FrameworksFor(c)
		if err != nil {
			return nil, err
		}
		res[c.ID] = fw
	}
	return res, nil
}

func controlToInput(c oscal.Control) map[string]interface{} {
	props := make([]map[string]interface{}, 0, len(c.Props))
	for _, p := range c.Props {
		props = append(props, map[string]interface{}{"name": p.Name, "value": p.Value})
	}
	return map[string]interface{}{"id": c.ID, "props": props}
}
