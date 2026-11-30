package search

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/antfrog/tgrep/internal/config"
	"github.com/antfrog/tgrep/internal/documents"
)

func (p *Pattern) Preview(w io.Writer, tree documents.Tree, m Match) error {
	out := bufio.NewWriter(w)
	c := tree.Config
	for i, lang := range append([]string{c.Origin}, c.Targets...) {
		if i != 0 && !tree.Has(lang, m.Path) {
			continue
		}
		line, err := tree.ComparisonLine(lang, m.Path, m.Line)
		if err != nil {
			return err
		}
		f, err := os.Open(tree.Path(lang, m.Path))
		if err != nil {
			return err
		}
		if i != 0 {
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "=== %s (%s:%d) ===\n", strings.ToUpper(lang), c.DocumentPath(lang, m.Path), line)
		err = p.snippet(out, f, c.Context[lang], line, i == 0)
		f.Close()
		if err != nil {
			return err
		}
	}
	return out.Flush()
}

func (p *Pattern) snippet(w io.Writer, r io.Reader, context config.Context, target int, origin bool) error {
	reader := bufio.NewReader(r)
	for n := 1; n-target <= context.After; n++ {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if line == "" && err == io.EOF {
			break
		}
		line = strings.TrimSuffix(line, "\n")
		if target-n > context.Before {
			continue
		}
		marker := " "
		if n == target {
			marker = ">"
		}
		prefix, suffix := "", ""
		if origin {
			line, err = p.highlight(line)
			if err != nil {
				return err
			}
		} else if n == target {
			prefix, suffix = "\x1b[1;33m", "\x1b[0m"
		}
		if _, err := fmt.Fprintf(w, "%s%s %4d | %s%s\n", prefix, marker, n, line, suffix); err != nil {
			return err
		}
	}
	return nil
}

func (p *Pattern) highlight(line string) (string, error) {
	var out strings.Builder
	last := 0
	_, err := p.scan(line, func(start, end int) {
		out.WriteString(line[last:start])
		out.WriteString("\x1b[1;31m")
		out.WriteString(line[start:end])
		out.WriteString("\x1b[0m")
		last = end
	})
	if err != nil || last == 0 {
		return line, err
	}
	out.WriteString(line[last:])
	return out.String(), nil
}

// Positions reads original buffer lines from Vim and returns 1-based byte
// columns. Vim clips the ranges to the visible text after removing BOM/CRLF.
func (p *Pattern) Positions(w io.Writer, r io.Reader) error {
	reader := bufio.NewReader(r)
	out := bufio.NewWriter(w)
	for n := 1; ; n++ {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if len(line) == 0 {
			return out.Flush()
		}
		_, matchErr := p.scan(strings.TrimSuffix(line, "\n"), func(a, b int) {
			fmt.Fprintf(out, "%d %d %d\n", n, a+1, b-a)
		})
		if matchErr != nil {
			return matchErr
		}
	}
}
