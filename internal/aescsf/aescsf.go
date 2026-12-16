// Package aescsf derives an OSCAL catalog from AEMO's published AESCSF v2 Lite
// toolkit (an XLSX self-assessment workbook).
//
// The catalogue is deliberately NOT committed to the repository: it is another
// regulator's copyrighted material, and it is a derived artefact. This package
// holds the recipe (the extractor) and the fetch path; the derived catalog is
// cached under build/ keyed by the source digest. See data/aescsf/README.md.
package aescsf

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

const (
	// SourceURL is AEMO's published AESCSF v2 Lite offline toolkit (2023).
	SourceURL = "https://www.aemo.com.au/-/media/files/initiatives/cyber-security/aescsf/2023/aescsf-lite-offline-toolkit-v2.xlsx?la=en"
	// ExtractorVersion is bumped when row-selection OR emission logic changes,
	// so a changed extractor invalidates the digest-keyed cache (v2: group and
	// control keyed by id not uuid; metadata carries oscal-version and a
	// deterministic last-modified).
	ExtractorVersion = "2"
	// CatalogVersion is the AESCSF publication version this extractor targets.
	CatalogVersion = "2.0-lite-2023"
	// MinPractices and MaxPractices are a sanity band. A count outside it means
	// the workbook layout changed and the extractor must be revised, not that
	// AEMO removed a thousand practices. Fail closed rather than emit a partial
	// catalogue.
	MinPractices = 100
	MaxPractices = 220
)

// Domain is one AESCSF practice domain: the sheet name and the overlay slug.
type Domain struct {
	Name string // sheet name in the workbook, also the prop value
	Slug string // id fragment
}

// Domains is the AESCSF v2 Lite practice set, in publication order. The
// extractor requires every one of these sheets to yield practices.
var Domains = []Domain{
	{"RISK", "risk"},
	{"THIRD-PARTIES", "third-parties"},
	{"ASSET", "asset"},
	{"ARCHITECTURE", "architecture"},
	{"ACCESS", "access"},
	{"PROGRAM", "program"},
	{"THREAT", "threat"},
	{"SITUATION", "situation"},
	{"RESPONSE", "response"},
	{"WORKFORCE", "workforce"},
	{"PRIVACY", "privacy"},
}

// Item is one practice option: the question it answers and the practice text.
type Item struct {
	Question string
	Practice string
}

// domainItems is one extracted domain.
type domainItems struct {
	Domain Domain
	Title  string
	Items  []Item
}

// Catalog is the derived OSCAL document (NIST catalog shape, groups + controls).
type Catalog struct {
	doc catalogDoc
}

type catalogDoc struct {
	Catalog catalogBody `json:"catalog"`
}

type catalogBody struct {
	UUID     string   `json:"uuid"`
	Metadata metadata `json:"metadata"`
	Groups   []group  `json:"groups"`
}

type metadata struct {
	Title        string       `json:"title"`
	LastModified string       `json:"last-modified"`
	Version      string       `json:"version"`
	OscalVersion string       `json:"oscal-version"`
	Props        []oscal.Prop `json:"props,omitempty"`
}

type group struct {
	ID       string       `json:"id,omitempty"`
	Title    string       `json:"title"`
	Props    []oscal.Prop `json:"props,omitempty"`
	Controls []control    `json:"controls"`
}

// control is an OSCAL catalog control. Note: the catalog model keys a control
// by its `id` (e.g. ism-1637, aescsf-access-1a); only the top-level catalog
// carries a uuid. Emitting a uuid here makes the document fail the pinned NIST
// catalog schema (additionalProperties: false), so there is no uuid field.
type control struct {
	ID    string       `json:"id"`
	Title string       `json:"title"`
	Props []oscal.Prop `json:"props"`
	Parts []oscal.Part `json:"parts"`
}

var (
	questionRE = regexp.MustCompile(`^\d+\.\s`)
	// uuidNamespace keeps ids stable across runs and machines.
	uuidNamespace = uuid.MustParse("6f6b1a2c-7d4e-5f80-9a1b-2c3d4e5f6071")
)

// Extract parses the workbook bytes and returns the derived catalog. digest is
// carried into the catalog metadata as provenance; pass "" when unknown.
func Extract(data []byte, digest string) (*Catalog, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open AESCSF workbook: %w", err)
	}
	defer f.Close()

	doms := make([]domainItems, 0, len(Domains))
	for _, d := range Domains {
		rows, err := f.GetRows(d.Name)
		if err != nil {
			return nil, fmt.Errorf("AESCSF sheet %q: %w", d.Name, err)
		}
		items := practicesFromRows(rows)
		if len(items) == 0 {
			return nil, fmt.Errorf("AESCSF sheet %q: no practices found (workbook layout changed?)", d.Name)
		}
		doms = append(doms, domainItems{Domain: d, Title: domainTitle(rows, d.Name), Items: items})
	}
	return newCatalog(doms, digest)
}

