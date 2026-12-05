package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The Verbs table is the reference a reader trusts when a flag is not obvious.
// Two parallel edits left it listing version three times and serve twice, and
// omitting four verbs — nothing caught it, because nothing read it.
func TestUsageListsEveryVerbExactlyOnce(t *testing.T) {
	wired := wiredVerbs(t)
	table := verbTableRows(t)

	want := map[string]bool{"help": true}
	for v := range wired {
		want[v] = true
	}
	for v := range want {
		if v != "help" && len(helpBlock(v)) == 0 {
			t.Errorf("%q is dispatchable but has no synopsis in the usage text", v)
		}
		switch table[v] {
		case 1:
		case 0:
			t.Errorf("the Verbs table does not list %q", v)
		default:
			t.Errorf("the Verbs table lists %q %d times", v, table[v])
		}
	}
	for v, n := range table {
		if n > 1 {
			t.Errorf("the Verbs table lists %q %d times", v, n)
			continue
		}
		if !want[v] {
			t.Errorf("the Verbs table lists %q, which the dispatcher does not handle", v)
		}
	}
}

// wiredVerbs reads the dispatch switch rather than a hand-kept list, so a new
// verb cannot be added without the table noticing.
func wiredVerbs(t *testing.T) map[string]bool {
	t.Helper()
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	body := regexp.MustCompile(`(?s)switch os\.Args\[1\] \{(.*?)\n\t\}`).FindSubmatch(src)
	if body == nil {
		t.Fatal("cannot find the dispatch switch in main.go")
	}
	out := map[string]bool{}
	for _, m := range regexp.MustCompile(`case "([a-z][a-z-]*)":`).FindAllStringSubmatch(string(body[1]), -1) {
		out[m[1]] = true
	}
	if len(out) < 10 {
		t.Fatalf("parsed only %d verbs from the dispatcher", len(out))
	}
	return out
}

func verbTableRows(t *testing.T) map[string]int {
	t.Helper()
	lines := strings.Split(usageText, "\n")
	inTable := false
	out := map[string]int{}
	row := regexp.MustCompile(`^  ([a-z][a-z-]+)  +(\S.*)$`)
	for _, line := range lines {
		if strings.HasPrefix(line, "Verbs:") {
			inTable = true
			continue
		}
		if !inTable {
			continue
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		if m := row.FindStringSubmatch(line); m != nil {
			out[m[1]]++
		}
	}
	if len(out) == 0 {
		t.Fatal("parsed no rows from the Verbs table")
	}
	return out
}
