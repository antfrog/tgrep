package documents

import (
	"regexp"
	"strings"
)

// BacktickFence tracks the backtick fences excluded from Markdown search. A shorter
// fence, or one with an info string, cannot close the current block.
func BacktickFence(line string, open int) (width int, delimiter bool) {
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

type anchor struct {
	line, level int
	key         string
}

var (
	atxHeading  = regexp.MustCompile(`^(#{1,6})[ \t]+(.+)$`)
	headingID   = regexp.MustCompile(`\{\s*#([^\s}]+)\s*\}\s*$`)
	punctuation = regexp.MustCompile(`[^\pL\pN\s_-]`)
	htmlID      = regexp.MustCompile(`(?i)^<a(?:\s+[^>]*?)?\s+(?:id|name)\s*=\s*(?:"([^"]+)"|'([^']+)')`)
)

func standaloneComment(line string) bool {
	return strings.HasPrefix(line, "<!--") && strings.HasSuffix(line, "-->")
}

func anchors(lines []string) []anchor {
	var found []anchor
	block := 0
	for i, raw := range lines {
		var delimiter bool
		block, delimiter = BacktickFence(raw, block)
		if block != 0 || delimiter {
			continue
		}
		s := strings.TrimLeft(raw, " ")
		if len(raw)-len(s) > 3 {
			continue
		}
		s = strings.TrimRight(s, " \t\r")
		if h := atxHeading.FindStringSubmatch(s); h != nil {
			title := strings.TrimSpace(strings.TrimRight(h[2], "#"))
			// A translated heading may explicitly use the English heading's implicit ID.
			key := ""
			if id := headingID.FindStringSubmatch(title); id != nil {
				key = id[1]
			} else {
				words := punctuation.ReplaceAllString(strings.ToLower(title), "")
				key = strings.Join(strings.Fields(words), "-")
			}
			found = append(found, anchor{i, len(h[1]), key})
		} else if standaloneComment(s) {
			found = append(found, anchor{i, 0, s})
		} else if id := htmlID.FindStringSubmatch(s); id != nil {
			found = append(found, anchor{i, 0, id[1] + id[2]})
		}
	}
	return found
}
