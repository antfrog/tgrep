package documents

import (
	"strings"
	"testing"

	"github.com/antfrog/tgrep/internal/config"
)

func TestAlignedLine(t *testing.T) {
	for _, tt := range []struct {
		name, source, target string
		hit, want            int
	}{
		{"shorter paragraph", "start\n\nfirst\nsecond\nthird\n\nlater", "最初\n\n一行にまとめた訳\n\n次", 5, 3},
		{"within paragraph", "a\nb\nc\n\nd\ne", "冒頭\n \t\n\nい\nろ\nは", 6, 5},
		{"shared ID on heading", "extra\n\nparagraph\n\n## Heading {#one}\nhit", "## 見出し {#one}\n該当行", 6, 2},
		{"English implicit heading ID", "extra\n\n## What's next?\nread on", "## 次のステップ {#whats-next}\n次へ\n## 補足", 3, 1},
		{"translated headings by structure", "extra\n\nparagraph\n\n## First\nfirst\n\n### Second\nhit", "## 初め\n一\n### 次\n該当行", 9, 4},
		{"translated parent with different subsection counts", "## Intro\n\nextra\n\nparagraph\n\n## Using Pods\n\nhit\n\n### Note", "## はじめに\n一\n## Podを使用する\n\n該当行", 9, 5},
		{"nearest shared HTML anchor", "<a name='one'></a>\nextra\n\nparagraph\n<a id=\"two\"></a>\nhit", "<a id='one'></a>\n一\n<a name='two'></a>\n二", 6, 4},
		{"shared section marker", "first\n\nextra\n<!-- body -->\nmatched", "<!-- body -->\n該当行", 5, 2},
		{"untranslated section marker", "---\ntitle: Pods\n---\n\n<!-- overview -->\n\nfirst\n\nsecond", "---\ntitle: Pod\n---\n\n最初\n\n次", 7, 5},
		{"missing paragraph stays before next anchor", "## A {#a}\n\none\n\nextra\n\n## B {#b}", "## あ {#a}\n\n一\n\n## い {#b}", 5, 3},
		{"omitted section", "## A {#a}\none\n## B {#b}", "## あ {#a}\n## い {#b}", 2, 1},
		{"blank line between paragraphs", "one\nwrap\n\n\nhit", "一\n\n次", 3, 2},
		{"empty translation", "one\ntwo", "", 2, 1},
		{"longer translation", "## A\nhit", "追加\n\n## あ\n該当行", 2, 4},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := alignedLine(strings.Split(tt.source, "\n"), strings.Split(tt.target, "\n"), tt.hit)
			if got != tt.want {
				t.Fatalf("source line %d maps to %d, want %d", tt.hit, got, tt.want)
			}
		})
	}
}

func TestCodeSampleDoesNotDefineAnchor(t *testing.T) {
	source := []string{"## Start {#start}", "intro", "", "````md", "## Example {#fake}", "```", "````", "", "hit"}
	target := []string{"## 開始 {#start}", "導入", "", "コード例", "", "該当行", "", "## 例 {#fake}"}
	if got := alignedLine(source, target, 9); got != 6 {
		t.Fatalf("mapped past the code sample to line %d, want 6", got)
	}
}

func TestOtherLanguagePairsKeepLineNumber(t *testing.T) {
	for _, pair := range [][2]string{{"en", "ko"}, {"ja", "en"}, {"ko", "ja"}} {
		tree := Tree{Config: config.Config{Origin: pair[0]}}
		if line, err := tree.ComparisonLine(pair[1], "doc", 12); line != 12 || err != nil {
			t.Fatalf("%s to %s: %d, %v", pair[0], pair[1], line, err)
		}
	}
}
