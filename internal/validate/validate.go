// Package validate checks that an OSCAL document is conformant. Two checks
// live here:
//
//   - Validate is a structural conformance check against the model fields this
//     toolchain actually reads and writes (catalog, system-security-plan,
//     component-definition, assessment-results): required elements present,
//     non-empty, unique where the model demands it. It is the fast, always-on
//     gate — the contract "oscal-cli emits OSCAL" makes for the shapes it
//     produces.
//   - FullValidate (the CLI's --full) is the strict gate: it runs a document
//     against the pinned NIST OSCAL JSON Schema for its model, so "this is
//     OSCAL" is a reference-schema verdict. It is opt-in because inbound vendor
//     documents routinely omit mandatory metadata (last-modified, oscal-version)
//     and failing every document the tool consumes would be useless.
package validate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/ingest"
)

// Result carries a conformance verdict and, when not OK, the ordered list of
// problems found.
type Result struct {
	Kind     string   `json:"kind"`
	OK       bool     `json:"ok"`
	Problems []string `json:"problems"`
}

// Validate inspects a raw OSCAL document and reports structural problems. The
// result is deterministic: identical inputs always yield identical problem
// text, so the check is safe to run in CI and to diff across runs.
func Validate(data []byte) Result {
	// The first non-space byte decides the framing: an array is the
	// multi-document emission component-def --dir produces for a provider tree,
	// so validate checks every document in it rather than rejecting the
	// container as "not valid JSON".
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] == '[' {
		return validateArray(trimmed)
	}

	res := Result{OK: true, Problems: []string{}}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		res.OK = false
		res.Kind = "unknown"
		res.Problems = append(res.Problems, "document is not valid JSON")
		return res
	}

	// Determine the OSCAL document kind from its top-level object.
	switch {
	case raw["catalog"] != nil:
		res.Kind = "catalog"
		validateCatalog(raw["catalog"], &res)
	case raw["system-security-plan"] != nil:
		res.Kind = "system-security-plan"
		validateSSP(raw["system-security-plan"], &res)
	case raw["component-definition"] != nil:
		res.Kind = "component-definition"
		validateComponentDefinition(raw["component-definition"], &res)
	case raw["assessment-results"] != nil:
		res.Kind = "assessment-results"
		validateAssessmentResults(raw["assessment-results"], &res)
	case raw["assessment-plan"] != nil:
		res.Kind = "assessment-plan"
		validateAssessmentPlan(raw["assessment-plan"], &res)
	case raw["mapping-collection"] != nil:
		res.Kind = "mapping"
		validateMappingCollection(raw["mapping-collection"], &res)
	default:
		res.Kind = "unknown"
		res.OK = false
		res.Problems = append(res.Problems, "top-level object is not a known OSCAL document (need catalog, system-security-plan, component-definition, assessment-plan, assessment-results, or mapping-collection)")
	}
	return res
}

// validateArray checks each document in a JSON array of OSCAL documents and
// aggregates the verdict. Problems are prefixed with the document index so a
// reader can find the offender; the kind is the single shared kind when the
// array is homogeneous, and "multiple" when it is not.
func validateArray(data []byte) Result {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return Result{Kind: "unknown", OK: false, Problems: []string{"document is not valid JSON"}}
	}
	if len(raws) == 0 {
		return Result{Kind: "unknown", OK: false, Problems: []string{"document array is empty"}}
	}
	res := Result{OK: true, Problems: []string{}}
	kinds := map[string]bool{}
	for i, raw := range raws {
		r := Validate(raw)
		kinds[r.Kind] = true
		for _, p := range r.Problems {
			res.Problems = append(res.Problems, fmt.Sprintf("document[%d]: %s", i, p))
		}
		if !r.OK {
			res.OK = false
		}
	}
	ks := make([]string, 0, len(kinds))
	for k := range kinds {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	res.Kind = strings.Join(ks, "+")
	return res
}

// fail appends a problem and flips the verdict.
func fail(res *Result, format string, args ...any) {
	res.OK = false
	res.Problems = append(res.Problems, fmt.Sprintf(format, args...))
}

// requireString checks a field exists and is non-empty.
func requireString(obj map[string]json.RawMessage, field, path string, res *Result) {
	v, ok := obj[field]
	if !ok {
		fail(res, "%s is missing", path)
		return
	}
	var s string
	if err := json.Unmarshal(v, &s); err != nil || s == "" {
		fail(res, "%s must be a non-empty string", path)
	}
}

// requireMetadata validates that obj[field] is an object with non-empty
// `title` and `version`. Both the catalog and the system-security-plan carry a
// metadata block that must satisfy this, so the check is shared.
func requireMetadata(obj map[string]json.RawMessage, field, path string, res *Result) {
	requireMetadataAuthored(obj, field, path, res, false)
}

