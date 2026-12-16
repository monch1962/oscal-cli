// Package aescsf ... (package comment lives in aescsf.go); this file adds the
// weak-link rollup over a self-assessment's findings.
package aescsf

import (
	"encoding/json"
	"fmt"
	"sort"
)

// SelfFinding is the subset of an assessment-results finding that the rollup
// reads: the practice id, its target status, and the self-scored props.
type SelfFinding struct {
	ControlID string
	Mil       string // "mil-1" | "mil-2" | "mil-3" (the practice's published MIL)
	Status    string // "attained" | "partial" | "not-attained" (self or reviewer override)
	Domain    string // derived from the practice prop
}

// Rollup is the weak-link summary: per-domain lowest attained MIL, the overall
// lowest, and whether every practice in scope is attained (an SP is only earned
// when all its practices are attained and no anti-pattern present).
type Rollup struct {
	// DomainMil is per domain the lowest MIL at which a not-attained practice
	// sits; an empty entry means the domain has no not-attained practice and so
	// reaches the top of the ladder within this assessment.
	DomainMil map[string]string `json:"domain-mil,omitempty"`
	// OverallMil is the lowest across domains (AEMO: overall reflects the lowest
	// domain). "mil-3" means no not-attained practice anywhere.
	OverallMil string `json:"overall-mil"`
	// SPAttained is true iff every practice in scope is attained.
	SPAttained bool `json:"sp-attained"`
}

// milRank orders the ladder so min outside a domain maps to the most severe gap.
// A not-attained mil-1 practice is the weakest link; a fully-attained domain
// beats every gap.
func milRank(m string) int {
	switch m {
	case "mil-1":
		return 1
	case "mil-2":
		return 2
	case "mil-3":
		return 3
	default:
		return 3 // reached only when no not-attained practice names a MIL
	}
}

// ComputeRollup computes the weak-link summary. A practice is "attained" only
// when its recorded status is "attained" (a reviewer override that superseded a
// partial or not-attained self score shows as its own status value, so override
// to attained is honoured, override away from attained is honoured).
func ComputeRollup(findings []SelfFinding) Rollup {
	domainGap := map[string]int{}
	allAttained := true
	for _, f := range findings {
		attained := f.Status == "attained"
		if !attained {
			allAttained = false
			r := milRank(f.Mil)
			if f.Domain != "" {
				if cur, ok := domainGap[f.Domain]; !ok || r < cur {
					domainGap[f.Domain] = r
				}
			}
		}
	}
	dm := map[string]string{}
	overall := 3
	for d, rank := range domainGap {
		dm[d] = milName(rank)
		if rank < overall {
			overall = rank
		}
	}
	return Rollup{
		DomainMil:  dm,
		OverallMil: milName(overall),
		SPAttained: allAttained,
	}
}

func milName(rank int) string {
	return fmt.Sprintf("mil-%d", rank)
}

// ReadRollup extracts the self-assessment vocabulary from an OSCAL
// assessment-results document produced by self-assess. It reads the namespaced
// props the AR layer emits, so it is independent of how the document was built.
func ReadRollup(data []byte) (Rollup, error) {
	fs, err := parseSelfFindings(data)
	if err != nil {
		return Rollup{}, err
	}
	return ComputeRollup(fs), nil
}

func parseSelfFindings(data []byte) ([]SelfFinding, error) {
	var doc struct {
		AR struct {
			Results []struct {
				Findings []struct {
					Props []struct {
						Name  string `json:"name"`
						NS    string `json:"ns"`
						Value string `json:"value"`
					} `json:"props"`
					Target struct {
						TargetID string `json:"target-id"`
						Status   struct {
							State string `json:"state"`
						} `json:"status"`
					} `json:"target"`
				} `json:"findings"`
			} `json:"results"`
		} `json:"assessment-results"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("self-assess rollup: not an OSCAL document: %w", err)
	}
	if doc.AR.Results == nil {
		return nil, fmt.Errorf("self-assess rollup: not an assessment-results document")
	}
	nsAESCSF := ""
	out := []SelfFinding{}
	for _, r := range doc.AR.Results {
		for _, f := range r.Findings {
			if f.Target.TargetID == "" {
				continue
			}
			sf := SelfFinding{ControlID: f.Target.TargetID}
			for _, p := range f.Props {
				// Match the namespaced aescsf props regardless of ns URI.
				if p.NS == "" {
					continue
				}
				switch p.Name {
				case "status":
					sf.Status = p.Value
				case "mil":
					sf.Mil = p.Value
				case "domain":
					sf.Domain = p.Value
				}
			}
			out = append(out, sf)
		}
	}
	_ = nsAESCSF
	if len(out) == 0 {
		return nil, fmt.Errorf("self-assess rollup: no self-assessment findings found")
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ControlID < out[j].ControlID })
	return out, nil
}

// rollupResult arranges Rollup for a text table (deterministic order).
func rollupRows(r Rollup) []string {
	keys := make([]string, 0, len(r.DomainMil))
	for d := range r.DomainMil {
		keys = append(keys, d)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys)+2)
	for _, d := range keys {
		out = append(out, d+" "+r.DomainMil[d])
	}
	return out
}
