package documents

import (
	"os"
	"strings"
)

// ComparisonLine locates the English search result in the Japanese document.
// Both the input and returned line numbers are one-based, as in Vim.
func (t Tree) ComparisonLine(lang, path string, line int) (int, error) {
	sourceLang, _, _ := strings.Cut(t.Config.Origin, "-")
	targetLang, _, _ := strings.Cut(lang, "-")
	if !strings.EqualFold(sourceLang, "en") || !strings.EqualFold(targetLang, "ja") {
		return line, nil
	}
	source, err := readLines(t.Path(t.Config.Origin, path))
	if err != nil {
		return 0, err
	}
	target, err := readLines(t.Path(lang, path))
	if err != nil {
		return 0, err
	}
	return alignedLine(source, target, line), nil
}

func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n"), nil
}

// A repeated ID is ambiguous. Only use IDs that identify one line per document.
func uniqueLines(marks []anchor) map[string]int {
	lines := make(map[string]int)
	for _, a := range marks {
		if _, seen := lines[a.key]; seen {
			lines[a.key] = -1
		} else if a.key != "" {
			lines[a.key] = a.line
		}
	}
	return lines
}

type linePair struct{ source, target int }

func headingsBetween(marks []anchor, start, end, level int) []anchor {
	var headings []anchor
	for _, a := range marks {
		if a.line > start && a.line < end && a.level == level {
			headings = append(headings, a)
		}
	}
	return headings
}

// Bracket the hit with shared anchors. Within that interval, translated
// headings can also serve as anchors when their count and levels agree.
func section(source, target []string, hit int) (linePair, linePair) {
	left, right := anchors(source), anchors(target)
	originIDs, targetIDs := uniqueLines(left), uniqueLines(right)
	start, end := linePair{-1, -1}, linePair{len(source), len(target)}
	for _, a := range left {
		n, ok := targetIDs[a.key]
		if !ok || n < 0 || originIDs[a.key] != a.line {
			continue
		}
		if a.line <= hit {
			start = linePair{a.line, n}
		} else if n > start.target {
			end = linePair{a.line, n}
			break
		}
	}
	// Pair sibling headings from the outermost level inward. A different
	// subsection count does not invalidate already matched parent headings.
	for level := 1; level <= 6; level++ {
		src := headingsBetween(left, start.source, end.source, level)
		dst := headingsBetween(right, start.target, end.target, level)
		if len(src) != len(dst) {
			break
		}
		for i, a := range src {
			if a.line > hit {
				end = linePair{a.line, dst[i].line}
				break
			}
			start = linePair{a.line, dst[i].line}
		}
	}
	return start, end
}

type paragraph struct{ first, last int }

func paragraphs(lines []string) []paragraph {
	var result []paragraph
	for i := 0; i < len(lines); i++ {
		text := strings.TrimSpace(lines[i])
		if text == "" {
			continue
		}
		first := i
		for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
			i++
		}
		// A section marker may appear in just one language. It has no translated prose.
		if first == i && standaloneComment(text) {
			continue
		}
		result = append(result, paragraph{first, i})
	}
	return result
}

func alignedLine(source, target []string, line int) int {
	hit := min(max(0, line-1), len(source)-1)
	start, end := section(source, target, hit)
	if start.source == hit {
		return max(1, start.target+1)
	}
	base := start.target + 1
	targetText := target[base:end.target]
	dst := paragraphs(targetText)
	if len(dst) == 0 {
		// An omitted section has only its heading (or the start of the file).
		return max(1, start.target+1)
	}
	src := paragraphs(source[start.source+1 : end.source])
	offset := hit - (start.source + 1)
	for i, p := range src {
		if i == len(dst) {
			return base + dst[i-1].last + 1
		}
		q := dst[i]
		if offset < p.first {
			return base + max(0, q.first-1) + 1
		}
		if offset <= p.last {
			return base + min(q.first+offset-p.first, q.last) + 1
		}
	}
	return base + len(targetText)
}
