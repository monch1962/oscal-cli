package main

// shared resolve-catalog emission. The CLI (`resolve --format json`) and the
// API (`POST /resolve`) both author the same OSCAL catalog document, so the
// construction lives here once. The catalog carries the NIST-mandatory metadata
// fields (title, version, last-modified, oscal-version) — what the NIST catalog
// JSON Schema requires — and a deterministic uuid, so emitting the same
// assessed list twice is byte-identical.
//
// Structure follows the profile's merge directive, faithfully:
//   - merge.custom names explicit groups -> the resolved catalog emits
//     catalog.groups[].controls in the declared group order, each group's
//     controls in the declared with-ids order, carrying full control fidelity
//     (class, links, parts with their props) from the source catalogues. This
//     lets an authored profile reproduce a registry's resolved catalog
//     byte-for-byte without the CLI knowing the profile.
//   - otherwise (default / flat / as-is) -> the original flat catalog.controls
//     form, preserving the tool's established output bytes.
//
// The profile's optional metadata (title, version, last-modified/published,
// props) is forwarded onto the emitted catalog so an author can stamp its own
// identity and registry tags; absent fields fall back to generic defaults.

import (
	"encoding/json"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

// resolvedCatalogVersion is the assessed-list baseline version stamped into
// the emitted catalog metadata and uuid. It is part of the deterministic
// identity: bumping it changes the resolved list's identity.
const resolvedCatalogVersion = "2026-12"

// resolvedCatalog builds the OSCAL catalog document wrapping a resolved
// assessed control list. seed is the stable identity for the resolution (the
// profile path on the CLI, the profile document over the API). meta carries
// the profile's optional identity/props; merge decides the emission shape;
// controls are the resolved (and tailored) control set.
func resolvedCatalog(seed string, meta resolve.Metadata, merge *resolve.Merge, controls []oscal.Control) oscal.Catalog {
	stamp, err := oscalmeta.Resolve("")
	var fallback string
	if err == nil {
		fallback = stamp.LastModified
	} else {
		fallback = oscalmeta.SentinelLastModified
	}

	title := meta.Title
	if title == "" {
		title = "Resolved assessed control list"
	}
	version := meta.Version
	if version == "" {
		version = resolvedCatalogVersion
	}
	lastModified := firstNonEmpty(meta.LastModified, meta.Published, fallback)

	cat := oscal.CatalogField{
		UUID: oscal.DeriveUUID("resolve", seed, resolvedCatalogVersion),
		Metadata: oscal.Metadata{
			Title:        title,
			Version:      version,
			LastModified: lastModified,
			OscalVersion: oscalmeta.OscalVersion,
			Published:    meta.Published,
			Props:        meta.Props,
		},
	}

	if merge != nil && merge.Custom != nil && len(merge.Custom.Groups) > 0 {
		// Grouping is structural now (catalog.groups), so the synthetic
		// x-group prop the engine tags each grouped control with would be
		// redundant noise in the emitted document — strip it.
		cat.Groups = groupControls(merge, controls)
		cat.Controls = stripGroupPropsAll(unplacedControls(merge, controls))
	} else {
		cat.Controls = controls
	}

	return oscal.Catalog{Catalog: cat}
}

// groupControls assembles catalog.groups from a profile's merge.custom
// directive, in declared group order, each group's controls in the declared
// with-ids order. A control id declared but not present in the resolved set is
// silently skipped (the strict selection engine already guarantees a declared
// id resolves, so this only guards a hardening edge).
func groupControls(merge *resolve.Merge, controls []oscal.Control) []oscal.Group {
	n := len(merge.Custom.Groups)
	if n == 0 {
		return nil
	}
	byID := make(map[string]oscal.Control, len(controls))
	for _, c := range controls {
		byID[c.ID] = c
	}
	groups := make([]oscal.Group, 0, n)
	for _, g := range merge.Custom.Groups {
		ids := g.SelectedIDs()
		members := make([]oscal.Control, 0, len(ids))
		for _, id := range ids {
			if c, ok := byID[id]; ok {
				members = append(members, stripGroupProps(c))
			}
		}
		groups = append(groups, oscal.Group{ID: g.ID, Title: g.Title, Controls: members})
	}
	return groups
}

// stripGroupProps removes the engine's synthetic x-group prop from a control,
// returning a copy. Grouping is expressed structurally (catalog.groups) when a
// profile uses merge.custom, so the prop is redundant in the emitted document.
func stripGroupProps(c oscal.Control) oscal.Control {
	kept := c.Props[:0:0]
	for _, p := range c.Props {
		if p.Name == "x-group" {
			continue
		}
		kept = append(kept, p)
	}
	c.Props = kept
	return c
}

// stripGroupPropsAll strips the synthetic x-group prop from every control in
// a list (the flat remainder path).
func stripGroupPropsAll(items []oscal.Control) []oscal.Control {
	out := make([]oscal.Control, 0, len(items))
	for _, c := range items {
		out = append(out, stripGroupProps(c))
	}
	return out
}

// unplacedControls returns the resolved controls that merge.custom did not place
// into any named group, preserving resolve order, so a control a group no
// longer names still appears in the assessed list (never silently vanishes).
func unplacedControls(merge *resolve.Merge, controls []oscal.Control) []oscal.Control {
	if merge == nil || merge.Custom == nil {
		return controls
	}
	placed := make(map[string]bool, len(controls))
	for _, g := range merge.Custom.Groups {
		for _, id := range g.SelectedIDs() {
			placed[id] = true
		}
	}
	rest := make([]oscal.Control, 0, len(controls))
	for _, c := range controls {
		if !placed[c.ID] {
			rest = append(rest, c)
		}
	}
	return rest
}

// firstNonEmpty returns the first non-empty string, or "" when all are empty.
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// resolvedCatalogJSON renders the resolved catalog as indented JSON.
func resolvedCatalogJSON(seed string, meta resolve.Metadata, merge *resolve.Merge, controls []oscal.Control) ([]byte, error) {
	return json.MarshalIndent(resolvedCatalog(seed, meta, merge, controls), "", "  ")
}
