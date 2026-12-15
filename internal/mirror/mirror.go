// Package mirror resolves and fetches the current ISM OSCAL artifacts from
// ASD's public GitHub mirror (github.com/AustralianCyberSecurityCentre/ism-oscal).
//
// The mirror publishes, per classification and per Essential Eight maturity
// level, a *resolved profile catalog*: an OSCAL catalog already filtered to
// the controls that apply to that baseline. Picking the right artifact IS the
// baseline selection step, so no client-side re-mapping is needed.
package mirror

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/monch1962/oscal-cli/internal/digest"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// canonicalClassifications are the Australian markings this tool's mirror
// resolves to a baseline profile. A --classification value must be one of
// these (case-insensitively) or the user gets a silent empty list — exactly the
// failure the six-hats assessor flagged. OFFICIAL (no :Sensitive) has no
// resolved profile, so it is intentionally absent.
var canonicalClassifications = []string{
	"OFFICIAL:Sensitive",
	"PROTECTED",
	"SECRET",
	"TOP_SECRET",
	"NON_CLASSIFIED",
}

// NormalizeClassification validates a --classification value and returns its
// canonical spelling (case-insensitive). An unrecognised band errors with the
// known list and the offending value so a typo teaches, not just fails; the
// empty string is accepted (callers treat it as "unset", the Essential Eight
// path).
func NormalizeClassification(v string) (string, error) {
	if v == "" {
		return "", nil
	}
	for _, band := range canonicalClassifications {
		if strings.EqualFold(v, band) {
			return band, nil
		}
	}
	return "", fmt.Errorf("unknown classification %q: expected one of %s", v, strings.Join(canonicalClassifications, ", "))
}

// BaseBranch is the git branch the ISM mirrors live on.
const BaseBranch = "main"

// Artifact identifies one resolved-profile catalog on the mirror.
type Artifact struct {
	Name    string
	File    string
	Version string // optional tag override; empty uses BaseBranch (latest)
}

// Selector names the baseline artifact desired.
type Selector struct {
	Classification string // e.g. "PROTECTED", "OFFICIAL:Sensitive", "NON_CLASSIFIED", "SECRET", "TOP_SECRET"
	EssentialEight string // optional; "ML1" | "ML2" | "ML3"
	Version        string // optional git tag, e.g. "v2026.09.4"; empty = main (latest)
}

// versionPattern is what a git tag may look like. A version becomes part of the
// request path and of the cache path, so only characters that can change
// neither are accepted: a separator or a parent reference would let a tag
// address a different branch or write outside the cache directory.
var versionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidateVersion rejects a version tag that would change the request or cache
// path. An empty version means "latest" and is always acceptable.
func ValidateVersion(v string) error {
	if v == "" {
		return nil
	}
	if !versionPattern.MatchString(v) {
		return fmt.Errorf("invalid version %q: expected a git tag such as v2026.09.4 (letters, digits, dot, dash, underscore)", v)
	}
	return nil
}

// artifactName maps a classification or Essential Eight level to the mirror's
// resolved-profile filename prefix.
var resolvedProfiles = []Artifact{
	{Name: "ISM (full catalog)", File: "ISM_catalog.json"},
	{Name: "NON_CLASSIFIED", File: "ISM_NON_CLASSIFIED-baseline-resolved-profile_catalog.json"},
	{Name: "OFFICIAL:Sensitive", File: "ISM_OFFICIAL_SENSITIVE-baseline-resolved-profile_catalog.json"},
	{Name: "PROTECTED", File: "ISM_PROTECTED-baseline-resolved-profile_catalog.json"},
	{Name: "SECRET", File: "ISM_SECRET-baseline-resolved-profile_catalog.json"},
	{Name: "TOP_SECRET", File: "ISM_TOP_SECRET-baseline-resolved-profile_catalog.json"},
	{Name: "E8 ML1", File: "ISM_E8_ML1-baseline-resolved-profile_catalog.json"},
	{Name: "E8 ML2", File: "ISM_E8_ML2-baseline-resolved-profile_catalog.json"},
	{Name: "E8 ML3", File: "ISM_E8_ML3-baseline-resolved-profile_catalog.json"},
}

// Resolve selects the artifact for the given selector. Only one of
// Classification or EssentialEight should be set; if both are set,
// Classification wins. Returns an error for an unknown selector.
func Resolve(sel Selector) (Artifact, error) {
	if err := ValidateVersion(sel.Version); err != nil {
		return Artifact{}, err
	}
	for _, a := range resolvedProfiles {
		if sel.EssentialEight != "" {
			match := "E8 " + sel.EssentialEight
			if a.Name == match {
				a.Version = sel.Version
				return a, nil
			}
		} else if sel.Classification != "" && a.Name == sel.Classification {
			a.Version = sel.Version
			return a, nil
		}
	}
	return Artifact{}, fmt.Errorf("no ISM OSCAL artifact for classification=%q essential-eight=%q", sel.Classification, sel.EssentialEight)
}

