package main

// Each persona pack is a reading order, so every document says which one comes
// before and after it. The block is generated, but generated once and edited
// later is how navigation goes stale, so the order is checked here.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	navStart = "<!-- pack-nav -->"
	navEnd   = "<!-- /pack-nav -->"
)

var reNavLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

func TestPackNavigationIsOrdered(t *testing.T) {
	base := repoRoot(t)
	packs, err := filepath.Glob(filepath.Join(base, "docs", "*-pack"))
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) == 0 {
		t.Fatal("no documentation packs found; the guard would pass without checking anything")
	}
	for _, pack := range packs {
		all, err := filepath.Glob(filepath.Join(pack, "*.md"))
		if err != nil {
			t.Fatal(err)
		}
		var docs []string
		for _, f := range all {
			if filepath.Base(f) != "README.md" { // the pack index is not a page in the order
				docs = append(docs, f)
			}
		}
		if len(docs) < 2 {
			continue
		}
		for i, f := range docs {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			text := string(b)
			if strings.Count(text, navStart) != 1 || strings.Count(text, navEnd) != 1 {
				t.Errorf("%s: want exactly one pack-nav block, found %d", filepath.Base(f), strings.Count(text, navStart))
				continue
			}
			start := strings.Index(text, navStart)
			end := strings.Index(text, navEnd)
			block := text[start:end]

			var wantPrev, wantNext string
			if i > 0 {
				wantPrev = filepath.Base(docs[i-1])
			}
			if i < len(docs)-1 {
				wantNext = filepath.Base(docs[i+1])
			}

			links := reNavLink.FindAllStringSubmatch(block, -1)
			byName := map[string]bool{}
			for _, m := range links {
				byName[m[1]] = true
			}
			hasPrev := strings.Contains(block, "**Previous:**")
			hasNext := strings.Contains(block, "**Next:**")

			if wantPrev == "" && hasPrev {
				t.Errorf("%s: first document in the pack offers a Previous link", filepath.Base(f))
			}
			if wantPrev != "" && (!hasPrev || !byName[wantPrev]) {
				t.Errorf("%s: Previous should point at %s, block:\n%s", filepath.Base(f), wantPrev, block)
			}
			if wantNext == "" && hasNext {
				t.Errorf("%s: last document in the pack offers a Next link", filepath.Base(f))
			}
			if wantNext != "" && (!hasNext || !byName[wantNext]) {
				t.Errorf("%s: Next should point at %s, block:\n%s", filepath.Base(f), wantNext, block)
			}
		}
	}
}
