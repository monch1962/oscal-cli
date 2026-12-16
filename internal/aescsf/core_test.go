package aescsf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/monch1962/oscal-cli/internal/validate"
)

// coreFixtureXLSX builds a single-sheet workbook in the published V2 Framework
// Core layout: header row then one row per practice with the ten columns
// Domain | Objective ID | Objective | Practice ID | Practice | Context and
// Guidance | Maturity Indicator Level | Security Profile | Australian
// References | International References (Summarized). The layout is pinned by
// the column indexes the extractor reads, so a workbook that loses a column
// fails the shape check instead of silently mis-assigning values.
func coreFixtureXLSX(t *testing.T, rows []coreRow) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	sheet := f.GetSheetName(0) // "Sheet1"
	header := []string{"Domain", "Objective ID", "Objective", "Practice ID", "Practice", "Context and Guidance", "Maturity Indicator Level", "Security Profile", "Australian References", "International References (Summarized)"}
	for i, h := range header {
		_ = f.SetCellValue(sheet, cellRef(i, 1), h)
	}
	for rn, r := range rows {
		vals := []string{r.Domain, r.ObjectiveID, r.Objective, r.PracticeID, r.Practice, r.Context, r.Mil, r.SP, r.AusRefs, r.IntlRefs}
		for i, v := range vals {
			_ = f.SetCellValue(sheet, cellRef(i, rn+2), v)
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write core workbook: %v", err)
	}
	return buf.Bytes()
}

func cellRef(col, row int) string {
	return fmt.Sprintf("%s%d", string(rune('A'+col)), row)
}

type coreRow struct {
	Domain, ObjectiveID, Objective, PracticeID, Practice, Context, Mil, SP, AusRefs, IntlRefs string
}

// coreFixtureRows returns a layout-representative workbook of band-valid size:
// 6 real rows (covering ACCESS/RISK, MIL-1/2/3 and SP-1/2/3, with and without
// IEC references) plus enough synthetic rows to reach the 354-practice band the
// production gate requires. The specific rows below are what the assertions
// target; the synthetic tail exists only to satisfy the count sanity check,
// exactly like the Lite extractor's fixture pads to 110.
func coreFixtureRows() []coreRow {
	real := []coreRow{
		{"ACCESS", "ACCESS-1", "Establish Identities and Manage Authentication", "ACCESS-1a", "Identities are provisioned for personnel", "Provisioning refers to the creation of identities.", "MIL-1", "SP-1", "Security Control: ISM-0414", "ISA 62443-3-3:2013 -- SR 1.1"},
		{"ACCESS", "ACCESS-1", "Establish Identities and Manage Authentication", "ACCESS-1b", "Credentials are issued for accounts", "Credentials allow entity access.", "MIL-1", "SP-1", "Security Control: ISM-1546", "ISA 62443-2-1:2009 -- 4.3.3.5.1"},
		{"ACCESS", "ACCESS-1", "Establish Identities and Manage Authentication", "ACCESS-1i", "Multifactor authentication is required for all access", "MFA may not be supported by all assets.", "MIL-3", "SP-3", "ACSC Essential Eight", "ISA 62443-3-3:2013 -- SR 1.1"},
		{"ACCESS", "ACCESS-2", "Control Logical Access", "ACCESS-2b", "Logical access is managed", "Least privilege applies.", "MIL-1", "SP-1", "", ""},
		{"RISK", "RISK-1", "Establish a cyber security risk management strategy", "RISK-1a", "A risk management strategy is established", "Strategy aligns with the mission.", "MIL-1", "SP-1", "Security Control: ISM-0123", ""},
		{"RISK", "RISK-3", "Prioritise cyber security activities", "RISK-3a", "Risks are prioritised", "Prioritisation guides investment.", "MIL-2", "SP-2", "", "COBIT 5 -- APO01"},
	}
	// Pad to the full-core band (350-360). Spread across the 11 domain tokens
	// with a rotating MIL/SP so the workbook looks like AEMO's distribution.
	out := append([]coreRow{}, real...)
	domains := []string{"ACCESS", "ARCHITECTURE", "ASSET", "PRIVACY", "PROGRAM", "RESPONSE", "RISK", "SITUATION", "THIRD-PARTIES", "THREAT", "WORKFORCE"}
	tiers := [][2]string{{"MIL-1", "SP-1"}, {"MIL-2", "SP-2"}, {"MIL-3", "SP-2"}}
	for i := 0; len(out) < 354; i++ {
		d := domains[i%len(domains)]
		t := tiers[i%len(tiers)]
		out = append(out, coreRow{
			Domain: d, ObjectiveID: d + "-1", Objective: "Objective " + d,
			PracticeID: fmt.Sprintf("%s-%dt%c", d, 1+i/3, 'a'+rune(i%3)),
			Practice:   "Synthetic practice to satisfy the count band", Context: "Context.",
			Mil: t[0], SP: t[1], AusRefs: "", IntlRefs: "",
		})
	}
	return out
}

