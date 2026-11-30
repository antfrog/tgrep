// Package picker runs the embedded fzf UI and its preview/comparison callbacks.
package picker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/antfrog/tgrep/internal/search"
	fzf "github.com/junegunn/fzf/src"
)

const Mode = "--_fzf"
const separator = "\x1f"

func Run(args []string) (int, error) {
	opts, err := fzf.ParseOptions(true, args)
	if err != nil {
		return fzf.ExitError, err
	}
	return fzf.Run(opts)
}

func Message(text string) (int, error) {
	opts, err := fzf.ParseOptions(false, []string{"--layout=reverse", "--border", "--margin=1,2", "--header=Esc to return"})
	if err != nil {
		return 1, err
	}
	opts.Input = make(chan string, 1)
	opts.Input <- text
	close(opts.Input)
	opts.Printer = func(string) {}
	return fzf.Run(opts)
}

func arguments(edit bool) []string {
	args := []string{Mode, "-i", "--ansi", "--read0", "--print0", "--delimiter=" + separator, "--with-nth={1}:{2}", "--accept-nth={1..}",
		"--preview", `"$TGREP_SCRIPT_PATH" --_preview {1} {2}`, "--preview-window=up:65%:wrap"}
	if _, err := exec.LookPath("vim"); err == nil {
		args = append(args, "--header=F1 / F2 · compare side by side",
			`--bind=f1:execute("$TGREP_SCRIPT_PATH" --_compare 1 {1} {2})`,
			`--bind=f2:execute("$TGREP_SCRIPT_PATH" --_compare 2 {1} {2})`)
	}
	if edit {
		args = append(args, "+m")
	}
	return args
}

// Select streams matches into a separate instance of the embedded fzf. Its
// input pipe and terminal lifecycle stay independent of the editor's stdin.
func Select(self, query, dir string, files []string, p *search.Pattern, edit bool) ([]search.Match, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	var selected bytes.Buffer
	cmd := exec.Command(self, arguments(edit)...)
	cmd.Env = append(os.Environ(), "TGREP_SCRIPT_PATH="+self, "TGREP_QUERY="+query)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = r, &selected, os.Stderr
	err = cmd.Start()
	r.Close()
	if err != nil {
		w.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		err := p.Search(ctx, dir, files, func(m search.Match) error {
			_, err := fmt.Fprintf(w, "%s%s%d%s%s\x00", m.Path, separator, m.Line, separator, m.Text)
			return err
		})
		w.Close()
		done <- err
	}()
	err = cmd.Wait()
	cancel()
	searchErr := <-done
	if searchErr != nil && !errors.Is(searchErr, context.Canceled) && !errors.Is(searchErr, syscall.EPIPE) {
		return nil, searchErr
	}
	if err != nil {
		return nil, err
	}
	var matches []search.Match
	for _, row := range strings.Split(strings.TrimSuffix(selected.String(), "\x00"), "\x00") {
		fields := strings.SplitN(row, separator, 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("invalid selection %q", row)
		}
		line, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, err
		}
		matches = append(matches, search.Match{Path: fields[0], Line: line, Text: fields[2]})
	}
	return matches, nil
}
