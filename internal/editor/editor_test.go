package editor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEditorCommand(t *testing.T) {
	path := "/some docs/ko/a:b.md"
	exe := filepath.Join(t.TempDir(), "my editor")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		editor string
		want   []string
	}{
		{"", []string{"vi", "+7", path}},
		{"nvim -c 'set wrap'", []string{"nvim", "-c", "set wrap", "+7", path}},
		{"code-insiders --wait", []string{"code-insiders", "--wait", "--goto", path + ":7:1"}},
		{"custom '$HOME' '$(date)'", []string{"custom", "$HOME", "$(date)", path}},
		{exe, []string{exe, path}},
	} {
		args, err := command(tc.editor, path, 7)
		if err != nil || !slices.Equal(args, tc.want) {
			t.Errorf("%q: %q, %v; want %q", tc.editor, args, err, tc.want)
		}
	}
}
