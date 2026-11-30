package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Run the real entry point in subprocesses, including fzf's callbacks.
func TestMain(m *testing.M) {
	if os.Getenv("TGREP_TEST_PROCESS") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func writeFile(t *testing.T, path, data string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func invoke(t *testing.T, root string, env, args []string) (string, string, int) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, args...)
	cmd.Dir = root
	cmd.Env = append([]string{"TGREP_TEST_PROCESS=1", "HOME=" + root, "PATH=" + filepath.Join(root, "bin"), "SHELL=/bin/sh", "LC_ALL=C", "TERM=xterm-256color"}, env...)
	var out, log strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &log
	err = cmd.Run()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return out.String(), log.String(), cmd.ProcessState.ExitCode()
}

func TestCLI(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rel := "guide/a:b's file"
	writeFile(t, filepath.Join(root, "en", rel), "before\nSIGN IN: now\nafter\n", 0644)
	writeFile(t, filepath.Join(root, "ja", rel), "前\nログイン\n次\n", 0644)
	if err := os.Mkdir(filepath.Join(root, "ko"), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(root, ".config/tgrep/config")
	writeFile(t, cfg, "TGREP_TARGET_LANGS=ko,ja\nTGREP_ENTER_ACTION=edit\nTGREP_AFTER_LINES_JA=0\n", 0644)
	env := []string{"FZF_DEFAULT_OPTS=--filter=guide", "TGREP_ENTER_ACTION=print"}
	out, log, code := invoke(t, root, env, []string{"sign (in|out)"})
	if code != 0 || out != "./en/"+rel+":2:SIGN IN: now\n" {
		t.Fatalf("print: %d %q %q", code, out, log)
	}
	_, _, code = invoke(t, root, env, []string{"zero matches"})
	if code != 1 {
		t.Fatalf("no matches: exit %d", code)
	}
	_, log, code = invoke(t, root, env, nil)
	if code != 1 || !strings.HasPrefix(log, "Usage:") {
		t.Fatalf("usage: %d %q", code, log)
	}

	editor := filepath.Join(root, "bin", "code")
	writeFile(t, editor, "#!/bin/sh\nprintf '%s\\n' \"$@\"\n", 0755)
	out, log, code = invoke(t, root, []string{"FZF_DEFAULT_OPTS=--filter=guide", "EDITOR=code --wait"}, []string{"sign in"})
	want := "--wait\n--goto\n" + filepath.Join(root, "ja", rel) + ":2:1\n"
	if code != 0 || out != want {
		t.Fatalf("edit: %d %q %q, want %q", code, out, log, want)
	}

	// A callback inherits resolved settings. Reading the config again would fail.
	writeFile(t, cfg, "exit 9\n", 0644)
	out, log, code = invoke(t, root, []string{"TGREP_QUERY=sign in", "TGREP_BEFORE_LINES=0", "TGREP_AFTER_LINES=0"}, []string{"--_preview", rel, "2"})
	want = "=== EN (en/" + rel + ":2) ===\n>    2 | \x1b[1;31mSIGN IN\x1b[0m: now\n\n=== JA (ja/" + rel + ":2) ===\n\x1b[1;33m>    2 | ログイン\x1b[0m\n"
	if code != 0 || out != want {
		t.Fatalf("preview: %d %q %q", code, out, log)
	}
}

func TestMissingTargetDirectory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "en/doc"), "Sign in\n", 0644)
	writeFile(t, filepath.Join(root, "ko/doc"), "로그인\n", 0644)
	env := []string{"TGREP_ENTER_ACTION=print", "FZF_DEFAULT_OPTS=--filter=doc"}
	out, log, code := invoke(t, root, env, []string{"sign in"})
	if code != 1 || out != "" {
		t.Fatalf("missing ja: exit %d, stdout %q, stderr %q", code, out, log)
	}
	for _, want := range []string{"./ja", "~/.config/tgrep/config", "TGREP_DOCS_DIR", "TGREP_TARGET_LANGS=ko"} {
		if !strings.Contains(log, want) {
			t.Errorf("missing %q in stderr: %q", want, log)
		}
	}
	writeFile(t, filepath.Join(root, ".config/tgrep/config"), "TGREP_TARGET_LANGS=ko\n", 0644)
	out, log, code = invoke(t, root, env, []string{"sign in"})
	if code != 0 || out != "./en/doc:1:Sign in\n" {
		t.Fatalf("configured target: exit %d, stdout %q, stderr %q", code, out, log)
	}
}

