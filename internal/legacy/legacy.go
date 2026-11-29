// Package legacy normalizes adapter output from a client's legacy compliance
// store (PDFs, Word, Excel, Confluence) into a uniform intermediate record with
// a per-row confidence, then splits it into an accepted set and a human-review
// queue by a confidence threshold. Accepted rows hand to the 'ssp' verb as
// implemented-requirements; sub-threshold or conflicting rows land in a review
// queue for an owner to reconcile before anything becomes load-bearing.
//
// The format-specific adapters (PDF via mutool, XLSX via ZIP/XML, DOCX via
// unzip, Confluence via REST) are a per-client step that depends on the client's
// actual source shape; this package is the deterministic core those adapters
// converge on, so the review gate and the ssp handoff behave identically for
// every format.
package legacy

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// RawRow is one row an adapter pulled from a legacy source, before any
// normalization or confidence gating. Every row must name a control-id and a
// system it applies to; the rest may be sparse (empty owner, empty status).
type RawRow struct {
	Source         string  `json:"source"`
	System         string  `json:"system"`
	ControlID      string  `json:"control_id"`
	Status         string  `json:"status"`
	Owner          string  `json:"owner"`
	Classification string  `json:"classification"`
	Confidence     float64 `json:"confidence"`
}

// Record is a normalized, accepted row ready to become part of an SSP.
type Record struct {
	Source         string `json:"source"`
	System         string `json:"system"`
	ControlID      string `json:"control_id"`
	Status         string `json:"status"`
	Owner          string `json:"owner"`
	Classification string `json:"classification"`
}

// ReviewItem is a row that failed the confidence threshold or lost a conflict,
// held for an owner to reconcile. Conflict marks a row displaced by a
// higher-confidence duplicate for the same (system, control).
type ReviewItem struct {
	Source         string  `json:"source"`
	System         string  `json:"system"`
	ControlID      string  `json:"control_id"`
	Status         string  `json:"status"`
	Owner          string  `json:"owner"`
	Classification string  `json:"classification"`
	Confidence     float64 `json:"confidence"`
	Conflict       bool    `json:"conflict,omitempty"`
}

// Options control normalization.
type Options struct {
	Threshold float64 // confidence below which a row goes to the review queue
}

// Normalized is the full output of a normalization pass.
type Normalized struct {
	Accepted    []Record     `json:"accepted"`
	ReviewQueue []ReviewItem `json:"review_queue"`
}

