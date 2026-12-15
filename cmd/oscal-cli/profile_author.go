package main

// Profile authoring — the author half of the author↔resolve symmetry. resolve
// consumes a profile; author builds one from a catalogue and a control pick
// list. The emitted profile imports the catalogue by basename (a sibling that
// resolves relative to the profile's directory) and selects exactly the
// requested controls, so resolve and author round-trip.
//
// Every requested control id must exist in the referenced catalogue — the
// anti-dangling gate. A profile that names control ids the catalogue does not
// carry is a broken profile, and authoring fails loudly rather than emitting
// one.

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/ingest"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// bespokeControl is one typed organisation-specific control — the raw input
// of the wizard's "type controls directly" path and its from-scratch sibling,
// shared by the CLI's --bespoke-controls flag, the /profile and /catalog
// fields, and the webui, so all surfaces agree on the shape. Prose is the
// control's actual statement text; when present it becomes the control's
// statement part, so an authored catalog carries real content, not a stub.
type bespokeControl struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Prose string `json:"prose,omitempty"`
}

// catalogFromControls builds a real, schema-valid OSCAL catalog document from
// a typed control list. The uuid is derived deterministically from the
// workspace id (the same seed always yields the same uuid), so the same typed
// controls round-trip byte-for-byte and the catalogue is a legal, resolvable
// companion for a profile. This is the builder the wizard's "type controls
// directly" path, the CLI's --bespoke-controls, the /catalog route, and the
// from-scratch catalog verb all share, so the statement-prose behaviour can
// never drift across surfaces. (Named catalogFromControls to distinguish it
// from serve.go's catalogDoc, which decodes a raw document.)
func catalogFromControls(seed, title string, controls []bespokeControl) ([]byte, error) {
	if seed == "" {
		seed = "bespoke"
	}
	if title == "" {
		title = "Bespoke controls"
	}
	// oscalmeta stamps the model version and a deterministic last-modified,
	// the fields OSCAL requires on metadata and the full validator rejects
	// when absent. oscalmeta.Metadata and oscal.Metadata carry the same fields;
	// map the stamped one into the catalogue's type.
	md := oscalmeta.NewMetadata(title, "1", "")
	field := oscal.CatalogField{
		UUID: oscal.DeriveUUID("bespoke", seed),
		Metadata: oscal.Metadata{
			Title:        md.Title,
			Version:      md.Version,
			LastModified: md.LastModified,
			OscalVersion: md.OscalVersion,
			Props:        md.Props,
		},
	}
	for _, ctl := range controls {
		if ctl.ID == "" {
			return nil, fmt.Errorf("bespoke control needs an id")
		}
		c := oscal.Control{ID: ctl.ID, Title: ctl.Title}
		// Prose becomes a real statement part (name == "statement"), the OSCAL
		// home for a control's normative text. An empty statement would be a
		// stub, so no prose means no parts at all.
		if strings.TrimSpace(ctl.Prose) != "" {
			c.Parts = []oscal.Part{{Name: "statement", Prose: ctl.Prose}}
		}
		field.Controls = append(field.Controls, c)
	}
	doc := struct {
		Catalog oscal.CatalogField `json:"catalog"`
	}{Catalog: field}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ProfileOptions are the inputs to profileAuthor.
type ProfileOptions struct {
	Catalog    string   // path to the source catalogue (JSON)
	CatalogID  string   // href the profile's import marks the catalogue by; empty -> basename of Catalog
	Title      string   // profile title
	Version    string   // profile version
	ControlIDs []string // the controls the profile selects (with-ids)
}

// profileAuthor builds a zero-touch OSCAL profile from a catalogue file and a
// control pick list, returning the profile document bytes.
func profileAuthor(opts ProfileOptions) ([]byte, error) {
	data, err := os.ReadFile(opts.Catalog)
	if err != nil {
		return nil, fmt.Errorf("read catalogue: %w", err)
	}
	return profileAuthorFromBytes(data, opts)
}

// profileAuthorFromBytes builds the profile from an already-loaded catalogue
// document. Both the CLI (after ReadFile) and the HTTP surface (a document in
// the request body) hand their catalogue in here; the anti-dangling gate and
// the OSCAL emission live in this one place so the two surfaces cannot drift.
func profileAuthorFromBytes(data []byte, opts ProfileOptions) ([]byte, error) {
	cat, err := ingest.CatalogFromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("parse catalogue: %w", err)
	}

	// Index the catalogue's flat control ids (nested groups already flattened
	// by ingest) so a dangling pick is caught before the profile is emitted.
	available := map[string]bool{}
	for _, c := range cat.Catalog.Controls {
		available[c.ID] = true
	}
	var dangling []string
	for _, id := range opts.ControlIDs {
		if !available[id] {
			dangling = append(dangling, id)
		}
	}
	if len(dangling) > 0 {
		sort.Strings(dangling)
		return nil, fmt.Errorf("selected control(s) not in catalogue %s: %s", opts.Catalog, joinQuoted(dangling))
	}

	// The profile import marks the catalogue. The CLI writes the basename so
	// the same file tree resolve and author can round-trip; the HTTP surface
	// writes the workspace catalogue id the caller chose.
	href := opts.CatalogID
	if href == "" {
		href = filepath.Base(opts.Catalog)
	}
	return emitProfile(opts.Title, opts.Version, []resolveProfileImport{{
		Href: href,
		IncludeControls: []resolveProfileSelect{{
			WithIDs: opts.ControlIDs,
		}},
	}}, nil)
}

