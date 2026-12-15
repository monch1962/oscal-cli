package main

// step_library_test.go — the wizard's instruction-honesty gate (H2).
//
// The web UI's STEP_LIBRARY (cmd/oscal-cli/webui/index.html) carries the
// per-step instruction cards (description / inputs / outputs). This gate is
// the same discipline as verify-crosswalks in the registry: instructions that
// silently drift from the real CLI flags fail the build instead of shipping a
// misleading card.
//
// It checks, by parsing the embedded index.html:
//  1. every persona step's `lib` id exists in STEP_LIBRARY (no dangling refs);
//  2. every persona step's field key (`k`) is a real flag of that step's verb;
//  3. every STEP_LIBRARY entry has a description.
//
// The flag allowlist per verb is hand-maintained from cmd/oscal-cli/main.go
// flag.NewFlagSet setup — keep it in sync when a verb gains a flag; the gate
// fails the moment a step uses a key that is not in it.

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// readWebUI returns the embedded wizard HTML as a string.
func readWebUI(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("webui/index.html")
	if err != nil {
		t.Fatalf("read webui: %v", err)
	}
	return string(data)
}

// allowedFlags maps each served verb to the flag names its wizard steps may
// reference. Names come from the verb's flag.NewFlagSet + fs.String/Bool in
// main.go. The wizard's field keys are then checked against this set.
var allowedFlags = map[string]map[string]bool{
	"fetch": {"classification": true},
	// profile accepts the single-catalogue fields AND the multi-source pick-set
	// (catalogues[] of {catalog,catalog_id,control_ids} + optional bespoke) the
	// serve handler + wizard "multi-source profile" step speak.
	"profile":      {"catalog": true, "catalog_id": true, "title": true, "version": true, "control_ids": true, "catalogues": true, "bespoke_catalog": true, "bespoke_catalog_id": true, "catalogue_picks": true, "bespoke_pick": true},
	// catalog is the from-scratch authoring verb: title + the picker's control
	// rows (catalog_rows; the picker builds {controls:[...]} for the server).
	"catalog":      {"title": true, "catalog_rows": true},
	"resolve":      {"profile": true, "catalogues": true, "format": true},
	"map":          {"controls": true, "policy": true, "format": true},
	"validate":     {"document": true, "full": true},
	"plan":         {"controls": true, "system": true, "ssp": true, "title": true, "version": true},
	"assess":       {"component_definition": true, "format": true},
	"findings":     {"catalog": true, "system": true, "workbook": true, "title": true, "version": true, "poam": true},
	"rollup":       {"ars": true},
	"trend":        {"old": true, "new": true},
	"stale":        {"ssp": true, "latest": true},
	"report":       {"ar": true, "brand": true, "client": true, "marking": true, "format": true},
	"publish":      {"ar": true, "brand": true, "space": true, "base": true, "title": true},
	"diff":         {"old": true, "new": true},
	"legacy":       {"rows": true, "format": true},
	"ssp":          {"controls": true, "system": true, "title": true, "version": true},
	"components":   {"register": true, "state": true},
	"remediate":    {"poam": true, "workbook": true},
	"componentDef": {"manifest": true, "source": true},
}

// The per-verb endpoint each lib id maps to (for the allowlist key).
var libEndpoint = map[string]string{
	"fetch": "/fetch", "profile": "/profile", "resolve": "/resolve",
	"map": "/map", "validate": "/validate", "plan": "/plan",
	"assess": "/assess", "findings": "/findings", "findingsPoam": "/findings",
	"rollup": "/rollup", "trend": "/trend", "stale": "/stale",
	"report": "/report", "publish": "/publish", "diff": "/diff",
	"legacy": "/legacy", "ssp": "/ssp", "components": "/components",
	"remediate": "/remediate", "componentDef": "/component-def", "catalog": "/catalog",
}

var (
	libKeyRe      = regexp.MustCompile(`\b(lib|k):"([^"]+)"`)
	libDeclRe     = regexp.MustCompile(`(?m)^\s{2}([A-Za-z]+):\s*\{\s*desc:`)
	epRe          = regexp.MustCompile(`ep:"([^"]+)"`)
	hasDescRe     = regexp.MustCompile(`(?m)^\s{2}[A-Za-z]+:\s*\{\s*desc:"[^"]+"`)
	personaStepRe = regexp.MustCompile(`\{\s*t:"[^"]+",\s*lib:"([^"]+)"[^}]*ep:"([^"]+)"([^}]*)\}`)
)

