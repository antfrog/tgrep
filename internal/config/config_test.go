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
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.OriginDir() != "/home/example/docs/en" || c.Action != "edit" || !slices.Equal(c.Targets, []string{"ko", "pt-BR"}) {
		t.Fatalf("unexpected config: %+v", c)
	}
	if c.Context["pt-BR"] != (Context{2, 0}) || c.Context["ko"] != (Context{2, 3}) {
		t.Fatalf("context: %+v", c.Context)
	}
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
