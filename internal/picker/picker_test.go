package picker

import (
	"slices"
	"strings"
	"testing"
)

func TestQueryArguments(t *testing.T) {
	args := queryArguments()
	for _, want := range []string{
		Mode,
		"+m",
		"--read0",
		"--print0",
		"--no-preview",
		"--bind=enter:accept-or-print-query",
		"--bind=alt-enter:print-query",
		"--bind=tab:replace-query",
	} {
		if !slices.Contains(args, want) {
			t.Errorf("missing %q in %v", want, args)
		}
	}
}

func TestArgumentsHeader(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	direct := arguments(true, false)
	for _, arg := range direct {
		if strings.HasPrefix(arg, "--header=") {
			t.Fatalf("unexpected header without vim in direct mode: %q", arg)
		}
	}
	if !slices.Contains(direct, "+m") {
		t.Fatalf("missing +m in edit mode: %v", direct)
	}

	fromHistory := arguments(false, true)
	if !slices.Contains(fromHistory, "--header=Esc · history") {
		t.Fatalf("missing history header: %v", fromHistory)
	}
	if slices.Contains(fromHistory, "+m") {
		t.Fatalf("unexpected +m in print mode: %v", fromHistory)
	}
}

func TestFilterMode(t *testing.T) {
	t.Setenv("FZF_DEFAULT_OPTS", "")
	if FilterMode() {
		t.Fatal("FilterMode() = true without --filter")
	}
	t.Setenv("FZF_DEFAULT_OPTS", "--filter=guide")
	if !FilterMode() {
		t.Fatal("FilterMode() = false with --filter")
	}
}