// TestStepLibraryIdsResolve: every persona step's lib id is declared in
// STEP_LIBRARY and every field key is allowed for that step's verb.
func TestStepLibraryIdsResolve(t *testing.T) {
	html := readWebUI(t)

	// Extract declared lib ids from STEP_LIBRARY (lines that start a lib block:
	// two-space indent, name, colon, { desc:"...").
	declared := map[string]bool{}
	for _, m := range libDeclRe.FindAllStringSubmatch(html, -1) {
		declared[m[1]] = true
	}
	t.Logf("STEP_LIBRARY declarations: %d", len(declared))
	for lib, ep := range libEndpoint {
		if ep == "" {
			t.Errorf("lib %q has empty endpoint mapping", lib)
		}
		if !declared[lib] {
			t.Errorf("lib %q referenced but not declared in STEP_LIBRARY", lib)
		}
	}

	// Extract every persona step: lib, ep, then the field keys inside.
	steps := personaStepRe.FindAllStringSubmatch(html, -1)
	t.Logf("persona steps found: %d", len(steps))
	if len(steps) < 25 {
		t.Errorf("suspiciously few persona steps parsed: %d", len(steps))
	}
	fieldKeyRe := regexp.MustCompile(`\{k:"([^"]+)"`)
	for _, m := range steps {
		lib, ep := m[1], m[2]
		if !declared[lib] {
			t.Errorf("step uses undeclared lib %q (%s)", lib, ep)
			continue
		}
		allowKey := lib
		if lib == "findingsPoam" { // same /findings flags; --poam toggles output
			allowKey = "findings"
		}
		allowed := allowedFlags[allowKey]
		for _, f := range fieldKeyRe.FindAllStringSubmatch(m[3], -1) {
			key := f[1]
			if !allowed[key] {
				t.Errorf("step %s (%s): field key %q not in allowedFlags[%q]", lib, ep, key, allowKey)
			}
		}
	}
}

// TestStepLibraryHasDescriptions: every STEP_LIBRARY entry carries a
// description (the W1 requirement — no silent blank cards).
func TestStepLibraryHasDescriptions(t *testing.T) {
	html := readWebUI(t)
	for lib, ep := range libEndpoint {
		if ep == "" {
			continue
		}
		if !hasDescRe.MatchString(html) {
			t.Errorf("lib %q missing : { desc:... } declaration", lib)
			continue
		}
		// confirm the specific lib has a non-empty desc
		re := regexp.MustCompile(`(?m)^\s{2}` + regexp.QuoteMeta(lib) + `:\s*\{\s*desc:"(.+?)",`)
		m := re.FindStringSubmatch(html)
		if m == nil || strings.TrimSpace(m[1]) == "" {
			t.Errorf("lib %q has empty or missing desc", lib)
		}
	}
}

// TestRenderMapRoutesResolve: every lib render entry names a verb that has a
// RENDER_MAP route, uses a well-formed source, and targets a format the
// wizard's POST layer speaks. This closes the "view as document" loop: a
// render listed on a step must actually be reachable, or the button is a
// dead-end (the H2 discipline applied to the render affordance).
func TestRenderMapRoutesResolve(t *testing.T) {
	html := readWebUI(t)

	// The RENDER_MAP keys (verbs with a wired ep).
	renderVerbs := map[string]bool{}
	rm := regexp.MustCompile(`(?s)const RENDER_MAP = \{(.*?)\n\};`)
	rmBody := rm.FindStringSubmatch(html)
	if rmBody == nil {
		t.Fatal("RENDER_MAP not found in webui")
	}
	for _, v := range regexp.MustCompile(`(?m)^\s{2}([A-Za-z]+):\s*\{\s*ep:`).FindAllStringSubmatch(rmBody[1], -1) {
		renderVerbs[v[1]] = true
	}
	t.Logf("RENDER_MAP routes: %d", len(renderVerbs))
	if len(renderVerbs) < 6 {
		t.Errorf("suspiciously few RENDER_MAP routes: %d", len(renderVerbs))
	}

	// Every lib renders[].verb must have a route; source must be well-formed.
	libBody := regexp.MustCompile(`(?s)const STEP_LIBRARY = \{(.*?)\n\};`).FindStringSubmatch(html)
	if libBody == nil {
		t.Fatal("STEP_LIBRARY not found in webui")
	}
	for _, m := range regexp.MustCompile(`renders:\[(.*?)\]\s*\}`).FindAllStringSubmatch(libBody[1], -1) {
		if strings.TrimSpace(m[1]) == "" {
			continue
		}
		for _, r := range regexp.MustCompile(`\{verb:"([^"]+)"[^}]*\}`).FindAllStringSubmatch(m[1], -1) {
			verb := r[1]
			if !renderVerbs[verb] {
				t.Errorf("render verb %q not wired in RENDER_MAP", verb)
			}
		}
		for _, src := range regexp.MustCompile(`source:"([^"]+)"`).FindAllStringSubmatch(m[1], -1) {
			s := src[1]
			if s != "body" && s != "output" && !strings.HasPrefix(s, "field:") {
				t.Errorf("render source %q not well-formed (body|output|field:<k>)", s)
			}
		}
	}
}

