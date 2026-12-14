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
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/ingest"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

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
	stamp, err := oscalmeta.Resolve("")
	if err != nil {
		return nil, err
	}
	doc := resolveProfile{
		Profile: resolveProfileBody{
			UUID:     oscal.DeriveUUID("profile", opts.Title, opts.Version),
			Metadata: resolveProfileMetadata{Title: opts.Title, Version: opts.Version, LastModified: stamp.LastModified, OscalVersion: oscalmeta.OscalVersion},
			Imports: []resolveProfileImport{{
				Href: href,
				IncludeControls: []resolveProfileSelect{{
					WithIDs: opts.ControlIDs,
				}},
			}},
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
	catalog := fs.String("catalog", "", "path to the source catalogue (JSON)")
	out := fs.String("out", "", "write the profile here instead of stdout")
	title := fs.String("title", "", "profile title")
	version := fs.String("version", "", "profile version")
	ids := fs.String("controls", "", "comma-separated control ids to select")
	_ = fs.Parse(args)

	require(*catalog != "", fs)
	require(*title != "", fs)
	require(*version != "", fs)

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
	if *out != "" {
		if err := os.WriteFile(*out, data, 0o644); err != nil {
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