func TestExtractCoreDerivesConformantCatalog(t *testing.T) {
	b, err := ExtractCore(coreFixtureXLSX(t, coreFixtureRows()), "deadbeef")
	if err != nil {
		t.Fatalf("ExtractCore: %v", err)
	}
	if b.Domains() != 11 {
		t.Errorf("domains = %d, want 11", b.Domains())
	}
	if b.Practices() != len(coreFixtureRows()) {
		t.Errorf("practices = %d, want %d", b.Practices(), len(coreFixtureRows()))
	}
	js, err := b.JSON()
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if res := validate.Validate(js); !res.OK {
		t.Fatalf("core catalog fails validation: %v", res.Problems)
	}
	if res := validate.FullValidate(js); !res.OK {
		t.Fatalf("core catalog fails the NIST schema (--full): %v", res.Problems)
	}
	// Determinism.
	js2, _ := b.JSON()
	if !bytes.Equal(js, js2) {
		t.Error("core catalog JSON is not deterministic")
	}
}

// TestExtractCoreCarriesMilAndSPMembership pins Option A: the real workbook is
// self-describing, so each practice must carry aescsf:mil and aescsf:sp-membership
// extracted from the Maturity Indicator Level and Security Profile columns, and
// the security-profile "your pick" stays not-applied (never derived from the list).
func TestExtractCoreCarriesMilAndSPMembership(t *testing.T) {
	b, err := ExtractCore(coreFixtureXLSX(t, coreFixtureRows()), "")
	if err != nil {
		t.Fatalf("ExtractCore: %v", err)
	}
	props := practiceProps(t, b, "aescsf-access-1a")
	if props["aescsf:mil"] != "mil-1" {
		t.Errorf("ACCESS-1a mil = %q, want mil-1", props["aescsf:mil"])
	}
	if props["aescsf:sp-membership"] != "sp-1" {
		t.Errorf("ACCESS-1a sp-membership = %q, want sp-1", props["aescsf:sp-membership"])
	}
	if props["aescsf:security-profile"] != "not-applied" {
		t.Errorf("security-profile = %q, want not-applied (selection is never derived)", props["aescsf:security-profile"])
	}
	// The MIL-3 / SP-3 practice reflects its tier.
	p3 := practiceProps(t, b, "aescsf-access-1i")
	if p3["aescsf:mil"] != "mil-3" || p3["aescsf:sp-membership"] != "sp-3" {
		t.Errorf("ACCESS-1i mil/sp = %q/%q, want mil-3/sp-3", p3["aescsf:mil"], p3["aescsf:sp-membership"])
	}
	// IEC 62443 evidence rides on the practice.
	if !strings.Contains(props["aescsf:international-references"], "ISA 62443-3-3:2013") {
		t.Errorf("international-references missing IEC 62443: %q", props["aescsf:international-references"])
	}
}

func TestExtractCoreFailsClosedOnLayoutChange(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	_ = f.SetCellValue("Sheet1", "A1", "Domain")
	_ = f.SetCellValue("Sheet1", "A2", "ACCESS")
	// Deliberately drop the SP column: single-column "workbook".
	buf, _ := f.WriteToBuffer()
	if _, err := ExtractCore(buf.Bytes(), ""); err == nil {
		t.Fatal("want error for a core workbook with no assignable tier columns")
	}
}

func TestExtractCoreRejectsOutOfBandCount(t *testing.T) {
	// A pathological workbook with just one practice row must fail the count band.
	if _, err := ExtractCore(coreFixtureXLSX(t, []coreRow{coreFixtureRows()[0]}), ""); err == nil {
		t.Fatal("want error for a single-practice core workbook")
	}
}