// CataloguePick is one catalogue a multi-source profile imports, with the
// controls to select from it. Data is the catalogue document bytes; Href is
// the import href the profile marks the catalogue by (the basename on the CLI,
// the workspace catalogue id over HTTP). Path is the CLI-only source to read
// when Data is not already loaded.
type CataloguePick struct {
	Path       string   // CLI: path to the catalogue JSON to read
	Href       string   // the import href (basename from Path, or a workspace id)
	Data       []byte   // the loaded catalogue document bytes
	ControlIDs []string // controls to select from this catalogue (with-ids)
}

// BespokePick is the optional companion catalogue holding organisation-specific
// (bespoke) controls. It is imported as an extra source and ALL its controls
// are selected, giving "additional bespoke controls" a legal, resolvable home.
type BespokePick struct {
	Path string // CLI: path to the bespoke catalogue JSON to read
	Href string // the import href for the bespoke catalogue
	Data []byte // the loaded bespoke catalogue document bytes
}

// ProfilePicks is the multi-catalogue authoring input: the profile identity
// plus the ordered catalogue pick-set and an optional bespoke catalogue. This
// is the wizard's phase-1 model — the user selects catalogues, then controls,
// then adds bespoke controls.
type ProfilePicks struct {
	Title      string
	Version    string
	Catalogues []CataloguePick
	Bespoke    *BespokePick
}

// profileAuthorMulti builds an OSCAL profile from several catalogues (each
// with its own control pick) and, optionally, a bespoke (companion) catalogue
// whose controls are all included. Each catalogue becomes one import in pick
// order; a bespoke catalogue becomes a final import selecting all its controls.
// With more than one source, a merge.custom is added (NIST insert-controls
// form) naming a group per source, so resolve groups the assessed list exactly
// as the wizard showed the sources. This is the CLI face: it reads each
// catalogue from disk, then hands the loaded bytes to the shared writer.
func profileAuthorMulti(picks ProfilePicks) ([]byte, error) {
	for i := range picks.Catalogues {
		p := &picks.Catalogues[i]
		if p.Data == nil && p.Path != "" {
			data, err := os.ReadFile(p.Path)
			if err != nil {
				return nil, fmt.Errorf("read catalogue %d: %w", i+1, err)
			}
			p.Data = data
			p.Href = filepath.Base(p.Path)
		}
	}
	if picks.Bespoke != nil && picks.Bespoke.Data == nil && picks.Bespoke.Path != "" {
		data, err := os.ReadFile(picks.Bespoke.Path)
		if err != nil {
			return nil, fmt.Errorf("read bespoke catalogue: %w", err)
		}
		picks.Bespoke.Data = data
		picks.Bespoke.Href = filepath.Base(picks.Bespoke.Path)
	}
	return profileAuthorMultiFromBytes(picks)
}

