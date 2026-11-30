// Package cli dispatches the command and the callbacks used by the picker.
package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/antfrog/tgrep/internal/config"
	"github.com/antfrog/tgrep/internal/documents"
	"github.com/antfrog/tgrep/internal/editor"
	"github.com/antfrog/tgrep/internal/picker"
	"github.com/antfrog/tgrep/internal/search"
)

func Run(args []string) (int, error) {
	mode := ""
	if len(args) > 0 {
		mode = args[0]
	}
	// fzf's tmux popup adds its own flags in front of the original arguments.
	if at := slices.Index(args, picker.Mode); len(args) > 1 && at >= 0 && (at == 0 || mode == "--bind=ctrl-z:ignore") {
		return picker.Run(slices.Delete(args, at, at+1))
	}
	self, err := os.Executable()
	if err != nil {
		return 1, err
	}
	if mode == "--_positions" && len(args) == 2 {
		p, err := search.Compile(args[1])
		if err != nil {
			return 1, err
		}
		defer p.Close()
		return 0, p.Positions(os.Stdout, os.Stdin)
	}
	if mode == "--_preview" || mode == "--_compare" {
		c, err := config.Load()
		if err != nil {
			return 1, err
		}
		return view(documents.Open(c), args)
	}
	if err := config.Source(self, args); err != nil {
		return 1, err
	}
	c, err := config.Load()
	if err != nil {
		return 1, err
	}
	if len(args) == 0 || args[0] == "" {
		fmt.Fprintf(os.Stderr, "Usage: %s <query>\n", filepath.Base(os.Args[0]))
		return 1, nil
	}
	return 0, runSearch(self, args[0], documents.Open(c))
}

func runSearch(self, query string, tree documents.Tree) error {
	files, err := tree.PairedFiles()
	if err != nil {
		return err
	}
	p, err := search.Compile(query)
	if err != nil {
		return err
	}
	defer p.Close()
	c := tree.Config
	matches, err := picker.Select(self, query, tree.Path(c.Origin, ""), files, p, c.Action == "edit")
	if err != nil {
		return err
	}
	for _, m := range matches {
		if c.Action == "print" {
			if _, err := fmt.Fprintf(os.Stdout, "%s:%d:%s\n", tree.Path(c.Origin, m.Path), m.Line, m.Text); err != nil {
				return err
			}
			continue
		}
		for _, lang := range c.Targets {
			if tree.Has(lang, m.Path) {
				return editor.Edit(tree.Path(lang, m.Path), m.Line)
			}
		}
		return fmt.Errorf("No translation available for '%s' in '%s'.", m.Path, c.TargetList)
	}
	return nil
}

func view(tree documents.Tree, args []string) (int, error) {
	if len(args) < 3 {
		return 1, fmt.Errorf("missing file or line for %s", args[0])
	}
	path := strings.TrimPrefix(args[len(args)-2], "./")
	line, err := strconv.Atoi(args[len(args)-1])
	if err != nil || line < 1 {
		return 1, fmt.Errorf("invalid line %q", args[len(args)-1])
	}
	if args[0] == "--_preview" {
		p, err := search.Compile(os.Getenv("TGREP_QUERY"))
		if err != nil {
			return 1, err
		}
		defer p.Close()
		return 0, p.Preview(os.Stdout, tree, search.Match{Path: path, Line: line})
	}
	if _, err := exec.LookPath("vim"); err != nil {
		return 0, nil
	}
	c := tree.Config
	n, err := strconv.Atoi(args[1])
	if err != nil || n < 1 || n > len(c.Targets) {
		return picker.Message(fmt.Sprintf("Target language %s is not configured.", args[1]))
	}
	lang := c.Targets[n-1]
	if !tree.Has(lang, path) {
		return picker.Message(fmt.Sprintf("No translation available for %s.", c.DocumentPath(lang, path)))
	}
	targetLine, err := tree.ComparisonLine(lang, path, line)
	if err != nil {
		return 1, err
	}
	return 0, editor.Compare(c.Root, c.DocumentPath(c.Origin, path), c.DocumentPath(lang, path), line, targetLine)
}
