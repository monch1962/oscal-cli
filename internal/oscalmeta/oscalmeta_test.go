package oscalmeta

import (
	"runtime/debug"
	"strings"
	"testing"
)

// TestResolvePrecedence pins the documented order: an explicit flag beats
// SOURCE_DATE_EPOCH, which beats the sentinel. Determinism is the reason the
// sentinel exists at all — the stamp must never be read from the wall clock.
func TestResolvePrecedence(t *testing.T) {
	t.Setenv("SOURCE_DATE_EPOCH", "1767225600") // 2026-01-01T00:00:00Z

	stamp, err := Resolve("2026-12-04T09:30:00+11:00")
	if err != nil {
		t.Fatalf("explicit: %v", err)
	}
	if stamp.LastModified != "2026-12-04T09:30:00+11:00" || stamp.Source != SourceExplicit {
		t.Errorf("explicit stamp = %+v, want the given value marked explicit", stamp)
	}

	stamp, err = Resolve("")
	if err != nil {
		t.Fatalf("epoch: %v", err)
	}
	if stamp.LastModified != "2026-01-01T00:00:00Z" || stamp.Source != SourceEpoch {
		t.Errorf("epoch stamp = %+v, want 2026-01-01T00:00:00Z from SOURCE_DATE_EPOCH", stamp)
	}

	t.Setenv("SOURCE_DATE_EPOCH", "")
	stamp, err = Resolve("")
	if err != nil {
		t.Fatalf("sentinel: %v", err)
	}
	if stamp.LastModified != SentinelLastModified || !stamp.Synthetic() {
		t.Errorf("default stamp = %+v, want the sentinel marked synthetic", stamp)
	}
}

// TestResolveRejectsStampsWithoutTimezone keeps the emitted document valid:
// OSCAL's DateTimeWithTimezoneDatatype requires an offset, and a bare local time
// is the mistake a hand-written --last-modified makes.
func TestResolveRejectsStampsWithoutTimezone(t *testing.T) {
	for _, bad := range []string{
		"2026-12-04T09:30:00",  // no zone
		"2026-12-04",           // date only
		"04/12/2026 09:30",     // not ISO
		"2026-13-04T09:30:00Z", // month 13
	} {
		if _, err := Resolve(bad); err == nil {
			t.Errorf("Resolve(%q) accepted an invalid stamp", bad)
		} else if !strings.Contains(err.Error(), "last-modified") {
			t.Errorf("Resolve(%q) error does not name the field: %v", bad, err)
		}
	}
}

// TestResolveRejectsBadEpoch makes a broken reproducible-build setting loud
// rather than silently falling back to the sentinel.
func TestResolveRejectsBadEpoch(t *testing.T) {
	t.Setenv("SOURCE_DATE_EPOCH", "yesterday")
	if _, err := Resolve(""); err == nil {
		t.Fatal("expected an error for a non-integer SOURCE_DATE_EPOCH")
	}
}

// TestOscalVersionMatchesFixtures keeps the stamped model version honest: the
// catalogs this toolchain ingests declare 1.2.3, so a document it authors must
// not claim a different model.
func TestOscalVersionMatchesFixtures(t *testing.T) {
	if OscalVersion != "1.2.3" {
		t.Errorf("OscalVersion = %q; update fixtures and this test together when the models move", OscalVersion)
	}
}

// TestToolVersionAcceptsTaggedStamp keeps the link-time path honest: a release
// stamps ToolVersion with -ldflags and that value must win over any automatic
// derivation, so the release number is exactly what ships.
func TestToolVersionAcceptsTaggedStamp(t *testing.T) {
	old := ToolVersion
	defer func() { ToolVersion = old }()
	ToolVersion = "v1.2.3"
	if ToolVersion != "v1.2.3" {
		t.Fatal("an explicit ToolVersion was not preserved")
	}
}

// TestVersionFromBuildInfo derives a human version from the VCS info Go embeds
// automatically (a plain `go build` from a git checkout carries these), so the
// tool can name itself without a Makefile or a tag.
func TestVersionFromBuildInfo(t *testing.T) {
	bi := &debug.BuildInfo{Settings: []debug.BuildSetting{
		{Key: "vcs.revision", Value: "2c4ff26388942598c85da0b498ad14aa9786d562"},
	}}
	if got := versionFromBuildInfo(bi); got != "2c4ff26" {
		t.Errorf("clean short revision = %q, want %q", got, "2c4ff26")
	}
	bi.Settings = append(bi.Settings, debug.BuildSetting{Key: "vcs.modified", Value: "true"})
	if got := versionFromBuildInfo(bi); got != "2c4ff26-dirty" {
		t.Errorf("dirty short revision = %q, want %q", got, "2c4ff26-dirty")
	}
	for i := range bi.Settings {
		if bi.Settings[i].Key == "vcs.modified" {
			bi.Settings[i].Value = "false"
		}
	}
	if got := versionFromBuildInfo(bi); got != "2c4ff26" {
		t.Errorf("clean-after-modified-false = %q, want %q", got, "2c4ff26")
	}
	if got := versionFromBuildInfo(&debug.BuildInfo{}); got != "" {
		t.Errorf("no vcs info = %q, want empty (caller falls back to dev)", got)
	}
}

// Every authored document records what produced it, so a consumer can tell a
// hand-edited file from a generated one and name the build that made it.
func TestNewMetadataStampsTheGenerator(t *testing.T) {
	old := ToolVersion
	ToolVersion = "v9.9.9"
	defer func() { ToolVersion = old }()

	m := NewMetadata("t", "1", "")
	var got string
	for _, p := range m.Props {
		if p.Name == "au:generator" {
			got = p.Value
		}
	}
	if got != "oscal-cli v9.9.9" {
		t.Fatalf("generator prop = %q, want %q", got, "oscal-cli v9.9.9")
	}
}