// validatePicks indexes a catalogue's flat control ids and returns the pick
// list, failing loudly on any id the catalogue does not carry.
func validatePicks(data []byte, path string, ids []string) ([]string, error) {
	cat, err := ingest.CatalogFromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("parse catalogue %s: %w", path, err)
	}
	available := map[string]bool{}
	for _, c := range cat.Catalog.Controls {
		available[c.ID] = true
	}
	var dangling []string
	for _, id := range ids {
		if !available[id] {
			dangling = append(dangling, id)
		}
	}
	if len(dangling) > 0 {
		sort.Strings(dangling)
		return nil, fmt.Errorf("selected control(s) not in catalogue %s: %s", path, joinQuoted(dangling))
	}
	return ids, nil
}

// allControlIDs returns every flat control id in a catalogue document.
func allControlIDs(data []byte, path string) ([]string, error) {
	cat, err := ingest.CatalogFromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("parse catalogue %s: %w", path, err)
	}
	ids := make([]string, 0, len(cat.Catalog.Controls))
	for _, c := range cat.Catalog.Controls {
		ids = append(ids, c.ID)
	}
	return ids, nil
}

// groupsFor builds a merge.custom group per import, in import order. A group
// id is a slug of the import basename; its insert-controls (NIST form,
// select-control-by-id) carries that import's with-ids, so resolve's
// mergeCustom places each control into the source group it came from — and the
// emitted profile validates against the pinned NIST profile schema (a bare
// with-ids on a custom group is not schema-legal).
func groupsFor(imports []resolveProfileImport) []resolveProfileMergeGroup {
	groups := make([]resolveProfileMergeGroup, 0, len(imports))
	for _, imp := range imports {
		var withIDS []string
		for _, sel := range imp.IncludeControls {
			withIDS = append(withIDS, sel.WithIDs...)
		}
		groups = append(groups, resolveProfileMergeGroup{
			ID:    slugID(imp.Href),
			Title: imp.Href,
			InsertControls: []resolveProfileInsertControls{{
				IncludeControls: []resolveProfileSelect{{WithIDs: withIDS}},
			}},
		})
	}
	return groups
}

// slugID turns an import basename into a safe group id (alphanumeric, '-', '_').
func slugID(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "group"
	}
	return s
}

// profileAuthorMultiFromBytes builds a multi-catalogue profile from documents
// already in memory (the HTTP surface, where a request carries catalogues in
// the body rather than as filesystem paths). Each pick's Href is the workspace
// catalogue id the caller chose; the bespoke catalogue gets its own id. This is
// the HTTP twin of profileAuthorMulti so the two surfaces cannot drift.
func profileAuthorMultiFromBytes(picks ProfilePicks) ([]byte, error) {
	var imports []resolveProfileImport
	sources := 0
	addImport := func(href string, ids []string) {
		imports = append(imports, resolveProfileImport{
			Href: href,
			IncludeControls: []resolveProfileSelect{{
				WithIDs: ids,
			}},
		})
		sources++
	}

	for _, pick := range picks.Catalogues {
		ids := pick.ControlIDs
		var err error
		if len(ids) == 0 {
			if ids, err = allControlIDs(pick.Data, pick.Path); err != nil {
				return nil, err
			}
		} else if ids, err = validatePicks(pick.Data, pick.Path, ids); err != nil {
			return nil, err
		}
		href := pick.Href // the import href the caller chose
		if href == "" {
			href = pick.Path
		}
		addImport(href, ids)
	}

	if picks.Bespoke != nil {
		ids, err := allControlIDs(picks.Bespoke.Data, picks.Bespoke.Path)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("bespoke catalogue has no controls")
		}
		href := picks.Bespoke.Href
		if href == "" {
			href = picks.Bespoke.Path
		}
		addImport(href, ids)
	}

	if len(imports) == 0 {
		return nil, fmt.Errorf("profile needs at least one catalogue to import")
	}

	var merge *resolveProfileMerge
	if sources > 1 {
		merge = &resolveProfileMerge{Custom: resolveProfileMergeCustom{
			Groups: groupsFor(imports),
		}}
	}
	return emitProfile(picks.Title, picks.Version, imports, merge)
}

