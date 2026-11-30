package search

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/antfrog/tgrep/internal/config"
	"github.com/antfrog/tgrep/internal/documents"
)

func pattern(t *testing.T, query string) *Pattern {
	t.Helper()
	p, err := Compile(query)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

func TestSearchFencesAndOriginalLineNumbers(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("x", 100000) + " HIT"
	input := map[string]string{
		"a":      "HIT before\n   ````go\nhit\n```\nhit\n````info\nhit\n  ````\t\r\nhit: after\n    ```hit\n```open\nhit",
		"b":      long,
		"binary": "hit\n\x00",
	}
	for name, data := range input {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	p := pattern(t, "h[iI]t")
	var got []Match
	err := p.Search(context.Background(), dir, []string{"a", "b", "binary"}, func(m Match) error { got = append(got, m); return nil })
	want := []Match{{"a", 1, "HIT before"}, {"a", 9, "hit: after"}, {"a", 10, "    ```hit"}, {"b", 1, long}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %d matches, want %d: %v", len(got), len(want), err)
	}
}

func TestPatternPositions(t *testing.T) {
	for _, tc := range []struct{ query, text, want string }{
		{"hi|highlight", "한 Highlight HI", "1 5 9\n1 15 2\n"},
		{"^[[:digit:]]{2}$", "12\r\n22\n", "2 1 2\n"},
		{"^|b", "aba", "1 2 1\n"},
		{"[[:alpha:]]+\n[[:digit:]]+", "12:Ab", "1 1 2\n1 4 2\n"},
		{`(a) \1`, "café\n a a", "2 2 3\n"},
		{"$", "empty match", ""},
	} {
		t.Run(tc.query, func(t *testing.T) {
			var out strings.Builder
			if err := pattern(t, tc.query).Positions(&out, strings.NewReader(tc.text)); err != nil {
				t.Fatal(err)
			}
			if out.String() != tc.want {
				t.Errorf("positions = %q, want %q", out.String(), tc.want)
			}
		})
	}
	if _, err := Compile("["); err == nil {
		t.Fatal("accepted invalid ERE")
	}
}

func TestPreviewContextAndColors(t *testing.T) {
	p := pattern(t, "hit")
	text := "one\nHIT\nthree\nfour"
	for _, tc := range []struct {
		origin  bool
		context config.Context
		line    int
		want    string
	}{
		{true, config.Context{Before: 3, After: 0}, 2, "     1 | one\n>    2 | \x1b[1;31mHIT\x1b[0m\n"},
		{false, config.Context{Before: 0, After: 1}, 2, "\x1b[1;33m>    2 | HIT\x1b[0m\n     3 | three\n"},
		{false, config.Context{Before: 1, After: 3}, 5, "     4 | four\n"},
	} {
		var out strings.Builder
		if err := p.snippet(&out, strings.NewReader(text), tc.context, tc.line, tc.origin); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want {
			t.Errorf("snippet = %q, want %q", out.String(), tc.want)
		}
	}
}

func TestPreviewCentersEachLanguageOnItsComparisonLine(t *testing.T) {
	root := t.TempDir()
	for lang, text := range map[string]string{
		"en": "Introduction\n\n## Setup {#setup}\nFirst part\ncontinued\n\nSign\nin here\n",
		"ja": "## 設定 {#setup}\n前の段落\n\nログイン\n\n次の段落\n",
		"ko": "소개\n\n## 설정 {#setup}\n첫 부분\n이어서\n\n다음 단계\n로그인\n",
	} {
		dir := filepath.Join(root, lang)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "guide.md"), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	tree := documents.Tree{Config: config.Config{
		Root: root, Origin: "en", Targets: []string{"ja", "ko"},
		Context: map[string]config.Context{"ja": {Before: 2, After: 2}},
	}}
	var out strings.Builder
	err := pattern(t, "here").Preview(&out, tree, Match{Path: "guide.md", Line: 8})
	if err != nil {
		t.Fatal(err)
	}
	want := "=== EN (en/guide.md:8) ===\n>    8 | in \x1b[1;31mhere\x1b[0m\n\n" +
		"=== JA (ja/guide.md:4) ===\n     2 | 前の段落\n     3 | \n\x1b[1;33m>    4 | ログイン\x1b[0m\n     5 | \n     6 | 次の段落\n\n" +
		"=== KO (ko/guide.md:8) ===\n\x1b[1;33m>    8 | 로그인\x1b[0m\n"
	if got := out.String(); got != want {
		t.Fatalf("preview = %q, want %q", got, want)
	}
}
