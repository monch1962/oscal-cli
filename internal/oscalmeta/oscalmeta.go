// Package oscalmeta supplies the metadata fields every OSCAL document this
// toolchain authors must carry: the model version and a last-modified stamp.
//
// OSCAL requires title, last-modified, version and oscal-version on metadata.
// The title and version come from each verb's own options; this package
// supplies the other two without breaking the toolchain's determinism promise.
package oscalmeta

import (
	"fmt"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

const (
	// OscalVersion is the OSCAL model version the authored documents conform to.
	// It moves only when the models the toolchain targets move.
	OscalVersion = "1.2.3"

	// SentinelLastModified is stamped when no real date is available. It is
	// deliberately, visibly synthetic: a plausible-looking fabricated date would
	// misstate when the document was written, while 1970-01-01 is a non-claim a
	// reader can recognise. Keeping it fixed is what preserves byte-identical
	// output across runs.
	SentinelLastModified = "1970-01-01T00:00:00Z"
)

// ToolVersion identifies this toolchain's build. It is a var so a release can
// set it at link time:
//
//	-ldflags "-X github.com/monch1962/oscal-cli/internal/oscalmeta.ToolVersion=v1.2.3"
//
// and it is stamped into every authored document's metadata, so a consumer can
// name the build that produced a file it is reading.
var ToolVersion = "dev"

func init() {
	// Self-describe unless a release stamped an exact version. Go embeds a git
	// revision + dirty flag into any binary built from a checkout without any
	// help, so a plain `go build ./cmd/oscal-cli` still names itself: it is far
	// more useful to report the commit it was built from than generic "dev".
	// A tagged build wins: its -ldflags -X assignment lands before init runs.
	if ToolVersion == "dev" {
		bi, ok := debug.ReadBuildInfo()
		if ok {
			// Only claim a derived version when there really is one: under
			// `go test` the VCS stamping is off (buildvcs=off) so BuildInfo has
			// no revision, and we must not blank the generator that other
			// packages rely on. "dev" is the honest fallback for such a build.
			if v := versionFromBuildInfo(bi); v != "" {
				ToolVersion = v
			}
		}
	}
}

// versionFromBuildInfo reduces the VCS info Go embeds in the binary to a short,
// usable label: the abbreviated revision, with a -dirty suffix when the tree
// had uncommitted changes at build time. It returns "" when there is no VCS
// info (a non-git build), letting the caller keep its fallback.
func versionFromBuildInfo(bi *debug.BuildInfo) string {
	if bi == nil {
		return ""
	}
	short := ""
	dirty := false
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if len(s.Value) >= 7 {
				short = s.Value[:7]
			} else {
				short = s.Value
			}
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if short == "" {
		return ""
	}
	if dirty {
		return short + "-dirty"
	}
	return short
}

// Metadata is the OSCAL metadata block every authored document carries. OSCAL
// requires all four of these fields, and the three emitters must agree on them,
// so the type lives here rather than being copied per package.
type Metadata struct {
	Title        string       `json:"title"`
	LastModified string       `json:"last-modified"`
	Version      string       `json:"version"`
	OscalVersion string       `json:"oscal-version"`
	Props        []oscal.Prop `json:"props,omitempty"`
}

// NewMetadata builds the metadata block every authored document carries,
// stamping the model version and filling an absent stamp with the sentinel, so
// no emitter can omit a required field or invent a different model version.
func NewMetadata(title, version, lastModified string) Metadata {
	return Metadata{
		Title:        title,
		LastModified: StampOrSentinel(lastModified),
		Version:      version,
		OscalVersion: OscalVersion,
		// Provenance: a consumer reading the file can name the build that wrote
		// it, and can tell a generated document from a hand-edited one.
		Props: []oscal.Prop{{
			// Namespaced: metadata props are constrained to keywords/marking
			// unless they carry a namespace, and a bare 'generator' made every
			// authored document invalid.
			Name:  "au:generator",
			Value: "oscal-cli " + ToolVersion,
		}},
	}
}

// Source records where a last-modified stamp came from.
type Source string

const (
	// SourceExplicit is a value passed on the command line.
	SourceExplicit Source = "explicit"
	// SourceEpoch is a value derived from SOURCE_DATE_EPOCH.
	SourceEpoch Source = "source-date-epoch"
	// SourceSentinel is the synthetic placeholder.
	SourceSentinel Source = "sentinel"
)

// Stamp is a resolved last-modified value and its origin.
type Stamp struct {
	LastModified string
	Source       Source
}

// Synthetic reports whether the stamp is the placeholder, so a caller can tell
// the user that the date is not real.
func (s Stamp) Synthetic() bool { return s.Source == SourceSentinel }

// StampOrSentinel returns s when set, otherwise the sentinel, so a library
// caller that does not resolve a stamp still emits a schema-valid document.
func StampOrSentinel(s string) string {
	if strings.TrimSpace(s) == "" {
		return SentinelLastModified
	}
	return s
}

// Resolve applies the documented precedence: the explicit flag, then
// SOURCE_DATE_EPOCH (the reproducible-builds convention), then the sentinel.
func Resolve(explicit string) (Stamp, error) {
	if e := strings.TrimSpace(explicit); e != "" {
		if err := Validate(e); err != nil {
			return Stamp{}, err
		}
		return Stamp{LastModified: e, Source: SourceExplicit}, nil
	}
	if v := strings.TrimSpace(os.Getenv("SOURCE_DATE_EPOCH")); v != "" {
		secs, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return Stamp{}, fmt.Errorf("SOURCE_DATE_EPOCH must be integer seconds since the Unix epoch, got %q", v)
		}
		return Stamp{LastModified: time.Unix(secs, 0).UTC().Format(time.RFC3339), Source: SourceEpoch}, nil
	}
	return Stamp{LastModified: SentinelLastModified, Source: SourceSentinel}, nil
}

// Validate checks a stamp is RFC 3339 with a mandatory timezone, which is what
// OSCAL's DateTimeWithTimezoneDatatype requires. Go's RFC3339 layout rejects a
// value with no offset — the failure mode a writer hits first.
func Validate(v string) error {
	if _, err := time.Parse(time.RFC3339, v); err != nil {
		return fmt.Errorf("last-modified must be RFC 3339 with a timezone (e.g. 2026-12-04T09:00:00Z), got %q", v)
	}
	return nil
}