// practicesFromRows selects practice options from a domain sheet. It is a pure
// function so the row-selection rules are testable without an XLSX.
//
// The layout: question rows have a numbered stem in column B ("12. Does your
// organisation …"); practice options have "<Please Select>" in column B and the
// practice text in column D; "<Pending Above> / None of the above" rows are
// controls, not practices; some rows are UI instructions ("Select Yes or No …")
// rather than practices.
func practicesFromRows(rows [][]string) []Item {
	var question string
	var out []Item
	for _, r := range rows {
		b := strings.TrimSpace(cellAt(r, 1)) // column B
		d := strings.TrimSpace(cellAt(r, 3)) // column D
		if questionRE.MatchString(b) {
			question = collapse(b)
		}
		if !strings.HasPrefix(b, "<Please Select") || d == "" {
			continue
		}
		if isInstruction(d) {
			continue
		}
		out = append(out, Item{Question: question, Practice: collapse(d)})
	}
	return out
}

// isInstruction reports whether a cell is a UI hint rather than a practice.
func isInstruction(s string) bool {
	l := strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.HasPrefix(l, "select yes"), strings.HasPrefix(l, "select no"),
		strings.HasPrefix(l, "select the"), strings.HasPrefix(l, "select an"):
		return true
	}
	return false
}

func cellAt(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return row[i]
}

// collapse normalises whitespace (including the non-breaking spaces AEMO uses).
func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// domainTitle pulls the published heading ("Managing identities and access
// (ACCESS)") from the sheet, falling back to the domain name.
func domainTitle(rows [][]string, domain string) string {
	marker := "(" + domain + ")"
	for i, r := range rows {
		if i > 12 {
			break
		}
		b := collapse(cellAt(r, 1))
		if strings.Contains(b, marker) {
			if t := strings.TrimSpace(strings.SplitN(b, marker, 2)[0]); t != "" {
				return t
			}
		}
	}
	return domain
}

// newCatalog builds the OSCAL document and enforces the shape contract.
func newCatalog(doms []domainItems, digest string) (*Catalog, error) {
	if len(doms) != len(Domains) {
		return nil, fmt.Errorf("AESCSF shape check: %d domains, want %d", len(doms), len(Domains))
	}
	total := 0
	seen := map[string]int{} // id → collision counter
	groups := make([]group, 0, len(doms))

	for _, d := range doms {
		total += len(d.Items)
		ctrls := make([]control, 0, len(d.Items))
		for _, it := range d.Items {
			id := practiceID(d.Domain.Slug, it.Practice)
			if n := seen[id]; n > 0 {
				seen[id] = n + 1
				id = fmt.Sprintf("%s-%d", id, n+1)
			} else {
				seen[id] = 1
			}
			title := it.Practice
			if len(title) > 110 {
				title = strings.TrimSpace(title[:107])
				if i := strings.LastIndex(title, " "); i > 0 {
					title = title[:i]
				}
				title += "…"
			}
			ctrls = append(ctrls, control{
				ID:    id,
				Title: title,
				Props: []oscal.Prop{
					{Name: "aescsf:domain", Value: d.Domain.Name},
					{Name: "aescsf:practice", Value: it.Practice},
					{Name: "aescsf:question", Value: it.Question},
					{Name: "aescsf:security-profile", Value: "not-applied"},
					{Name: "aescsf:source", Value: "AEMO AESCSF v2 Lite Offline Toolkit (2023)"},
					{Name: "au:sector", Value: "energy"},
				},
				Parts: []oscal.Part{{Name: "statement", Prose: strings.TrimSpace(it.Question + " " + it.Practice)}},
			})
		}
		groups = append(groups, group{
			ID:       d.Domain.Slug,
			Title:    d.Title,
			Props:    []oscal.Prop{{Name: "aescsf:domain", Value: d.Domain.Name}},
			Controls: ctrls,
		})
	}

	if total < MinPractices || total > MaxPractices {
		return nil, fmt.Errorf("AESCSF shape check: %d practices, want %d–%d (workbook layout changed?)", total, MinPractices, MaxPractices)
	}

	metaProps := []oscal.Prop{
		{Name: "aescsf:source-url", Value: SourceURL},
		{Name: "aescsf:extractor-version", Value: ExtractorVersion},
		{Name: "aescsf:security-profile", Value: "not-applied"},
	}
	if digest != "" {
		metaProps = append(metaProps, oscal.Prop{Name: "aescsf:source-sha256", Value: digest})
	}

	return &Catalog{doc: catalogDoc{Catalog: catalogBody{
		UUID: uuid.NewSHA1(uuidNamespace, []byte("catalog")).String(),
		Metadata: metadata{
			Title:        "AESCSF v2 Lite — Australian Energy Sector Cyber Security Framework (AEMO)",
			LastModified: oscalmeta.SentinelLastModified,
			Version:      CatalogVersion,
			OscalVersion: oscalmeta.OscalVersion,
			Props:        metaProps,
		},
		Groups: groups,
	}}}, nil
}

// practiceID derives a stable id from the domain and the practice text, so an
// insertion upstream does not renumber every practice after it.
func practiceID(slug, practice string) string {
	sum := sha1.Sum([]byte(collapse(practice)))
	return fmt.Sprintf("aescsf-%s-%s", slug, hex.EncodeToString(sum[:])[:8])
}

// JSON renders the catalog deterministically (stable field order, two-space
// indent), so the same source always produces the same bytes.
func (c *Catalog) JSON() ([]byte, error) {
	return json.MarshalIndent(c.doc, "", "  ")
}

// Practices returns the total practice count.
func (c *Catalog) Practices() int {
	n := 0
	for _, g := range c.doc.Catalog.Groups {
		n += len(g.Controls)
	}
	return n
}

// Domains returns the number of domain groups.
func (c *Catalog) Domains() int { return len(c.doc.Catalog.Groups) }