// HasFile reports whether the given filename is a known mirror artifact.
func HasFile(file string) bool {
	for _, a := range resolvedProfiles {
		if a.File == file {
			return true
		}
	}
	return false
}

// rawURLPath returns the path on the raw mirror for the artifact, using the
// version tag when set (e.g. v2026.09.4) else the default branch (latest).
func (a Artifact) rawURLPath() string {
	ref := BaseBranch
	if a.Version != "" {
		ref = a.Version
	}
	return ref + "/" + a.File
}

// maxArtifactBytes caps one mirror response. A catalogue is parsed after the
// read, so an unbounded body is an unbounded allocation on inputs the mirror
// controls.
var maxArtifactBytes int64 = 64 << 20

// client bounds every mirror download, so a hung mirror cannot stall the CLI
// (the same 30s limit resolveInput applies to URL ingestion).
var client = &http.Client{Timeout: 30 * time.Second}

// Fetch downloads the artifact to the cache dir and returns the local path.
// A tagged artifact is cached: a second call for the same artifact returns the
// cached copy (no re-download). The untagged "latest" artifact is never reused
// from the cache, so `fetch`/`apply --mirror` without --version stays current
// with the mirror's quarterly releases instead of freezing at the first run.
func Fetch(baseURL string, a Artifact, cacheDir string) (string, error) {
	if err := ValidateVersion(a.Version); err != nil {
		return "", err
	}
	dst := filepath.Join(cacheDir, a.Version, a.File)
	if a.Version != "" {
		if _, err := os.Stat(dst); err == nil {
			switch err := verifyDigest(dst); {
			case err == nil:
				return dst, nil
			case errors.Is(err, errNoDigest):
				// No digest beside it means the file cannot be checked, so it is
				// not trusted: fall through and download it again.
			default:
				return "", err
			}
		}
	}
	raw := baseURL + "/" + a.rawURLPath()
	resp, err := client.Get(raw)
	if err != nil {
		return "", fmt.Errorf("fetch %s: %w", raw, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch %s: HTTP %d", raw, resp.StatusCode)
	}
	// Read one byte past the cap so an oversize body is detected rather than
	// silently truncated, and never buffer more than the cap.
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArtifactBytes+1))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", raw, err)
	}
	if int64(len(data)) > maxArtifactBytes {
		return "", fmt.Errorf("fetch %s: response exceeds the %d-byte limit", raw, maxArtifactBytes)
	}
	if !json.Valid(data) {
		return "", fmt.Errorf("fetch %s: response is not valid JSON", raw)
	}
	if _, err := EnsureDownloaded(data, dst); err != nil {
		return "", err
	}
	if err := writeDigest(dst); err != nil {
		return "", err
	}
	return dst, nil
}

// errNoDigest marks a cached artifact with no digest beside it: it cannot be
// verified, so it is not reused.
var errNoDigest = errors.New("cached artifact has no digest sidecar")

// writeDigest records the digest of a downloaded artifact beside it. This is
// integrity at rest — it proves the cached file is the one that was downloaded,
// not that the mirror served the right thing.
func writeDigest(path string) error {
	sum, err := digest.File(path)
	if err != nil {
		return fmt.Errorf("digest %s: %w", path, err)
	}
	return os.WriteFile(path+".sha256", []byte(sum+"\n"), 0o644)
}

// verifyDigest checks a cached artifact against its sidecar. A mismatch is an
// error rather than a silent refetch: a baseline that changed under the cache is
// worth seeing, not papering over.
func verifyDigest(path string) error {
	raw, err := os.ReadFile(path + ".sha256")
	if errors.Is(err, fs.ErrNotExist) {
		return errNoDigest
	}
	if err != nil {
		return err
	}
	want := strings.TrimSpace(string(raw))
	got, err := digest.File(path)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("cached artifact %s does not match its recorded digest (recorded %s, found %s); delete it to refetch", path, want, got)
	}
	return nil
}

// EnsureDownloaded writes data to dst, creating parent dirs as needed. The
// write goes to a sibling temp file first and is renamed into place, so a
// parallel process reading the cache never sees a half-written artifact.
func EnsureDownloaded(data []byte, dst string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", filepath.Dir(dst), err)
	}
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("rename %s: %w", dst, err)
	}
	return dst, nil
}