func TestZshConfig(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh unavailable")
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "src/en/doc"), "HIT\n", 0644)
	writeFile(t, filepath.Join(root, "src/korean/docs/doc"), "번역\n", 0644)
	if err := os.Mkdir(filepath.Join(root, "src/ja"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(zsh, filepath.Join(root, "bin/zsh")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, ".config/tgrep/config"), `[[ $1 == hit ]] || exit 33
langs=(ko ja)
TGREP_TARGET_LANGS=${(j:,:)langs}
TGREP_DOCS_DIR="$HOME/src"
DOCS_KO_ROOT=korean/docs
TGREP_ENTER_ACTION=edit
`, 0644)
	out, log, code := invoke(t, root, []string{"TGREP_ENTER_ACTION=print", "FZF_DEFAULT_OPTS=--filter=doc"}, []string{"hit"})
	if code != 0 || out != filepath.Join(root, "src/en/doc")+":1:HIT\n" {
		t.Fatalf("%d %q %q", code, out, log)
	}
}

func TestPerLanguageRoots(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const rel = "guide/setup.md"
	source := filepath.Join(root, "docs/source pages", rel)
	japanese := filepath.Join(root, "japanese checkout")
	writeFile(t, source, "Sign\nin here\n", 0644)
	writeFile(t, filepath.Join(japanese, rel), "ログイン\n", 0644)
	writeFile(t, filepath.Join(root, "docs/ko", rel), "여기에서\n로그인\n", 0644)
	writeFile(t, filepath.Join(root, ".config/tgrep/config"), `TGREP_DOCS_DIR=docs
TGREP_TARGET_LANGS=ja,ko
DOCS_EN_ROOT='source pages'
DOCS_JA_ROOT=other
`, 0644)
	env := []string{"DOCS_JA_ROOT=" + japanese, "FZF_DEFAULT_OPTS=--filter=setup"}
	out, log, code := invoke(t, root, append(env, "TGREP_ENTER_ACTION=print"), []string{"here"})
	if code != 0 || out != "docs/source pages/"+rel+":2:in here\n" {
		t.Fatalf("print: %d %q %q", code, out, log)
	}
	writeFile(t, filepath.Join(root, "bin/vi"), "#!/bin/sh\nprintf '%s\\n' \"$@\"\n", 0755)
	out, log, code = invoke(t, root, append(env, "EDITOR=vi"), []string{"here"})
	if code != 0 || out != "+2\n"+filepath.Join(japanese, rel)+"\n" {
		t.Fatalf("edit: %d %q %q", code, out, log)
	}

	// Picker callbacks inherit the values already resolved by the shell config.
	callback := []string{"TGREP_DOCS_DIR=docs", "TGREP_TARGET_LANGS=ja,ko", "DOCS_EN_ROOT=source pages", "DOCS_JA_ROOT=" + japanese,
		"TGREP_BEFORE_LINES=0", "TGREP_AFTER_LINES=0", "TGREP_QUERY=here"}
	out, log, code = invoke(t, root, callback, []string{"--_preview", rel, "2"})
	want := "=== EN (source pages/" + rel + ":2) ===\n>    2 | in \x1b[1;31mhere\x1b[0m\n\n" +
		"=== JA (" + filepath.Join(japanese, rel) + ":1) ===\n\x1b[1;33m>    1 | ログイン\x1b[0m\n\n" +
		"=== KO (ko/" + rel + ":2) ===\n\x1b[1;33m>    2 | 로그인\x1b[0m\n"
	if code != 0 || out != want {
		t.Fatalf("preview: %d %q %q, want %q", code, out, log, want)
	}
	t.Run("compare", func(t *testing.T) {
		checkComparison(t, root, `call assert_equal('source pages/guide/setup.md', bufname())
call assert_equal(2, line('.'))
wincmd l
call assert_equal($DOCS_JA_ROOT . '/guide/setup.md', expand('%:p'))
call assert_equal(1, line('.'))
`, callback, []string{"--_compare", "1", rel, "2"})
	})
}