// TestCoreRunFetchesDerivesAndLocks exercises the full-core fetch path: GET the
// workbook, verify digest, derive, cache, write the lock. Distinct lock path and
// cache filename from the Lite path so the two pipelines never collide.
func TestCoreRunFetchesDerivesAndLocks(t *testing.T) {
	xlsx := coreFixtureXLSX(t, coreFixtureRows())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"core-1"`)
		w.Header().Set("Last-Modified", "Fri, 13 Oct 2023 12:00:00 GMT")
		_, _ = w.Write(xlsx)
	}))
	defer srv.Close()

	dir := t.TempDir()
	lockPath := filepath.Join(dir, "core.lock")
	res, err := RunCore(Options{
		URL: srv.URL, CacheDir: filepath.Join(dir, "cache"), LockPath: lockPath,
		Now: func() time.Time { return time.Unix(0, 0).UTC() },
	})
	if err != nil {
		t.Fatalf("RunCore: %v", err)
	}
	if res.Domains != 11 || res.Practices != 354 {
		t.Errorf("result = %+v", res)
	}
	if !res.Updated {
		t.Error("core lock should have been written on first fetch")
	}
	if !strings.HasSuffix(res.Path, CoreCatalogFilename) {
		t.Errorf("core current path = %q, want %s", res.Path, CoreCatalogFilename)
	}
	lock, err := LoadLock(lockPath)
	if err != nil {
		t.Fatalf("LoadLock: %v", err)
	}
	if lock.SHA256 != res.Digest || lock.ExtractorVersion != CoreExtractorVersion {
		t.Errorf("core lock = %+v", lock)
	}
}

// TestCoreLiveWorkbook extracts a real AEMO V2 Framework Core workbook when
// AESCSF_CORE_XLSX points at one. Skipped by default so the suite never needs a
// binary fixture; run after an upstream layout change:
//
//	AESCSF_CORE_XLSX=~/the-aescsf-v2-core.xlsx go test ./internal/aescsf -run Video -v
func TestCoreLiveWorkbook(t *testing.T) {
	p := os.Getenv("AESCSF_CORE_XLSX")
	if p == "" {
		t.Skip("set AESCSF_CORE_XLSX to a local V2 Framework Core workbook")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	cat, err := ExtractCore(b, "local")
	if err != nil {
		t.Fatalf("ExtractCore: %v", err)
	}
	if cat.Practices() != 354 {
		t.Errorf("practices = %d, want 354", cat.Practices())
	}
	if cat.Domains() != 11 {
		t.Errorf("domains = %d, want 11", cat.Domains())
	}
	js, err := cat.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if res := validate.Validate(js); !res.OK {
		t.Fatalf("real core catalog fails validation: %v", res.Problems)
	}
	// Every practice must carry a real tier (nothing may fall back to not-applied).
	if n := notAppliedMembershipCount(t, js); n != 0 {
		t.Errorf("%d practices have not-applied sp-membership, want 0", n)
	}
	if n := missingMilCount(t, js); n != 0 {
		t.Errorf("%d practices lack aescsf:mil, want 0", n)
	}
	t.Logf("domains=%d practices=%d bytes=%d", cat.Domains(), cat.Practices(), len(js))
}

// practiceProps extracts a control's props by id for assertion.
func practiceProps(t *testing.T, c *Catalog, id string) map[string]string {
	t.Helper()
	b, err := c.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Catalog struct {
			Groups []struct {
				Controls []struct {
					ID    string      `json:"id"`
					Props []oscalProp `json:"props"`
				} `json:"controls"`
			} `json:"groups"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for _, g := range doc.Catalog.Groups {
		for _, ctrl := range g.Controls {
			if ctrl.ID == id {
				m := map[string]string{}
				for _, p := range ctrl.Props {
					// The catalogue emits namespaced props as name="mil" with an
					// ns, but the rest of the tool matches them by the prefixed
					// name ("aescsf:mil"). Reconstruct that key for assertions.
					key := p.Name
					if p.NS != "" {
						key = suffixName(p.NS) + ":" + p.Name
					}
					m[key] = p.Value
				}
				return m
			}
		}
	}
	t.Fatalf("practice %s not found", id)
	return nil
}

type oscalProp struct {
	Name  string `json:"name"`
	NS    string `json:"ns"`
	Value string `json:"value"`
}

// suffixName returns the final path segment of a prop namespace, which is the
// prefix the rest of the tool uses to match the prop ("…/ns/aescsf" -> "aescsf").
func suffixName(ns string) string {
	i := strings.LastIndex(ns, "/")
	if i < 0 {
		return ns
	}
	return ns[i+1:]
}

func notAppliedMembershipCount(t *testing.T, js []byte) int {
	return membershipStat(t, js, "aescsf:sp-membership", "not-applied")
}
func missingMilCount(t *testing.T, js []byte) int {
	return membershipStat(t, js, "aescsf:mil", "")
}

func membershipStat(t *testing.T, js []byte, name, bad string) int {
	t.Helper()
	var doc struct {
		Catalog struct {
			Groups []struct {
				Controls []struct {
					Props []oscalProp `json:"props"`
				} `json:"controls"`
			} `json:"groups"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(js, &doc); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, g := range doc.Catalog.Groups {
		for _, c := range g.Controls {
			for _, p := range c.Props {
				key := p.Name
				if p.NS != "" {
					key = suffixName(p.NS) + ":" + p.Name
				}
				if key == name && (p.Value == bad || (bad == "" && p.Value == "")) {
					n++
				}
			}
		}
	}
	return n
}