// emitProfile encodes a profile document from its identity, imports, and an
// optional merge directive. It is the single writer for both the single- and
// multi-catalogue authoring paths.
func emitProfile(title, version string, imports []resolveProfileImport, merge *resolveProfileMerge) ([]byte, error) {
	stamp, err := oscalmeta.Resolve("")
	if err != nil {
		return nil, err
	}
	doc := resolveProfile{
		Profile: resolveProfileBody{
			UUID:     oscal.DeriveUUID("profile", title, version),
			Metadata: resolveProfileMetadata{Title: title, Version: version, LastModified: stamp.LastModified, OscalVersion: oscalmeta.OscalVersion},
			Imports:  imports,
			Merge:    merge,
		},
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func joinQuoted(xs []string) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += ", "
		}
		s += fmt.Sprintf("%q", x)
	}
	return s
}

// cmdProfile authors an OSCAL profile from a catalogue and a control pick list:
// the author half of the author↔resolve symmetry. It emits a JSON profile to
// stdout (or --out), importing the catalogue by basename and selecting exactly
// the requested controls, failing loudly on a control the catalogue does not
// carry.
func cmdProfile(args []string) {
	fs := flag.NewFlagSet("profile", flag.ExitOnError)
	catalog := fs.String("catalog", "", "path to the source catalogue (JSON) [single-catalogue mode]")
	out := fs.String("out", "", "write the profile here instead of stdout")
	title := fs.String("title", "", "profile title")
	version := fs.String("version", "", "profile version")
	ids := fs.String("controls", "", "comma-separated control ids to select [single-catalogue mode]")
	var imports multiImportValue
	fs.Var(&imports, "import", "catalogue to import, CATA[:ids] — repeatable for multi-catalogue mode (ids: comma-separated control ids, or all when omitted)")
	bespoke := fs.String("bespoke", "", "path to a bespoke (companion) catalogue; all its controls are selected [multi-catalogue mode]")
	bespokeControls := fs.String("bespoke-controls", "", "typed bespoke controls, \"ID:Title,ID:Title,…\" — built into a sibling companion catalogue [multi-catalogue mode]")
	_ = fs.Parse(args)

	require(*title != "", fs)
	require(*version != "", fs)

	// Multi-catalogue mode when any --import is given: each becomes one import,
	// optionally plus a bespoke catalogue. The anti-dangling gate applies per
	// catalogue.
	if len(imports) > 0 {
		var picks ProfilePicks
		picks.Title = *title
		picks.Version = *version
		for _, imp := range imports {
			path, ids := splitImportSpec(imp)
			picks.Catalogues = append(picks.Catalogues, CataloguePick{Path: path, ControlIDs: ids})
		}
		switch {
		case *bespoke != "":
			picks.Bespoke = &BespokePick{Path: *bespoke}
		case *bespokeControls != "":
			// Typed bespoke controls: build the companion catalogue from the
			// "ID:Title,…" list, write it beside the profile (or cwd when the
			// profile goes to stdout) so the authored profile still resolves,
			// and import it by basename.
			controls, err := parseBespokeControls(*bespokeControls)
			if err != nil {
				fatal(err)
			}
			doc, err := catalogFromControls("bespoke", "", controls)
			if err != nil {
				fatal(err)
			}
			dir := "."
			if *out != "" {
				dir = filepath.Dir(*out)
			}
			href := "bespoke.catalog.json"
			if err := os.WriteFile(filepath.Join(dir, href), doc, 0o644); err != nil {
				fatal(fmt.Errorf("write bespoke catalogue: %w", err))
			}
			picks.Bespoke = &BespokePick{Href: href, Path: filepath.Join(dir, href)}
		}
		data, err := profileAuthorMulti(picks)
		if err != nil {
			fatal(err)
		}
		writeProfileOut(*out, data)
		return
	}

	// Single-catalogue mode (legacy): one --catalog + --controls.
	require(*catalog != "", fs)
	var controlIDs []string
	if *ids != "" {
		for _, id := range strings.Split(*ids, ",") {
			if id = strings.TrimSpace(id); id != "" {
				controlIDs = append(controlIDs, id)
			}
		}
	}
	if len(controlIDs) == 0 {
		fatal(fmt.Errorf("profile: --controls must name at least one control id"))
	}

	data, err := profileAuthor(ProfileOptions{
		Catalog:    *catalog,
		Title:      *title,
		Version:    *version,
		ControlIDs: controlIDs,
	})
	if err != nil {
		fatal(err)
	}
	writeProfileOut(*out, data)
}

