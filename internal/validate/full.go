package validate

// FullValidate runs a document against the pinned NIST OSCAL JSON Schema for
// its model. Where Validate (structure) checks the shape this tool reads and
// writes, FullValidate answers "is this actually OSCAL" against the reference
// schema — the strictest usable gate, and the one a regulator's reviewer
// reads. It is deliberately a separate opt-in (the CLI's --full): inbound
// vendor documents routinely omit the mandatory metadata fields (e.g.
// last-modified), and failing every document the tool consumes would be
// useless rather than honest.

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/xeipuuv/gojsonschema"
)

//go:embed schemas/*.json
var schemaFS embed.FS

// schemaForKind returns the pinned NIST JSON Schema bytes for an OSCAL model
// root key, or an error naming the missing schema.
func schemaForKind(kind string) ([]byte, error) {
	name := mapKindToSchema[kind]
	if name == "" {
		return nil, fmt.Errorf("no pinned NIST JSON Schema for OSCAL kind %q", kind)
	}
	data, err := schemaFS.ReadFile("schemas/" + name)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// mapKindToSchema binds an OSCAL document root key to the embedded schema file
// name. It mirrors the roots Validate().switch recognises, so the strict check
// covers exactly the models the tool consumes and emits.
var mapKindToSchema = map[string]string{
	"catalog":                       "oscal_catalog.json",
	"profile":                       "oscal_profile.json",
	"system-security-plan":          "oscal_ssp.json",
	"component-definition":          "oscal_component_schema.json",
	"assessment-plan":               "oscal_assessment-plan.json",
	"assessment-results":            "oscal_assessment-results.json",
	"plan-of-action-and-milestones": "oscal_poam.json",
	"mapping":                       "oscal_mapping.json",
}

// FullValidate checks a raw OSCAL document against the NIST JSON Schema for
// its model. The result is deterministic: identical input always yields the
// same sorted problem list. An unknown model is a problem, not a silent pass —
// a "conformant" verdict must not ride on not knowing what the document is.
func FullValidate(data []byte) Result {
	res := Result{OK: true, Problems: []string{}}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Result{Kind: "unknown", OK: false, Problems: []string{"document is not valid JSON"}}
	}
	kind := detectKind(raw)
	if kind == "unknown" {
		return Result{Kind: "unknown", OK: false,
			Problems: []string{"top-level object is not a known OSCAL document (need catalog, profile, system-security-plan, component-definition, assessment-plan, assessment-results, plan-of-action-and-milestones, or mapping)"}}
	}
	res.Kind = kind

	schemaData, err := schemaForKind(kind)
	if err != nil {
		res.OK = false
		res.Problems = append(res.Problems, err.Error())
		return res
	}

	result, err := gojsonschema.Validate(
		gojsonschema.NewBytesLoader(schemaData),
		gojsonschema.NewBytesLoader(data),
	)
	if err != nil {
		// The schema failed to compile or load: an infrastructure failure, not
		// a document problem. Fail closed — never report conformant because we
		// could not actually check.
		res.OK = false
		res.Problems = append(res.Problems, fmt.Sprintf("schema validation failed to run: %v", err))
		return res
	}

	if result.Valid() {
		return res
	}
	res.OK = false
	for _, err := range result.Errors() {
		res.Problems = append(res.Problems, fmt.Sprintf("%s: %s", err.Field(), err.Description()))
	}
	sort.Strings(res.Problems)
	return res
}

// detectKind reads the OSCAL document root key. It is shared intent with
// Validate's switch, expressed here so FullValidate can name the kind before
// picking a schema. The Mapping model's key is "mapping-collection"; it maps
// to the kind "mapping" whose schema this package embeds.
func detectKind(raw map[string]json.RawMessage) string {
	for _, k := range []string{
		"catalog", "profile", "system-security-plan", "component-definition",
		"assessment-plan", "assessment-results", "plan-of-action-and-milestones",
		"mapping", "mapping-collection",
	} {
		if _, ok := raw[k]; ok {
			if k == "mapping-collection" {
				return "mapping"
			}
			return k
		}
	}
	return "unknown"
}
