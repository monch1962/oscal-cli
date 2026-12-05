package main

// The README is a map: a chain, a verb table and an index to docs/guide/. A map
// with a dead link, or an index that does not list a guide, is worse than a long
// page — the reader concludes the thing they want does not exist.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	reMdLink   = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	reMdHead   = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)
	reFence    = regexp.MustCompile("^\\s*```")
	reSlugChar = regexp.MustCompile(`[^a-z0-9 -]`)
)

// markdownSlug mirrors GitHub's heading anchors closely enough for this repo:
// lower-case, drop punctuation, spaces to hyphens.
func markdownSlug(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	h = strings.NewReplacer("`", "", "*", "", "_", "").Replace(h)
	h = reSlugChar.ReplaceAllString(h, "")
	return strings.ReplaceAll(strings.TrimSpace(h), " ", "-")
}

// readMarkdown returns the headings and links in a file, ignoring fenced code —
// a shell comment starting with '#' is not a heading, and a URL in a code block
// is not a link.
func readMarkdown(t *testing.T, path string) (heads map[string]bool, links []string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	heads = map[string]bool{}
	inFence := false
	for _, line := range strings.Split(string(b), "\n") {
		if reFence.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := reMdHead.FindStringSubmatch(line); m != nil {
			heads[markdownSlug(m[2])] = true
		}
		for _, m := range reMdLink.FindAllStringSubmatch(line, -1) {
			links = append(links, m[1])
		}
	}
	return heads, links
}

// repoRoot is the module root: the test binary runs with cwd = the package dir.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(filepath.Dir(wd))
}

// markdownFiles is every page a reader can be sent to from the front page or a
// pack's navigation: the README, the guides, and the persona packs.
func markdownFiles(t *testing.T) []string {
	t.Helper()
	base := repoRoot(t)
	files := []string{filepath.Join(base, "README.md")}
	for _, pattern := range []string{"docs/guide/*.md", "docs/*-pack/*.md"} {
		matches, err := filepath.Glob(filepath.Join(base, filepath.FromSlash(pattern)))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	return files
}

// Every anchor and relative link resolves, so a reader never finds a promise
// with no page behind it.
func TestDocumentationLinksResolve(t *testing.T) {
	for _, f := range markdownFiles(t) {
		own, links := readMarkdown(t, f)
		for _, link := range links {
			if strings.HasPrefix(link, "http") || strings.HasPrefix(link, "mailto:") {
				continue
			}
			if strings.HasPrefix(link, "#") {
				if !own[link[1:]] {
					t.Errorf("%s: anchor %q matches no heading in the file", f, link)
				}
				continue
			}
			path, frag, _ := strings.Cut(link, "#")
			if path == "" {
				continue
			}
			target := filepath.Join(filepath.Dir(f), path)
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s: link %q points at no file", f, link)
				continue
			}
			if frag != "" {
				heads, _ := readMarkdown(t, target)
				if !heads[frag] {
					t.Errorf("%s: link %q matches no heading in %s", f, link, path)
				}
			}
		}
	}
}

// Every guide is in the index. A guide nobody links to is a page that does not
// exist as far as a reader is concerned.
func TestReadmeIndexesEveryGuide(t *testing.T) {
	base := repoRoot(t)
	readme, err := os.ReadFile(filepath.Join(base, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	guides, err := filepath.Glob(filepath.Join(base, "docs", "guide", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(guides) == 0 {
		t.Fatal("no guides found; the guard would pass without checking anything")
	}
	for _, g := range guides {
		name := filepath.Base(g)
		if !strings.Contains(string(readme), "docs/guide/"+name) {
			t.Errorf("docs/guide/%s is not linked from the README index", name)
		}
	}
}
