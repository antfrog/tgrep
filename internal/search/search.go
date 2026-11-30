// Package search matches document lines and renders their context using the same pattern.
package search

import (
	"bytes"
	"context"
	"os"
	"path/filepath"

	"github.com/antfrog/tgrep/internal/documents"
)

type Match struct {
	Path string
	Line int
	Text string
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
			block, delimiter = documents.BacktickFence(line, block)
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
