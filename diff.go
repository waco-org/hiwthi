package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/home"
)

// runDiff shows what apply would change in the files Hiwthi writes, without
// writing anything. Like check, differences aren't failures: the status is
// 1 only when the comparison can't be made.
func runDiff(args []string, stdout, stderr io.Writer) int {
	repo, ok := parseRepo("diff", args, stderr, nil)
	if !ok {
		return 2
	}
	c, err := config.Load(repo)
	if err != nil {
		fmt.Fprintln(stderr, "hiwthi:", err)
		return 1
	}
	h, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "hiwthi:", err)
		return 1
	}
	w := &home.Writer{Dry: true}
	status := 0
	for _, part := range home.FileParts(w, repo, home.BackupDir) {
		// Errors are those apply would meet: shown, and the rest goes on.
		if _, err := part(h, c); err != nil {
			fmt.Fprintln(stderr, "hiwthi:", err)
			status = 1
		}
	}
	plans := w.Plans()
	if len(plans) == 0 && status == 0 {
		fmt.Fprintln(stdout, "no differences")
	}
	for _, p := range plans {
		if err := showPlan(stdout, p); err != nil {
			fmt.Fprintln(stderr, "hiwthi:", err)
			return 1
		}
	}
	return status
}

// showPlan prints one planned file as a unified diff, with the system's
// diff; without one, it only says what would happen.
func showPlan(out io.Writer, p home.Plan) error {
	name := "~/" + p.Rel
	diff, err := exec.LookPath("diff")
	if err != nil {
		what := "would change"
		if p.Created {
			what = "would be created"
		}
		_, err := fmt.Fprintf(out, "%s: %s (no diff program to show how)\n", name, what)
		return err
	}
	dir, err := os.MkdirTemp("", "hiwthi-diff-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	oldFile, newFile := filepath.Join(dir, "old"), filepath.Join(dir, "new")
	oldLabel := name
	if p.Created {
		oldFile, oldLabel = os.DevNull, "/dev/null"
	} else if err := os.WriteFile(oldFile, []byte(p.Old), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(newFile, []byte(p.New), 0o600); err != nil {
		return err
	}
	cmd := exec.Command(diff, "-u", "--label", oldLabel, "--label", name+" (after apply)", oldFile, newFile)
	cmd.Stdout, cmd.Stderr = out, out
	err = cmd.Run()
	// diff exits 1 when the files differ, as they do here.
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return nil
	}
	return err
}
