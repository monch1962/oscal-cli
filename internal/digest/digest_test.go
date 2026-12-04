package digest

import (
	"os"
	"path/filepath"
	"testing"
)

// One digest helper, so a hash means the same thing wherever it is printed.
// (The same value as sha256sum, which is what a reader will compare against.)
func TestBytesMatchesSha256sum(t *testing.T) {
	if got, want := Bytes([]byte("hello\n")), "5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03"; got != want {
		t.Errorf("Bytes = %q, want %q", got, want)
	}
}

func TestFileMatchesBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := File(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != Bytes([]byte("hello\n")) {
		t.Errorf("File = %q, want the same digest as the bytes", got)
	}
	if _, err := File(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("File accepted a missing path")
	}
}
