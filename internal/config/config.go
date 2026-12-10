// Package config resolves tgrep's environment and per-language preview settings.
package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unicode"
)

type Context struct{ Before, After int }

type Config struct {
	Root          string
	Origin        string
	TargetList    string
	Action        string
	HistoryFile   string
	Targets       []string
	Context       map[string]Context
	LanguageRoots map[string]string
}

// Source re-enters the binary with settings from the user's shell config.
// An actual zsh can run existing configs including functions, arrays and substitutions.
func Source(self string, args []string) error {
	if os.Getenv("TGREP_INTERNAL_CONFIGURED") == "1" {
		return os.Unsetenv("TGREP_INTERNAL_CONFIGURED")
	}
	file := filepath.Join(os.Getenv("HOME"), ".config", "tgrep", "config")
	info, err := os.Stat(file)
	if os.IsNotExist(err) || (err == nil && !info.Mode().IsRegular()) {
		return nil
	}
	if err != nil {
		return err
	}

	shell, err := exec.LookPath("zsh")
	setup := "set -euo pipefail"
	exports := "typeset -gx -m 'TGREP_*' 'DOCS_*_ROOT' || true"
	if err != nil {
		shell = "/bin/sh"
		setup = "set -aeu"
		exports = ""
	}
	// Pass overrides and the executable as arguments, never as shell source.
	script := setup + "\n" + `load_tgrep_config() {
    while [ "$1" != -- ]; do shift; done
    shift 2
    . "$HOME/.config/tgrep/config"
    ` + exports + `
    if [ "${EDITOR+x}" ]; then export EDITOR; fi
}
load_tgrep_config "$@"
while [ "$1" != -- ]; do export "$1"; shift; done
shift
export TGREP_INTERNAL_CONFIGURED=1
exec "$@"
`
	argv := []string{shell, "-c", script, "tgrep"}
	for _, item := range os.Environ() {
		key, value, _ := strings.Cut(item, "=")
		languageRoot := strings.HasPrefix(key, "DOCS_") && strings.HasSuffix(key, "_ROOT")
		if value != "" && (strings.HasPrefix(key, "TGREP_") || languageRoot) {
			argv = append(argv, item)
		}
	}
	argv = append(argv, "--", self)
	return syscall.Exec(shell, append(argv, args...), os.Environ())
}

var nonKey = regexp.MustCompile(`[^A-Z0-9_]`)

func languageKey(lang string) string {
	return nonKey.ReplaceAllString(strings.ToUpper(lang), "_")
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~") {
		return os.Getenv("HOME") + path[1:]
	}
	return path
}

func setting(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func defaultHistoryFile() string {
	if state := os.Getenv("XDG_STATE_HOME"); state != "" {
		return filepath.Join(expandHome(state), "tgrep", "history")
	}
	home := os.Getenv("HOME")
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".local", "state", "tgrep", "history")
}

func Load() (Config, error) {
	c := Config{
		Root:          expandHome(setting("TGREP_DOCS_DIR", ".")),
		Origin:        setting("TGREP_ORIGIN_LANG", "en"),
		TargetList:    setting("TGREP_TARGET_LANGS", "ko,ja"),
		Action:        setting("TGREP_ENTER_ACTION", "edit"),
		HistoryFile:   expandHome(setting("TGREP_HISTORY_FILE", defaultHistoryFile())),
		Context:       make(map[string]Context),
		LanguageRoots: make(map[string]string),
	}
	if c.Action != "edit" && c.Action != "print" {
		return c, fmt.Errorf("TGREP_ENTER_ACTION must be 'edit' or 'print' (got '%s').", c.Action)
	}
	for _, lang := range strings.Split(c.TargetList, ",") {
		lang = strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, lang)
		if lang != "" {
			c.Targets = append(c.Targets, lang)
		}
	}
	for _, lang := range append([]string{c.Origin}, c.Targets...) {
		if root := os.Getenv("DOCS_" + languageKey(lang) + "_ROOT"); root != "" {
			c.LanguageRoots[lang] = expandHome(root)
		}
		before, err := lineCount(lang, "BEFORE")
		if err != nil {
			return c, err
		}
		after, err := lineCount(lang, "AFTER")
		if err != nil {
			return c, err
		}
		c.Context[lang] = Context{Before: before, After: after}
	}
	return c, nil
}

func lineCount(lang, side string) (int, error) {
	base := "TGREP_" + side + "_LINES"
	key := base + "_" + languageKey(lang)
	value := setting(key, setting(base, "3"))
	n, err := strconv.ParseUint(value, 10, strconv.IntSize-1)
	if err != nil {
		return 0, fmt.Errorf("%s and %s must be nonnegative integers (got '%s' for '%s').", base, key, value, lang)
	}
	return int(n), nil
}

// DocumentPath returns an absolute path or a path relative to Root.
func (c Config) DocumentPath(lang, rel string) string {
	dir := c.LanguageRoots[lang]
	if dir == "" {
		dir = lang
	}
	return filepath.Join(dir, rel)
}