// multiImportValue collects repeated --import flags.
type multiImportValue []string

func (m *multiImportValue) String() string { return strings.Join(*m, ",") }
func (m *multiImportValue) Set(s string) error {
	*m = append(*m, s)
	return nil
}

// cmdCatalog is the from-scratch authoring verb: a plain TSV or JSON list of
// controls becomes a schema-valid OSCAL catalog. It is the workflow the wizard
// serves in a browser — "I have my controls, give me the catalogue" — exposed
// on the command line so the same action is scriptable and reproducible.
func cmdCatalog(args []string) {
	fs := flag.NewFlagSet("catalog", flag.ExitOnError)
	file := fs.String("file", "", "path to controls: TSV (id<TAB>title<TAB>statement per line) or JSON array")
	title := fs.String("title", "", "catalog metadata.title")
	seed := fs.String("seed", "", "deterministic uuid seed (optional)")
	out := fs.String("out", "", "output path (default stdout)")
	if err := fs.Parse(args); err != nil {
		fatal(err)
	}
	require(*file != "", fs)

	var err error
	var data []byte
	if *file == "-" {
		// "-" reads the controls from stdin, so the wizard's CLI echo
		// ("oscal-cli catalog --file -") is actually runnable: paste the TSV in.
		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			fatal(fmt.Errorf("read controls: %w", err))
		}
	} else {
		data, err = os.ReadFile(*file)
		if err != nil {
			fatal(fmt.Errorf("read controls: %w", err))
		}
	}
	var controls []bespokeControl
	if len(bytes.TrimSpace(data)) > 0 && bytes.TrimSpace(data)[0] == '[' {
		if err := json.Unmarshal(data, &controls); err != nil {
			fatal(fmt.Errorf("parse controls JSON: %w", err))
		}
	} else {
		controls, err = parseControlsTSV(data)
		if err != nil {
			fatal(err)
		}
	}
	doc, err := catalogFromControls(*seed, *title, controls)
	if err != nil {
		fatal(err)
	}
	writeProfileOut(*out, doc)
}

// parseControlsTSV reads id<TAB>title<TAB>statement lines. A shorter line is a
// control with an id and title but no statement (fine); an empty id is a hard
// error, because a catalog of unnamed controls is not a catalog. Blank lines
// are skipped so a trailing newline cannot break an otherwise valid file.
func parseControlsTSV(data []byte) ([]bespokeControl, error) {
	var out []bespokeControl
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		line = strings.TrimRight(line, "\r")
		cols := strings.Split(line, "	")
		id := strings.TrimSpace(cols[0])
		if id == "" {
			return nil, fmt.Errorf("controls line has no id: %q", line)
		}
		title := ""
		if len(cols) > 1 {
			title = strings.TrimSpace(cols[1])
		}
		prose := ""
		if len(cols) > 2 {
			// a statement may itself contain spaces, but TSV columns are
			// tab-delimited — so rejoin any extra columns after the title
			prose = strings.TrimSpace(strings.Join(cols[2:], "	"))
		}
		out = append(out, bespokeControl{ID: id, Title: title, Prose: prose})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no controls found in %d bytes", len(data))
	}
	return out, nil
}

