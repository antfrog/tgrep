// Package search matches document lines and renders their context using the same pattern.
package search

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
)

type Match struct {
	Path string
	Line int
	Text string
}

// fence recognizes the same backtick fences as the Markdown search. A shorter
// fence, or one with an info string, cannot close the current block.
func fence(line string, open int) (width int, delimiter bool) {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 {
		return open, false
	}
	info := strings.TrimLeft(s, "`")
	n := len(s) - len(info)
	if n < 3 || strings.Contains(info, "`") {
		return open, false
	}
	if open == 0 {
		return n, true
	}
	if n >= open && strings.Trim(info, " \t\r") == "" {
		return 0, true
	}
	return open, true
}

func (p *Pattern) Search(ctx context.Context, dir string, files []string, emit func(Match) error) error {
	for _, rel := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return err
		}
		if bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		block := 0
		for n := 1; len(data) > 0; n++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			var raw []byte
			raw, data, _ = bytes.Cut(data, []byte{'\n'})
			line := string(raw)
			var delimiter bool
			block, delimiter = fence(line, block)
			if block != 0 || delimiter {
				continue
			}
			hit, err := p.scan(line, nil)
			if err != nil {
				return err
			}
			if hit {
				if err := emit(Match{Path: rel, Line: n, Text: line}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
