// Package editor opens translations and the read-only Vim comparison.
package editor

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/junegunn/go-shellwords"
)

func command(editor, path string, line int) ([]string, error) {
	if editor == "" {
		editor = "vi"
	}
	args := []string{editor}
	info, err := os.Stat(editor)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		args, err = shellwords.Parse(editor)
		if err != nil {
			return nil, err
		}
	}
	if len(args) == 0 {
		return nil, errors.New("empty editor command")
	}
	n := strconv.Itoa(line)
	switch filepath.Base(args[0]) {
	case "vi", "vim", "gvim", "nvim", "nano", "emacs", "emacsclient":
		return append(args, "+"+n, path), nil
	case "code", "code-insiders", "codium", "cursor":
		return append(args, "--goto", path+":"+n+":1"), nil
	default:
		return append(args, path), nil
	}
}

func Edit(path string, line int) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	args, err := command(os.Getenv("EDITOR"), abs, line)
	if err != nil {
		return err
	}
	exe, err := exec.LookPath(args[0])
	if err != nil {
		return err
	}
	return syscall.Exec(exe, args, os.Environ())
}

//go:embed compare.vim
var comparison string

func Compare(root, origin, target string, sourceLine, targetLine int) error {
	script, err := os.CreateTemp("", "tgrep-*.vim")
	if err != nil {
		return err
	}
	defer os.Remove(script.Name())
	_, err = script.WriteString(comparison)
	closeErr := script.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	cmd := exec.Command("vim", "-u", "NONE", "-i", "NONE", "-n", "-m", "-O",
		"--cmd", "set nocompatible nomodeline ttimeout ttimeoutlen=80 shortmess+=F",
		"-S", script.Name(), "-c", fmt.Sprintf("call OpenComparison(%d, %d)", sourceLine, targetLine), "--", origin, target)
	if !filepath.IsAbs(origin) || !filepath.IsAbs(target) {
		cmd.Dir = root
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