// TestWizardLandingPrimer: the Start tab must carry the same one-breath
// OSCAL primer as --help — a newcomer opening the wizard should meet "OSCAL
// is a NIST data format..." and the vocab map before being asked who they are.
func TestWizardLandingPrimer(t *testing.T) {
	html := readWebUI(t)
	for _, phrase := range []string{
		"OSCAL is a NIST data format",
		"control library",
		"audit trail",
		"remediation list",
	} {
		if !strings.Contains(html, phrase) {
			t.Errorf("wizard landing missing primer phrase %q", phrase)
		}
	}
	// The primer must be inside the Start (launch) tab section, before the personas.
	launch := regexp.MustCompile(`(?s)<section id="tab-launch">(.*?)</section>`).FindString(html)
	if !strings.Contains(launch, "OSCAL is a NIST data format") {
		t.Errorf("primer not in the Start tab section")
	}
	if !strings.Contains(launch, "Who are you today?") {
		t.Errorf("Start tab still needs the persona question")
	}
}

// TestWizardPlainTitles: the six-hats jargon findings — a non-OSCAL person
// should not have to parse tool-speak step titles. "Harvest the controls"
// (assess) and "anti-dangling gate" (profile card) are the two flagged;
// asserting their absence and the plain alternatives present keeps them from
// regressing.
func TestWizardPlainTitles(t *testing.T) {
	html := readWebUI(t)
	for _, jargon := range []string{"Harvest the controls", "anti-dangling", "anti-dangling gate"} {
		if strings.Contains(html, jargon) {
			t.Errorf("jargon title %q still present; reword to plain intent", jargon)
		}
	}
	for _, plain := range []string{"Build the assessor workbook", "not actually in the catalogue"} {
		if !strings.Contains(html, plain) {
			t.Errorf("plain title %q missing", plain)
		}
	}
}

// TestWizardClassificationHint: the wizard's classification field should carry
// the same bands hint as --help, so a user isn't guessing the taxonomy.
func TestWizardClassificationHint(t *testing.T) {
	html := readWebUI(t)
	if !strings.Contains(html, "classification bands") {
		t.Errorf("wizard missing classification bands hint")
	}
	if !strings.Contains(html, "TOP_SECRET") {
		t.Errorf("wizard missing the TOP_SECRET band in the classification hint")
	}
}

// TestStepLibraryNeeds: the six-hats finding that several verbs are
// unreachable without artifacts a non-OSCAL person cannot produce (Rego
// policy, IRAP/filled workbook, IaC state, component-definition). Each such
// step must declare a "needs" banner saying what you need and where it comes
// from, so the wizard explains why a step is unreachable instead of silently
// offering it. Libs whose outputs are impossible without an external artifact
// must carry a needs entry with an artefact and a provenance.
func TestStepLibraryNeeds(t *testing.T) {
	html := readWebUI(t)
	// The instruction card must render the banner ("You'll need").
	if !strings.Contains(html, "You'll need") && !strings.Contains(html, "You will need") {
		t.Errorf("instructionsHTML not rendering a prerequisite banner")
	}
	// These libs list renders/inputs that demand an artifact a newcomer cannot
	// fabricate; each must declare a needs: [..] entry with artefact + where.
	needful := []string{"assess", "findings", "remediate", "components", "map", "componentDef"}
	for _, lib := range needful {
		re := regexp.MustCompile(`(?s)` + lib + `:\s*\{.*?needs:\[(.*?)\].*?\}`)
		m := re.FindStringSubmatch(html)
		if m == nil {
			t.Errorf("lib %q has no needs: banner (it needs artifacts a novice can't produce)", lib)
			continue
		}
		if !strings.Contains(m[1], "artefact:") || !strings.Contains(m[1], "from:") {
			t.Errorf("lib %q needs entry must carry artefact + from (provenance), got %q", lib, m[1])
		}
	}
}

