package documents

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
			tree := Open(config.Config{Root: docs, Origin: "en", Targets: []string{"ko", "missing", "ja"}})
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
