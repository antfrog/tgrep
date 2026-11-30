package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/antfrog/tgrep/internal/cli"
)

func main() {
	code, err := cli.Run(os.Args[1:])
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else {
			fmt.Fprintln(os.Stderr, "Error:", err)
			if code == 0 {
				code = 1
			}
		}
	}
	os.Exit(code)
}
