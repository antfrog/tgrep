package config

import (
	"slices"
	"testing"
)

func TestLanguageSettings(t *testing.T) {
	t.Setenv("HOME", "/home/example")
	t.Setenv("TGREP_DOCS_DIR", "~/docs")
	t.Setenv("TGREP_ORIGIN_LANG", "en")
	t.Setenv("TGREP_TARGET_LANGS", " ko, ,pt-BR ")
	t.Setenv("TGREP_ENTER_ACTION", "")
	t.Setenv("TGREP_BEFORE_LINES", "2")
	t.Setenv("TGREP_AFTER_LINES", "")
	t.Setenv("TGREP_AFTER_LINES_PT_BR", "0")
	t.Setenv("DOCS_EN_ROOT", "")
	t.Setenv("DOCS_KO_ROOT", "locales/korean")
	t.Setenv("DOCS_PT_BR_ROOT", "~/pt-BR docs")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Root != "/home/example/docs" || c.Action != "edit" || !slices.Equal(c.Targets, []string{"ko", "pt-BR"}) {
		t.Fatalf("unexpected config: %+v", c)
	}
	if c.Context["pt-BR"] != (Context{2, 0}) || c.Context["ko"] != (Context{2, 3}) {
		t.Fatalf("context: %+v", c.Context)
	}
	for lang, want := range map[string]string{
		"en": "en/guide", "ko": "locales/korean/guide", "pt-BR": "/home/example/pt-BR docs/guide",
	} {
		if got := c.DocumentPath(lang, "guide"); got != want {
			t.Errorf("%s document path = %q, want %q", lang, got, want)
		}
	}
}

func TestHistoryFileSettings(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		t.Setenv("HOME", "/home/example")
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("TGREP_HISTORY_FILE", "")
		c, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		want := "/home/example/.local/state/tgrep/history"
		if c.HistoryFile != want {
			t.Fatalf("HistoryFile = %q, want %q", c.HistoryFile, want)
		}
	})
	t.Run("xdg", func(t *testing.T) {
		t.Setenv("HOME", "/home/example")
		t.Setenv("XDG_STATE_HOME", "~/state")
		t.Setenv("TGREP_HISTORY_FILE", "")
		c, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		want := "/home/example/state/tgrep/history"
		if c.HistoryFile != want {
			t.Fatalf("HistoryFile = %q, want %q", c.HistoryFile, want)
		}
	})
	t.Run("override", func(t *testing.T) {
		t.Setenv("HOME", "/home/example")
		t.Setenv("XDG_STATE_HOME", "/var/state")
		t.Setenv("TGREP_HISTORY_FILE", "~/.cache/tgrep.hist")
		c, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		want := "/home/example/.cache/tgrep.hist"
		if c.HistoryFile != want {
			t.Fatalf("HistoryFile = %q, want %q", c.HistoryFile, want)
		}
	})
}

func TestInvalidSettings(t *testing.T) {
	for key, value := range map[string]string{"TGREP_ENTER_ACTION": "open", "TGREP_BEFORE_LINES": "-1", "TGREP_AFTER_LINES_EN": "1.5"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv("TGREP_ORIGIN_LANG", "en")
			t.Setenv(key, value)
			if _, err := Load(); err == nil {
				t.Fatal("accepted invalid setting")
			}
		})
	}
}
