package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"
)

// slowAfter is how long a step runs before apply says what it is doing.
// Tests shorten it.
var slowAfter = 2 * time.Second

// isTerminal tells whether w is a terminal. Tests replace it.
var isTerminal = func(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// slowly runs step; if it is still running after slowAfter and out is a
// terminal, it first says what it is doing. Fast steps, scripts and logs
// stay quiet.
func slowly(out io.Writer, what string, step func() error) error {
	if what == "" || !isTerminal(out) {
		return step()
	}
	t := time.AfterFunc(slowAfter, func() { fmt.Fprintln(out, what+"…") })
	defer t.Stop()
	return step()
}

// slowStep names what a program run by apply is doing, for slowly: ""
// when it needs no message (flatpak shows its own progress soon enough).
func slowStep(exe string, args []string) string {
	switch name := filepath.Base(exe); {
	case name == "mise" && len(args) > 0 && args[0] == "install":
		return "installing tools with mise"
	case name == "uv" && len(args) > 2 && args[0] == "python" && args[1] == "install":
		return "installing Python " + strings.Join(args[2:], ", ") + " with uv"
	case name == "uv" && len(args) > 2 && args[0] == "tool" && args[1] == "install":
		return "installing " + args[2] + " with uv"
	}
	return ""
}