// parseBespokeControls turns a "ID:Title,ID:Title,…" flag value into the typed
// bespoke-control list. A bare "ID" (no title) is allowed; a missing id is an
// error, so a typo cannot silently author an empty catalog.
func parseBespokeControls(spec string) ([]bespokeControl, error) {
	var out []bespokeControl
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, title := part, ""
		if i := strings.Index(part, ":"); i >= 0 {
			id, title = strings.TrimSpace(part[:i]), strings.TrimSpace(part[i+1:])
		}
		if id == "" {
			return nil, fmt.Errorf("bespoke control %q has no id (use ID:Title)", part)
		}
		out = append(out, bespokeControl{ID: id, Title: title})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("bespoke-controls needs at least one ID:Title entry")
	}
	return out, nil
}

// splitImportSpec parses "CATA[:ids]" into the catalogue path and a control id
// list (empty when no ids — meaning "all controls", which the multi engine
// resolves by selecting every id the catalogue carries).
func splitImportSpec(spec string) (path string, ids []string) {
	if i := strings.Index(spec, ":"); i >= 0 {
		path = strings.TrimSpace(spec[:i])
		for _, id := range strings.Split(spec[i+1:], ",") {
			if id = strings.TrimSpace(id); id != "" {
				ids = append(ids, id)
			}
		}
	} else {
		path = strings.TrimSpace(spec)
	}
	return
}

func writeProfileOut(out string, data []byte) {
	if out != "" {
		if err := os.WriteFile(out, data, 0o644); err != nil {
			fatal(fmt.Errorf("write profile: %w", err))
		}
		return
	}
	fmt.Print(string(data))
}

// resolveProfile mirrors the OSCAL profile shape the author emits. It is the
// distinct authoring view (import-only, no resolve directive), kept small and
// shape-accurate.
type resolveProfile struct {
	Profile resolveProfileBody `json:"profile"`
}

type resolveProfileBody struct {
	UUID     string                 `json:"uuid"`
	Metadata resolveProfileMetadata `json:"metadata"`
	Imports  []resolveProfileImport `json:"imports"`
	Merge    *resolveProfileMerge   `json:"merge,omitempty"`
}

type resolveProfileMetadata struct {
	Title        string `json:"title"`
	Version      string `json:"version"`
	LastModified string `json:"last-modified"`
	OscalVersion string `json:"oscal-version"`
}

type resolveProfileImport struct {
	Href            string                 `json:"href"`
	IncludeControls []resolveProfileSelect `json:"include-controls,omitempty"`
}

type resolveProfileSelect struct {
	WithIDs []string `json:"with-ids,omitempty"`
}

// resolveProfileMerge mirrors the NIST merge directive the multi-source author
// emits (one custom group per imported source) so resolve groups the assessed
// list the same way the wizard presented the sources.
type resolveProfileMerge struct {
	Custom resolveProfileMergeCustom `json:"custom,omitempty"`
}

type resolveProfileMergeCustom struct {
	Groups []resolveProfileMergeGroup `json:"groups,omitempty"`
}

type resolveProfileMergeGroup struct {
	ID             string                         `json:"id,omitempty"`
	Title          string                         `json:"title,omitempty"`
	InsertControls []resolveProfileInsertControls `json:"insert-controls,omitempty"`
}

// resolveProfileInsertControls is the NIST select-control-by-id form a custom
// group uses to name the controls it holds; kept shape-accurate so the emitted
// merge.custom validates against the pinned NIST profile schema.
type resolveProfileInsertControls struct {
	IncludeControls []resolveProfileSelect `json:"include-controls,omitempty"`
}