func checkComparison(t *testing.T, root, check string, env, args []string) {
	t.Helper()
	vim, err := exec.LookPath("vim")
	if err != nil {
		t.Skip("vim unavailable")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Let Vim open the real embedded script with the comparison's arguments,
	// then inspect its windows after startup without requiring a terminal.
	writeFile(t, filepath.Join(root, "bin/vim"), "#!/bin/sh\nexec \"$REAL_VIM\" -es --cmd 'autocmd VimEnter * execute \"source \" . fnameescape($HOME . \"/check.vim\")' \"$@\"\n", 0755)
	writeFile(t, filepath.Join(root, "check.vim"), check+"\ncall writefile(v:errors, $HOME . '/errors')\nqa!\n", 0644)
	_, log, code := invoke(t, root, append(env, "REAL_VIM="+vim, "TGREP_SCRIPT_PATH="+self, "LC_ALL=en_US.UTF-8"), args)
	issues, err := os.ReadFile(filepath.Join(root, "errors"))
	if code != 0 || err != nil || len(issues) > 0 {
		t.Fatalf("vim: exit %d, %v, %s %s", code, err, issues, log)
	}
}

func TestComparisonInVim(t *testing.T) {
	root := t.TempDir()
	origin := "\ufeffhi\r\n한 hi\r\n" + strings.Repeat("wrapped ", 60) + "\r\n"
	target := "Hi\n"
	writeFile(t, filepath.Join(root, "en/doc"), origin, 0644)
	writeFile(t, filepath.Join(root, "ja/doc"), target, 0644)
	checkComparison(t, root, `call assert_equal('en/doc', bufname())
call assert_equal(2, line('.'))
call assert_equal([1, 1, 2], getmatches()[0].pos1)
call assert_equal([2, 5, 2], getmatches()[0].pos2)
call assert_equal(1, g:linked_scroll)
wincmd l
call assert_equal('ja/doc', bufname())
call assert_equal([1, 1, 2], getmatches()[0].pos1)
call assert_equal(1, line('.'))
call assert_equal(2, line('$'))
call assert_true(strlen(getline(2)) > 0)
normal s
call assert_equal(0, g:linked_scroll)
call assert_equal(['Hi'], getline(1,'$'))
normal s
call assert_equal(1, g:linked_scroll)
call assert_true(&readonly && !&modifiable)
`, []string{"TGREP_QUERY=hi", "TGREP_TARGET_LANGS=ko,ja"}, []string{"--_compare", "2", "doc", "2"})
	for lang, want := range map[string]string{"en": origin, "ja": target} {
		b, err := os.ReadFile(filepath.Join(root, lang, "doc"))
		if err != nil || string(b) != want {
			t.Fatalf("comparison modified %s", lang)
		}
	}
}

func TestKoreanComparisonUsesSourceLine(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "en/doc"), "wrapped\nparagraph\n\nhit\n", 0644)
	writeFile(t, filepath.Join(root, "ko/doc"), "첫 문단\n\n다음 문단\n원문의 줄 번호\n", 0644)
	checkComparison(t, root, `call assert_equal(4, line('.'))
call assert_equal(4, getcurpos(win_getid(2))[1])
`, []string{"TGREP_QUERY=hit", "TGREP_TARGET_LANGS=ko,ja"}, []string{"--_compare", "1", "doc", "4"})
}

func TestJapaneseComparisonScroll(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "en/doc"), strings.Repeat("intro\n", 40)+"## Use pods {#pods}\n\nfirst paragraph\ncontinues\n\na matched\npassage\n\nnext\n"+strings.Repeat("tail\n", 25), 0644)
	writeFile(t, filepath.Join(root, "ja/doc"), strings.Repeat("冒頭\n", 16)+"## Pod の使用 {#pods}\n\n最初の段落\n\n該当する段落\n\n次\n"+strings.Repeat("末尾\n", 25), 0644)
	checkComparison(t, root, `call assert_equal(47, line('.'))
call assert_equal(21, getcurpos(win_getid(2))[1])
call assert_equal('該当する段落', getbufline(winbufnr(2), 21)[0])
normal! 49G
doautocmd CursorMoved
call assert_equal(23, getcurpos(win_getid(2))[1])
normal s
wincmd l
normal! 25G
doautocmd CursorMoved
call assert_equal(49, getcurpos(win_getid(1))[1])
normal s
call assert_equal(51, getcurpos(win_getid(1))[1])
doautocmd VimResized
call assert_equal(51, getcurpos(win_getid(1))[1])
`, []string{"TGREP_QUERY=passage", "TGREP_TARGET_LANGS=ja,ko"}, []string{"--_compare", "1", "doc", "47"})
}
