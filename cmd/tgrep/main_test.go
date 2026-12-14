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
	// Queries from direct runs are saved in history and selectable with no arguments.
	histFile := filepath.Join(root, ".local/state/tgrep/history")
	histData, err := os.ReadFile(histFile)
	if err != nil {
		t.Fatalf("read history: %v", err)
	}
	if string(histData) != "zero matches\nsign (in|out)\n" {
		t.Fatalf("history = %q", string(histData))
	}

	// With no arguments, tgrep picks from history and searches the selected query.
	writeFile(t, filepath.Join(root, "en/sign/doc"), "SIGN IN: matched\n", 0644)
	writeFile(t, filepath.Join(root, "ja/sign/doc"), "ログイン\n", 0644)
	out, log, code = invoke(t, root, []string{"FZF_DEFAULT_OPTS=--filter=sign", "TGREP_ENTER_ACTION=print"}, nil)
	if code != 0 || out != "./en/sign/doc:1:SIGN IN: matched\n" {
		t.Fatalf("no-arg history search: %d %q %q", code, out, log)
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
	// Missing directories are also reported before opening the history picker.
	out, log, code = invoke(t, root, env, nil)
	if code != 1 || out != "" || !strings.Contains(log, "./ja") {
		t.Fatalf("missing ja without query: exit %d, stdout %q, stderr %q", code, out, log)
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

func TestComparisonPaneNavigation(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "en/doc"), "line 1\nhit\n", 0644)
	writeFile(t, filepath.Join(root, "ko/doc"), "첫 줄\n일치\n", 0644)
	checkComparison(t, root, `call assert_equal(1, winnr())
call assert_equal('en/doc', bufname())
execute "normal \<C-l>"
call assert_equal(2, winnr())
call assert_equal('ko/doc', bufname())
execute "normal \<C-h>"
call assert_equal(1, winnr())
call assert_equal('en/doc', bufname())
normal s
call assert_equal(0, g:linked_scroll)
call assert_match('Ctrl-h/l', &tabline)
execute "normal \<C-l>"
call assert_equal(2, winnr())
call assert_equal('ko/doc', bufname())
execute "normal \<C-h>"
call assert_equal(1, winnr())
call assert_equal('en/doc', bufname())
execute "normal \<Right>"
call assert_equal(2, winnr())
execute "normal \<Left>"
call assert_equal(1, winnr())
`, []string{"TGREP_QUERY=hit", "TGREP_TARGET_LANGS=ko"}, []string{"--_compare", "1", "doc", "2"})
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

func runPTYScenario(t *testing.T, root string, env, args []string, script string) (int, string) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 unavailable")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	driver := filepath.Join(root, "pty_driver.py")
	writeFile(t, driver, script, 0644)
	cmd := exec.Command(python, append([]string{driver, self}, args...)...)
	cmd.Dir = root
	cmd.Env = append([]string{
		"TGREP_TEST_PROCESS=1",
		"HOME=" + root,
		"PATH=" + filepath.Join(root, "bin"),
		"SHELL=/bin/sh",
		"LC_ALL=C",
		"TERM=xterm-256color",
	}, env...)
	out, err := cmd.CombinedOutput()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

func TestInteractiveHistoryNavigation(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "en/alpha.md"), "alpha line\n", 0644)
	writeFile(t, filepath.Join(root, "ko/alpha.md"), "알파 줄\n", 0644)
	writeFile(t, filepath.Join(root, "en/beta.md"), "beta line\n", 0644)
	writeFile(t, filepath.Join(root, "ko/beta.md"), "베타 줄\n", 0644)
	writeFile(t, filepath.Join(root, ".config/tgrep/config"), "TGREP_TARGET_LANGS=ko\n", 0644)
	histFile := filepath.Join(root, ".local/state/tgrep/history")
	writeFile(t, histFile, "alpha\n", 0644)

	// Stub vim records comparison invocations and returns immediately.
	compareLog := filepath.Join(root, "compare.log")
	writeFile(t, filepath.Join(root, "bin/vim"), "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \""+compareLog+"\"\n", 0755)

	const ptyHelper = `import fcntl, os, pty, re, select, struct, sys, termios, time

ansi = re.compile(r'\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07|\x1b[()][A-Z0-9]')
def clean(data):
    return ansi.sub('', data.decode('utf-8', errors='replace'))

def run_session(argv, steps):
    pid, fd = pty.fork()
    if pid == 0:
        os.execvp(argv[0], argv)
    fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack('HHHH', 30, 100, 0, 0))
    buf = bytearray()
    def wait_for(needle, timeout=8.0):
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            r, _, _ = select.select([fd], [], [], 0.05)
            if r:
                try:
                    chunk = os.read(fd, 4096)
                    if not chunk:
                        break
                    buf.extend(chunk)
                except OSError:
                    break
            if needle in clean(buf):
                return
        raise AssertionError(f"timed out waiting for {needle!r}; got:\n{clean(buf)}")

    for action, payload in steps:
        if action == 'wait':
            wait_for(payload)
        elif action == 'clear':
            buf.clear()
        elif action == 'send':
            os.write(fd, payload)
        elif action == 'sleep':
            time.sleep(payload)

    deadline = time.monotonic() + 8.0
    status = None
    while time.monotonic() < deadline:
        r, _, _ = select.select([fd], [], [], 0.05)
        if r:
            try:
                chunk = os.read(fd, 4096)
                if chunk:
                    buf.extend(chunk)
            except OSError:
                pass
        done_pid, st = os.waitpid(pid, os.WNOHANG)
        if done_pid == pid:
            status = st
            break
    if status is None:
        os.kill(pid, 9)
        os.waitpid(pid, 0)
        raise AssertionError(f"process did not exit; got:\n{clean(buf)}")
    os.close(fd)
    return os.waitstatus_to_exitcode(status)
`

	// 1. No args: History -> Results -> Compare (F1) -> Results -> Esc -> History -> new query -> Results -> Esc -> History -> Esc -> exit 0
	t.Run("history_results_compare_back", func(t *testing.T) {
		script := ptyHelper + `
code = run_session(sys.argv[1:], [
    ('wait', 'Search>'),
    ('wait', 'alpha'),
    ('clear', None),
    ('send', b'\r'),
    ('wait', 'alpha.md:1'),
    ('wait', 'Esc · history'),
    ('clear', None),
    ('send', b'\x1bOP'),  # F1 -> stub vim -> returns to Results
    ('wait', 'alpha.md:1'),
    ('clear', None),
    ('send', b'\x1b'),    # Esc from Results -> back to History
    ('wait', 'Search>'),
    ('wait', '1/1'),
    ('clear', None),
    ('send', b'beta'),    # New query not in history
    ('wait', '0/1'),
    ('clear', None),
    ('send', b'\r'),
    ('wait', 'beta.md:1'),
    ('clear', None),
    ('send', b'\x1b'),    # Esc from Results -> back to History
    ('wait', 'Search>'),
    ('wait', 'beta'),
    ('send', b'\x1b'),    # Esc from History -> exit
])
sys.exit(code)
`
		code, out := runPTYScenario(t, root, nil, nil, script)
		if code != 0 {
			t.Fatalf("history flow: exit %d, output:\n%s", code, out)
		}
		logBytes, err := os.ReadFile(compareLog)
		if err != nil || !strings.Contains(string(logBytes), "en/alpha.md") {
			t.Fatalf("compare not invoked: err=%v, log=%q", err, string(logBytes))
		}
		histBytes, err := os.ReadFile(histFile)
		if err != nil || string(histBytes) != "beta\nalpha\n" {
			t.Fatalf("history after flow = %q (err=%v), want %q", string(histBytes), err, "beta\nalpha\n")
		}
	})

	// 2. Direct query: Results -> Esc -> exits immediately without returning to history.
	t.Run("direct_query_exits_on_esc", func(t *testing.T) {
		script := ptyHelper + `
code = run_session(sys.argv[1:], [
    ('wait', 'alpha.md:1'),
    ('send', b'\x1b'),
])
sys.exit(code)
`
		code, out := runPTYScenario(t, root, nil, []string{"alpha"}, script)
		if code != 130 {
			t.Fatalf("direct query esc: exit %d, output:\n%s", code, out)
		}
		// Direct query moved "alpha" back to the top of history.
		histBytes, err := os.ReadFile(histFile)
		if err != nil || string(histBytes) != "alpha\nbeta\n" {
			t.Fatalf("history after direct search = %q (err=%v), want %q", string(histBytes), err, "alpha\nbeta\n")
		}
	})

	// 3. Invalid regex in history mode shows error and returns to history without saving.
	t.Run("invalid_regex_returns_to_history", func(t *testing.T) {
		script := ptyHelper + `
code = run_session(sys.argv[1:], [
    ('wait', 'Search>'),
    ('wait', '2/2'),
    ('clear', None),
    ('send', b'[unclosed'),
    ('wait', '0/2'),
    ('clear', None),
    ('send', b'\r'),
    ('wait', 'Esc to return'),
    ('clear', None),
    ('send', b'\x1b'),
    ('wait', 'Search>'),
    ('send', b'\x1b'),
])
sys.exit(code)
`
		code, out := runPTYScenario(t, root, nil, nil, script)
		if code != 0 {
			t.Fatalf("invalid regex flow: exit %d, output:\n%s", code, out)
		}
		histBytes, err := os.ReadFile(histFile)
		if err != nil || string(histBytes) != "alpha\nbeta\n" {
			t.Fatalf("history polluted by invalid regex: %q (err=%v)", string(histBytes), err)
		}
	})

	// 4. Empty history allows typing a brand-new query and returning to history.
	t.Run("empty_history_first_run", func(t *testing.T) {
		emptyHist := filepath.Join(root, "empty.history")
		script := ptyHelper + `
code = run_session(sys.argv[1:], [
    ('wait', 'Search>'),
    ('clear', None),
    ('send', b'alpha'),
    ('wait', 'Search> alpha'),
    ('clear', None),
    ('send', b'\r'),
    ('wait', 'alpha.md:1'),
    ('clear', None),
    ('send', b'\x1b'),
    ('wait', 'Search>'),
    ('wait', 'alpha'),
    ('send', b'\x1b'),
])
sys.exit(code)
`
		code, out := runPTYScenario(t, root, []string{"TGREP_HISTORY_FILE=" + emptyHist}, nil, script)
		if code != 0 {
			t.Fatalf("empty history flow: exit %d, output:\n%s", code, out)
		}
		histBytes, err := os.ReadFile(emptyHist)
		if err != nil || string(histBytes) != "alpha\n" {
			t.Fatalf("empty history file = %q (err=%v), want %q", string(histBytes), err, "alpha\n")
		}
	})
}
