package documents

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/antfrog/tgrep/internal/config"
)

func TestPairedFiles(t *testing.T) {
	for _, useGit := range []bool{false, true} {
		name := "directory"
		if useGit {
			name = "git"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			docs := filepath.Join(root, "docs")
			write := func(path string) {
				t.Helper()
				path = filepath.Join(docs, path)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("foo\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			for _, file := range []string{"page: a", "-", ".hidden", "nested/.hidden/doc", "ignored", "tracked", "gone"} {
				write("en/" + file)
				write("ko/" + file)
			}
			write("en/origin only")
			write("en/japanese")
			write("ja/japanese")
			if useGit {
				if _, err := exec.LookPath("git"); err != nil {
					t.Skip("git unavailable")
				}
				git := func(args ...string) {
					t.Helper()
					cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
					if out, err := cmd.CombinedOutput(); err != nil {
						t.Fatalf("git %v: %v: %s", args, err, out)
					}
				}
				git("init", "-q")
				git("add", "docs/en/tracked", "docs/ko/tracked", "docs/ko/gone")
				if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("ignored\ntracked\n"), 0644); err != nil {
					t.Fatal(err)
				}
			} else {
				t.Setenv("PATH", t.TempDir())
			}
			if err := os.Remove(filepath.Join(docs, "ko/gone")); err != nil {
				t.Fatal(err)
			}
			tree := Open(config.Config{Root: docs, Origin: "en", Targets: []string{"ko", "ja"}})
			got, err := tree.PairedFiles()
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"-", "japanese", "page: a", "tracked"}
			if !useGit {
				want = append(want, "ignored")
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("files = %q, want %q", got, want)
			}
			if tree.Has("ko", "ignored") == useGit || !tree.Has("ko", "tracked") || tree.Has("ko", "gone") {
				t.Error("translation availability disagrees with discovery")
			}
		})
	}
}

func TestPairedFilesReportsInvalidDirectories(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "regular file")
	if err := os.WriteFile(file, nil, 0644); err != nil {
		t.Fatal(err)
	}
	c := config.Config{Root: root, Origin: "fr", Targets: []string{"ko", "ja", "de"},
		LanguageRoots: map[string]string{"fr": "source", "ko": file, "ja": t.TempDir()}}
	paths, err := Open(c).PairedFiles()
	if err == nil || len(paths) != 0 {
		t.Fatalf("PairedFiles() = %q, %v", paths, err)
	}
	for _, want := range []string{filepath.Join(root, "source"), file + " is not a directory", filepath.Join(root, "de")} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in error: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), c.LanguageRoots["ja"]) {
		t.Errorf("valid directory reported: %v", err)
	}
}

func TestPairedFilesAcrossRepositories(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	base, korean, japanese := t.TempDir(), t.TempDir(), t.TempDir()
	source := filepath.Join(base, "en")
	for dir, names := range map[string][]string{
		source:   {"keep", "source-ignored", "target-ignored", "plain"},
		korean:   {"keep", "source-ignored", "target-ignored"},
		japanese: {"plain"},
	} {
		if err := os.MkdirAll(filepath.Join(dir, "guide"), 0755); err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			if err := os.WriteFile(filepath.Join(dir, "guide", name), nil, 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	for dir, ignored := range map[string]string{source: "source-ignored", korean: "target-ignored", japanese: "plain"} {
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(ignored+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{source, korean} {
		if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
			t.Fatalf("git init: %v: %s", err, out)
		}
	}
	tree := Open(config.Config{Root: base, Origin: "en", Targets: []string{"ko", "ja"},
		LanguageRoots: map[string]string{"ko": korean, "ja": japanese}})
	got, err := tree.PairedFiles()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"guide/keep", "guide/plain"}) {
		t.Errorf("paired files = %q", got)
	}
	if tree.Has("ko", "guide/target-ignored") || !tree.Has("ja", "guide/plain") {
		t.Error("translation availability disagrees with per-root Git rules")
	}
}
