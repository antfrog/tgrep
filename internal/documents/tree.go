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
	git    map[string]bool
}

func Open(c config.Config) Tree {
	t := Tree{Config: c, git: make(map[string]bool)}
	for _, lang := range append([]string{c.Origin}, c.Targets...) {
		out, _ := exec.Command("git", "-C", t.Path(lang, ""), "rev-parse", "--is-inside-work-tree").Output()
		t.git[lang] = strings.TrimSpace(string(out)) == "true"
	}
	return t
}

func regular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (t Tree) Path(lang, rel string) string {
	path := t.Config.DocumentPath(lang, rel)
	if filepath.IsAbs(path) || t.Config.Root == "" {
		return path
	}
	// Preserve relative roots such as "./en" in printed search results.
	return strings.TrimSuffix(t.Config.Root, "/") + "/" + path
}

func (t Tree) Has(lang, rel string) bool {
	if !regular(t.Path(lang, rel)) {
		return false
	}
	if !t.git[lang] {
		return true
	}
	// A tracked file remains available even if a later ignore rule matches it.
	return exec.Command("git", "-C", t.Path(lang, ""), "check-ignore", "-q", "--", "./"+rel).Run() != nil
}

func (t Tree) files(lang string) ([]string, error) {
	dir := t.Path(lang, "")
	if t.git[lang] {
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
	originDir := t.Path(c.Origin, "")
	if info, err := os.Stat(originDir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("Origin directory not found: %s", originDir)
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
