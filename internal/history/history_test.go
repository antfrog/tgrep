package history

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecordAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "tgrep", "history")

	entries, err := Load(path)
	if err != nil || len(entries) != 0 {
		t.Fatalf("missing file: %v %v", entries, err)
	}

	for _, q := range []string{"first", "second", " third ", "first"} {
		if err := Record(path, q); err != nil {
			t.Fatal(err)
		}
	}
	entries, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"first", " third ", "second"}
	if !slices.Equal(entries, want) {
		t.Fatalf("entries = %q, want %q", entries, want)
	}
}

func TestRecordLimitAndSkipsInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history")
	for _, q := range []string{"a", "b", "c", "d"} {
		if err := record(path, q, 3); err != nil {
			t.Fatal(err)
		}
	}
	for _, invalid := range []string{"", "line1\nline2", "cr\r", "nul\x00byte"} {
		if err := record(path, invalid, 3); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := load(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"d", "c", "b"}
	if !slices.Equal(entries, want) {
		t.Fatalf("entries = %q, want %q", entries, want)
	}
}

func TestLoadDeduplicatesAndStripsCRLF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history")
	if err := os.WriteFile(path, []byte("one\r\n\r\ntwo\none\n"), 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"one", "two"}
	if !slices.Equal(entries, want) {
		t.Fatalf("entries = %q, want %q", entries, want)
	}
}

func TestEmptyPathNoOp(t *testing.T) {
	if err := Record("", "query"); err != nil {
		t.Fatal(err)
	}
	entries, err := Load("")
	if err != nil || len(entries) != 0 {
		t.Fatalf("empty path: %v %v", entries, err)
	}
}