// requireMetadataAuthored checks a metadata block. authored marks the document
// types this toolchain writes (component-definition, system-security-plan,
// assessment-results): OSCAL requires last-modified and oscal-version on every
// document, and the tool now emits them, so its own gate must not green-tick a
// document the reference implementation rejects. Catalogs are inbound artifacts
// (the ISM mirror ships complete metadata; hand-built fixtures may not), so they
// stay on the looser check.
func requireMetadataAuthored(obj map[string]json.RawMessage, field, path string, res *Result, authored bool) {
	raw, ok := obj[field]
	if !ok {
		fail(res, "%s is missing", path)
		return
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		fail(res, "%s is not an object", path)
		return
	}
	requireString(m, "title", path+".title", res)
	requireString(m, "version", path+".version", res)
	if !authored {
		return
	}
	requireString(m, "last-modified", path+".last-modified", res)
	requireString(m, "oscal-version", path+".oscal-version", res)
}

func validateCatalog(raw json.RawMessage, res *Result) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		fail(res, "catalog is not an object")
		return
	}
	requireString(obj, "uuid", "catalog.uuid", res)
	requireMetadata(obj, "metadata", "catalog.metadata", res)

	// Controls may be a flat `controls` array OR nested `groups` (or both), as
	// the real ISM ships. Reuse the ingest layer so the validator accepts
	// exactly the shapes the pipeline consumes.
	cat, err := ingest.CatalogFromBytes([]byte(`{"catalog":` + string(raw) + `}`))
	if err != nil {
		fail(res, "catalog does not parse (controls/groups): %v", err)
		return
	}
	controls := cat.Catalog.Controls
	if len(controls) == 0 {
		fail(res, "catalog has no controls (flat array or nested groups)")
	}
	seen := map[string]bool{}
	for i, c := range controls {
		path := fmt.Sprintf("catalog control[%d].id", i)
		if c.ID == "" {
			fail(res, "%s is empty", path)
		} else if seen[c.ID] {
			fail(res, "control id %q is a duplicate", c.ID)
		}
		seen[c.ID] = true
		if c.Title == "" {
			fail(res, "catalog control[%d] (%s).title is empty", i, c.ID)
		}
	}
}

func validateSSP(raw json.RawMessage, res *Result) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		fail(res, "system-security-plan is not an object")
		return
	}
	requireString(obj, "uuid", "system-security-plan.uuid", res)
	requireMetadataAuthored(obj, "metadata", "system-security-plan.metadata", res, true)

	imp, ok := obj["import-profile"]
	if !ok {
		fail(res, "system-security-plan.import-profile is missing")
	} else {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(imp, &m); err != nil {
			fail(res, "system-security-plan.import-profile is not an object")
		} else {
			requireString(m, "href", "system-security-plan.import-profile.href", res)
		}
	}

	ci, ok := obj["control-implementation"]
	if !ok {
		fail(res, "system-security-plan.control-implementation is missing")
		return
	}
	var cim map[string]json.RawMessage
	if err := json.Unmarshal(ci, &cim); err != nil {
		fail(res, "system-security-plan.control-implementation is not an object")
		return
	}
	reqsRaw, ok := cim["implemented-requirements"]
	if !ok {
		fail(res, "system-security-plan.control-implementation.implemented-requirements is missing")
		return
	}
	var reqs []map[string]json.RawMessage
	if err := json.Unmarshal(reqsRaw, &reqs); err != nil {
		fail(res, "system-security-plan.control-implementation.implemented-requirements is not an array")
		return
	}
	if len(reqs) == 0 {
		fail(res, "system-security-plan.control-implementation.implemented-requirements is empty")
		return
	}
	for i, r := range reqs {
		requireString(r, "uuid", fmt.Sprintf("implemented-requirements[%d].uuid", i), res)
		requireString(r, "control-id", fmt.Sprintf("implemented-requirements[%d].control-id", i), res)
	}
}

func validateComponentDefinition(raw json.RawMessage, res *Result) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		fail(res, "component-definition is not an object")
		return
	}
	requireString(obj, "uuid", "component-definition.uuid", res)
	requireMetadataAuthored(obj, "metadata", "component-definition.metadata", res, true)

	compsRaw, ok := obj["components"]
	if !ok {
		fail(res, "component-definition.components is missing")
		return
	}
	var comps []map[string]json.RawMessage
	if err := json.Unmarshal(compsRaw, &comps); err != nil {
		fail(res, "component-definition.components is not an array")
		return
	}
	if len(comps) == 0 {
		fail(res, "component-definition.components is empty")
		return
	}
	for i, c := range comps {
		path := fmt.Sprintf("components[%d]", i)
		requireString(c, "uuid", "component-definition."+path+".uuid", res)
		requireString(c, "title", "component-definition."+path+".title", res)
	}
}