// TestWizardGlossary: the six-hats "acronym wall" finding. A non-OSCAL person
// meets ISM, IRAP, POA&M, Rego, Essential Eight and SSP undefined. The wizard
// must carry a GLOSSARY const naming these, and the page must render it (the
// Start-tab primer already covers OSCAL + the four documents; this extends the
// remaining acronyms).
func TestWizardGlossary(t *testing.T) {
	html := readWebUI(t)
	if !strings.Contains(html, "const GLOSSARY") {
		t.Fatalf("wizard missing a GLOSSARY const")
	}
	for _, term := range []string{"ISM", "IRAP", "POA&M", "Rego", "Essential Eight", "SSP"} {
		re := regexp.MustCompile(`(?s)const GLOSSARY[^=]*=\s*\{([^}]*)\}`)
		body := re.FindString(html)
		if body == "" || !strings.Contains(body, `"`+term+`"`) {
			t.Errorf("GLOSSARY missing term %q", term)
		}
	}
	// The glossary must actually be reachable in the UI (rendered into a known
	// container id), not just defined and unused.
	if !strings.Contains(html, "glossary") && !strings.Contains(html, "Glossary") {
		t.Errorf("wizard glossary not wired into the page")
	}
}

// TestWizardPersonaAlias: the persona names assume the Australian role stack
// ("Authorising Officer", "Instance assessor"). Each persona card should carry
// a neutral one-line alias so a non-Australian GRC/DevOps person can still pick
// the right path.
func TestWizardPersonaAlias(t *testing.T) {
	html := readWebUI(t)
	for _, p := range []string{"Architect", "Assessor", "Authorising Officer", "Baseline owner", "DevOps engineer", "Instance assessor"} {
		re := regexp.MustCompile(`(?s)\{ name:"` + regexp.QuoteMeta(p) + `"[^}]*alias:"([^"]+)"`)
		m := re.FindStringSubmatch(html)
		if m == nil || strings.TrimSpace(m[1]) == "" {
			t.Errorf("persona %q missing a non-empty alias field", p)
		}
	}
	// The card render must include the alias, not just define it.
	if !strings.Contains(html, "p.alias") && !strings.Contains(html, "${p.alias}") {
		t.Errorf("persona card render does not include the alias")
	}
}

// TestWizardPersonaRouter: the persona names assume the Australian role stack;
// a newcomer who cannot pick a persona is stuck before the wizard starts. The
// Start tab must offer a plain-language router: a "Not sure which persona"
// trigger, a router-box element, and a recommendPersona() function that maps a
// few plain answers (decide the baseline / assess a system / own it) to a
// persona name.
func TestWizardPersonaRouter(t *testing.T) {
	html := readWebUI(t)
	if !strings.Contains(html, "Not sure which persona") {
		t.Errorf("wizard missing the persona-router trigger")
	}
	if !strings.Contains(html, "router-box") {
		t.Errorf("wizard missing the router box for the suggestion")
	}
	if !strings.Contains(html, "function recommendPersona") {
		t.Errorf("wizard missing recommendPersona()")
	}
	for _, ans := range []string{"\"decide\"", "\"assess\"", "\"own\""} {
		if !strings.Contains(html, ans) {
			t.Errorf("router missing answer mapping %s", ans)
		}
	}
}

// TestWizardCardAbbr: the Start-tab glossary is one hop away; the step cards
// themselves should expand a GLOSSARY acronym inline as an <abbr> on first
// mention, so hovering the term explains it where it is actually used. Assert
// the card-overflow references the glossary when framing a term.
func TestWizardCardAbbr(t *testing.T) {
	html := readWebUI(t)
	if !strings.Contains(html, "<abbr") && !strings.Contains(html, "abbr(") {
		t.Errorf("step cards do not expand acronyms with <abbr>")
	}
	// The expansion helper must be driven by the glossary (not a separate,
	// drifting list): it must reference GLOSSARY.
	if !strings.Contains(html, "GLOSSARY") {
		t.Errorf("card acronym expansion is not driven by the GLOSSARY const")
	}
	if !strings.Contains(html, "title=") {
		t.Errorf("card abbr lacks a title (the definition to show on hover)")
	}
}
