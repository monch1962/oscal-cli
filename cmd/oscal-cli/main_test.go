package main

import (
	"strings"
	"testing"
)

// TestHelpHasPrimer: the onboarding lens from the six-hats assessment — a
// newcomer reading --help must get a one-breath definition of OSCAL and a
// problem→verb map, not a wall of verbs assuming prior knowledge.
func TestHelpHasPrimer(t *testing.T) {
	for _, phrase := range []string{
		"OSCAL is a NIST data format",
		"control library",
		"What do you want to do?",
		"fillable audit workbook",
	} {
		if !strings.Contains(usageText, phrase) {
			t.Errorf("usageText missing primer phrase %q", phrase)
		}
	}
	// problem→verb map rows: plain-English want -> verb.
	for _, row := range []string{"-> map", "-> summarise", "-> validate", "-> report"} {
		if !strings.Contains(strings.ToLower(usageText), row) {
			t.Errorf("problem→verb map missing row %q", row)
		}
	}
}

// TestHelpClassificationHint: Black flagged --classification as unvalidated
// with no guidance on legal taxonomy. The help must name the Australian bands
// and honestly say it selects, not semantically validates.
func TestHelpClassificationHint(t *testing.T) {
	for _, phrase := range []string{
		"classification bands", "OFFICIAL", "PROTECTED", "TOP_SECRET", "not semantically",
	} {
		if !strings.Contains(usageText, phrase) {
			t.Errorf("usageText missing classification hint %q", phrase)
		}
	}
}