// Normalize validates each row, dedupes by (system, control-id) keeping the
// highest confidence (the loser becomes a flagged review item), and splits by
// the confidence threshold. Output is deterministic: identical inputs always
// yield identical JSON, so a migration can be diffed across runs.
func Normalize(rows []RawRow, o Options) (Normalized, error) {
	out := Normalized{Accepted: []Record{}, ReviewQueue: []ReviewItem{}}
	if o.Threshold == 0 {
		o.Threshold = 0.8
	}
	if o.Threshold < 0 || o.Threshold > 1 {
		return out, fmt.Errorf("legacy: Threshold must be in [0,1], got %v", o.Threshold)
	}

	// Per-row validation first, so a malformed row is rejected loudly rather
	// than silently normalized.
	for i, r := range rows {
		if r.ControlID == "" {
			return out, fmt.Errorf("legacy: row %d (source %q) has no control_id", i, r.Source)
		}
		if r.System == "" {
			return out, fmt.Errorf("legacy: row %d (control %s) has no system", i, r.ControlID)
		}
		if r.Confidence < 0 || r.Confidence > 1 {
			return out, fmt.Errorf("legacy: row %d (control %s) confidence %v out of range", i, r.ControlID, r.Confidence)
		}
	}

	// Dedupe by (system, control-id): highest confidence wins; the loser goes
	// to the review queue flagged as a conflict so an owner resolves it.
	best := map[string]RawRow{}
	conflicts := map[string][]RawRow{}
	for _, r := range rows {
		key := r.System + "\x00" + r.ControlID
		cur, ok := best[key]
		if !ok || r.Confidence > cur.Confidence {
			if ok {
				conflicts[key] = append(conflicts[key], cur)
			}
			best[key] = r
		} else {
			conflicts[key] = append(conflicts[key], r)
		}
	}

	for key, r := range best {
		sys, ctl, _ := strings.Cut(key, "\x00")
		rec := Record{
			Source: r.Source, System: sys, ControlID: ctl,
			Status: r.Status, Owner: r.Owner, Classification: r.Classification,
		}
		if r.Confidence >= o.Threshold {
			out.Accepted = append(out.Accepted, rec)
		} else {
			out.ReviewQueue = append(out.ReviewQueue, ReviewItem{
				Source: r.Source, System: sys, ControlID: ctl,
				Status: r.Status, Owner: r.Owner, Classification: r.Classification,
				Confidence: r.Confidence,
			})
		}
		for _, loser := range conflicts[key] {
			out.ReviewQueue = append(out.ReviewQueue, ReviewItem{
				Source: loser.Source, System: sys, ControlID: ctl,
				Status: loser.Status, Owner: loser.Owner, Classification: loser.Classification,
				Confidence: loser.Confidence, Conflict: true,
			})
		}
	}

	// Deterministic ordering so the output is diffable.
	sort.Slice(out.Accepted, func(i, j int) bool {
		if out.Accepted[i].System != out.Accepted[j].System {
			return out.Accepted[i].System < out.Accepted[j].System
		}
		return out.Accepted[i].ControlID < out.Accepted[j].ControlID
	})
	sort.Slice(out.ReviewQueue, func(i, j int) bool {
		if out.ReviewQueue[i].System != out.ReviewQueue[j].System {
			return out.ReviewQueue[i].System < out.ReviewQueue[j].System
		}
		return out.ReviewQueue[i].ControlID < out.ReviewQueue[j].ControlID
	})
	return out, nil
}

// JSON renders the normalized output as indented JSON.
func (n Normalized) JSON() string {
	b, _ := json.MarshalIndent(n, "", "  ")
	return string(b)
}

// FromJSON parses a previously emitted Normalized JSON (e.g. an edited review
// queue re-ingested) back into the struct.
func (n *Normalized) FromJSON(data string) error {
	if err := json.Unmarshal([]byte(data), n); err != nil {
		return fmt.Errorf("legacy: parse normalized JSON: %w", err)
	}
	return nil
}

// ToControls renders the accepted records as an oscal control array suitable
// for the ssp verb, carrying AU props through so classification is not lost.
func (n Normalized) ToControls() ([]oscal.Control, error) {
	out := make([]oscal.Control, 0, len(n.Accepted))
	for _, r := range n.Accepted {
		c := oscal.Control{ID: r.ControlID, Title: titleFor(r)}
		if r.Classification != "" {
			c.Props = append(c.Props, oscal.Prop{Name: "au:classification", Value: r.Classification})
		}
		out = append(out, c)
	}
	return out, nil
}

// titleFor builds a control title from the legacy row. Because resolved ISM
// profiles strip descriptive titles (titles become "Control: ism-XXXX"), the
// adapter should have pulled the full catalog's title; where it did not, the
// plain "Control: <id>" fallback keeps the control referenceable without ever
// inventing a title.

func titleFor(r Record) string {
	if strings.HasPrefix(r.ControlID, "ism-") {
		return "Control: " + r.ControlID
	}
	return r.ControlID
}

// ReviewText renders the review queue as plain lines for a terminal or the
// review-checklist output.
func (n Normalized) ReviewText() string {
	var b strings.Builder
	for _, r := range n.ReviewQueue {
		conflict := ""
		if r.Conflict {
			conflict = " [CONFLICT]"
		}
		fmt.Fprintf(&b, "%s  %s  %s  conf=%.2f%s\n", r.System, r.ControlID, orDash(r.Status), r.Confidence, conflict)
	}
	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