// validateAssessmentPlan checks the authored plan: identity, complete metadata
// (it is an authored type, so the strict rule applies), the system plan it
// imports, and a non-empty scope.
func validateAssessmentPlan(raw json.RawMessage, res *Result) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		fail(res, "assessment-plan is not an object")
		return
	}
	requireString(obj, "uuid", "assessment-plan.uuid", res)
	requireMetadataAuthored(obj, "metadata", "assessment-plan.metadata", res, true)
	if imp, ok := obj["import-ssp"]; !ok {
		fail(res, "assessment-plan.import-ssp is missing")
	} else {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(imp, &m); err != nil {
			fail(res, "assessment-plan.import-ssp is not an object")
		} else if len(m["href"]) == 0 {
			fail(res, "assessment-plan.import-ssp.href is missing")
		}
	}
	rc, ok := obj["reviewed-controls"]
	if !ok {
		fail(res, "assessment-plan.reviewed-controls is missing")
		return
	}
	var rcm map[string]json.RawMessage
	if err := json.Unmarshal(rc, &rcm); err != nil {
		fail(res, "assessment-plan.reviewed-controls is not an object")
		return
	}
	if len(rcm["control-selections"]) == 0 {
		fail(res, "assessment-plan.reviewed-controls.control-selections is missing")
	}
}

func validateAssessmentResults(raw json.RawMessage, res *Result) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		fail(res, "assessment-results is not an object")
		return
	}
	requireString(obj, "uuid", "assessment-results.uuid", res)
	requireMetadataAuthored(obj, "metadata", "assessment-results.metadata", res, true)
	if imp, ok := obj["import-ap"]; !ok {
		fail(res, "assessment-results.import-ap is missing")
	} else {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(imp, &m); err != nil {
			fail(res, "assessment-results.import-ap is not an object")
		} else {
			requireString(m, "href", "assessment-results.import-ap.href", res)
		}
	}

	resRaw, ok := obj["results"]
	if !ok {
		fail(res, "assessment-results.results is missing")
		return
	}
	var results []map[string]json.RawMessage
	if err := json.Unmarshal(resRaw, &results); err != nil {
		fail(res, "assessment-results.results is not an array")
		return
	}
	if len(results) == 0 {
		fail(res, "assessment-results.results is empty")
		return
	}
	for ri, r := range results {
		base := fmt.Sprintf("assessment-results.results[%d]", ri)
		requireString(r, "uuid", base+".uuid", res)
		requireString(r, "title", base+".title", res)
		requireString(r, "description", base+".description", res)
		requireString(r, "start", base+".start", res)
		if _, ok := r["reviewed-controls"]; !ok {
			fail(res, "%s.reviewed-controls is missing", base)
		}
		fRaw, ok := r["findings"]
		if !ok {
			// Findings are optional: a result with no determination recorded has
			// none, and the scope is still carried by reviewed-controls.
			continue
		}
		var findings []map[string]json.RawMessage
		if err := json.Unmarshal(fRaw, &findings); err != nil {
			fail(res, "%s.findings is not an array", base)
			continue
		}
		for fi, f := range findings {
			fb := fmt.Sprintf("%s.findings[%d]", base, fi)
			requireString(f, "uuid", fb+".uuid", res)
			requireString(f, "title", fb+".title", res)
			requireString(f, "description", fb+".description", res)
			tRaw, ok := f["target"]
			if !ok {
				fail(res, "%s.target is missing", fb)
				continue
			}
			var t map[string]json.RawMessage
			if err := json.Unmarshal(tRaw, &t); err != nil {
				fail(res, "%s.target is not an object", fb)
				continue
			}
			requireString(t, "type", fb+".target.type", res)
			requireString(t, "target-id", fb+".target.target-id", res)
		}
	}
}

// validateMappingCollection checks the OSCAL Mapping model structure: identity,
// complete metadata, provenance, and a non-empty mappings array. The Mapping
// model is authored by this tool (the `map --format oscal` overlay), so the
// strict metadata rule applies.
func validateMappingCollection(raw json.RawMessage, res *Result) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		fail(res, "mapping-collection is not an object")
		return
	}
	requireString(obj, "uuid", "mapping-collection.uuid", res)
	requireMetadataAuthored(obj, "metadata", "mapping-collection.metadata", res, true)
	if _, ok := obj["provenance"]; !ok {
		fail(res, "mapping-collection.provenance is missing")
	}
	msRaw, ok := obj["mappings"]
	if !ok {
		fail(res, "mapping-collection.mappings is missing")
		return
	}
	var ms []map[string]json.RawMessage
	if err := json.Unmarshal(msRaw, &ms); err != nil {
		fail(res, "mapping-collection.mappings is not an array")
		return
	}
	if len(ms) == 0 {
		fail(res, "mapping-collection.mappings is empty")
		return
	}
	for i, m := range ms {
		base := fmt.Sprintf("mapping-collection.mappings[%d]", i)
		requireString(m, "uuid", base+".uuid", res)
		if _, ok := m["maps"]; !ok {
			fail(res, "%s.maps is missing", base)
		}
	}
}

// ProblemsText renders the problems as stable, sorted lines (empty means OK).
func ProblemsText(res Result) (string, error) {
	if res.OK {
		return "", nil
	}
	sorted := append([]string(nil), res.Problems...)
	sort.Strings(sorted)
	var out string
	for _, p := range sorted {
		out += p + "\n"
	}
	return out, nil
}

// ProblemsJSON renders the full result as indented JSON.
func ProblemsJSON(res Result) ([]byte, error) {
	return json.MarshalIndent(res, "", "  ")
}
