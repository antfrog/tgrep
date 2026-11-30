// Package documents discovers parallel document paths using the working tree's Git rules.
package documents

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/antfrog/tgrep/internal/config"
)

type Tree struct {
	Config config.Config
	git    bool
}

func Open(c config.Config) Tree {
	out, _ := exec.Command("git", "-C", c.Root, "rev-parse", "--is-inside-work-tree").Output()
	return Tree{Config: c, git: strings.TrimSpace(string(out)) == "true"}
}

func regular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (t Tree) Path(lang, rel string) string { return filepath.Join(t.Config.Root, lang, rel) }

func (t Tree) Has(lang, rel string) bool {
	if !regular(t.Path(lang, rel)) {
		return false
	}
	if !t.git {
		return true
	}
	// A tracked file remains available even if a later ignore rule matches it.
	return exec.Command("git", "-C", t.Config.Root, "check-ignore", "-q", "--", filepath.Join(lang, rel)).Run() != nil
}

func (t Tree) files(lang string) ([]string, error) {
	dir := t.Path(lang, "")
	if t.git {
		raw, err := exec.Command("git", "-C", dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".").Output()
		if err != nil {
			return nil, err
		}
		var files []string
		for _, name := range bytes.Split(raw, []byte{0}) {
			rel := string(name)
			if rel != "" && !strings.Contains("/"+rel, "/.") && regular(filepath.Join(dir, rel)) {
				files = append(files, rel)
			}
		}
		return files, nil
	}
	var files []string
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func (t Tree) PairedFiles() ([]string, error) {
	c := t.Config
	if info, err := os.Stat(c.OriginDir()); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("Origin directory not found: %s", c.OriginDir())
	}
	translated := make(map[string]bool)
	for _, lang := range c.Targets {
		info, err := os.Stat(t.Path(lang, ""))
		if os.IsNotExist(err) || (err == nil && !info.IsDir()) {
			continue
		}
		if err != nil {
			return nil, err
		}
		files, err := t.files(lang)
		if err != nil {
			return nil, err
		}
		for _, rel := range files {
			translated[rel] = true
		}
	}
	origin, err := t.files(c.Origin)
	if err != nil {
		return nil, err
	}
	var paired []string
	for _, rel := range origin {
		if translated[rel] {
			paired = append(paired, rel)
		}
	}
	if len(paired) == 0 {
		return nil, fmt.Errorf("No matching files found between '%s' and '%s' in '%s'.", c.Origin, c.TargetList, c.Root)
	}
	return paired, nil
}
