package search

/*
#include <locale.h>
#include <stdlib.h>
#include <regex.h>

static void init_locale(void) {
	setlocale(LC_CTYPE, "");
	setlocale(LC_COLLATE, "");
}

static int compile_ere(regex_t *re, const char *pattern) {
	int flags = REG_EXTENDED | REG_ICASE;
#ifdef __APPLE__
	flags |= REG_ENHANCED; // Apple's grep -E uses enhanced EREs.
#endif
	return regcomp(re, pattern, flags);
}

static int find_match(regex_t *re, const char *s, size_t len, size_t start, regmatch_t *m) {
	int flags = start ? REG_NOTBOL : 0;
#ifdef REG_STARTEND
	m->rm_so = start;
	m->rm_eo = len;
	int err = regexec(re, s, 1, m, flags | REG_STARTEND);
#else
	int err = regexec(re, s + start, 1, m, flags);
	if (!err) { m->rm_so += start; m->rm_eo += start; }
#endif
#ifdef REG_ILLSEQ
	// BSD grep skips a nonmatching byte sequence and continues with later lines.
	if (err == REG_ILLSEQ) return REG_NOMATCH;
#endif
	return err;
}
*/
import "C"

import (
	"errors"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"
)

var locale sync.Once

// Pattern uses the system's POSIX EREs, including locale-sensitive character
// classes and leftmost-longest matches. Offsets are bytes, as in grep and Vim.
type Pattern struct{ expressions []*C.regex_t }

func Compile(query string) (*Pattern, error) {
	locale.Do(func() { C.init_locale() })
	p := new(Pattern)
	for _, expr := range strings.Split(query, "\n") {
		if expr == "" {
			expr = "^"
		}
		raw := C.CString(expr)
		re := new(C.regex_t)
		code := C.compile_ere(re, raw)
		C.free(unsafe.Pointer(raw))
		if code != 0 {
			p.Close()
			return nil, regexError(code, re)
		}
		p.expressions = append(p.expressions, re)
	}
	return p, nil
}

func regexError(code C.int, re *C.regex_t) error {
	var message [256]C.char
	C.regerror(code, re, &message[0], C.size_t(len(message)))
	return errors.New(C.GoString(&message[0]))
}

func (p *Pattern) Close() {
	for _, re := range p.expressions {
		C.regfree(re)
	}
	p.expressions = nil
}

// scan returns whether the line matched. With a visitor, it also delivers
// nonempty, nonoverlapping byte ranges for coloring the original text.
func (p *Pattern) scan(line string, visit func(int, int)) (bool, error) {
	raw := C.CString(line)
	defer C.free(unsafe.Pointer(raw))
	matched := false
	for offset := 0; offset <= len(line); {
		start, end := -1, -1
		for _, re := range p.expressions {
			var m C.regmatch_t
			code := C.find_match(re, raw, C.size_t(len(line)), C.size_t(offset), &m)
			if code == C.REG_NOMATCH {
				continue
			}
			if code != 0 {
				return false, regexError(code, re)
			}
			if visit == nil {
				return true, nil
			}
			a, b := int(m.rm_so), int(m.rm_eo)
			if start < 0 || a < start || (a == start && b > end) {
				start, end = a, b
			}
		}
		if start < 0 {
			break
		}
		matched = true
		if start < end {
			visit(start, end)
			offset = end
			continue
		}
		if end == len(line) {
			break
		}
		_, width := utf8.DecodeRuneInString(line[end:])
		offset = end + width
	}
	return matched, nil
}
