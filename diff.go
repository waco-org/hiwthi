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
		showError(stderr, err)
		return 1
	}
	h, err := os.UserHomeDir()
	if err != nil {
		showError(stderr, err)
		return 1
	}
	w := &home.Writer{Dry: true}
	status := 0
	for _, part := range home.FileParts(w, repo, home.BackupDir) {
		// Errors are those apply would meet: shown, and the rest goes on.
		if _, err := part(h, c); err != nil {
			showError(stderr, err)
			status = 1
		}
	}
	plans := w.Plans()
	for _, p := range plans {
		if err := showPlan(stdout, p); err != nil {
			showError(stderr, err)
			return 1
		}
	}

	// The software sections, against the record of the last apply.
	prev, err := home.LoadApplied(h)
	if err != nil {
		showError(stderr, err)
		return 1
	}
	said := len(plans) > 0
	var software []home.SoftwareDiff
	switch {
	case prev != nil:
		software = home.CompareApplied(prev, c)
	case c.Tools != nil || c.Python != nil || len(c.Flatpaks) > 0:
		fmt.Fprintf(stdout, "tools, python, flatpaks: no ~/%s (apply writes it): "+
			"can't tell what changed since the last apply\n", home.AppliedFile)
		said = true
	}
	for _, d := range software {
		said = true
		fmt.Fprintf(stdout, "%s, since the last apply:\n", d.Section)
		for _, a := range d.Added {
			fmt.Fprintf(stdout, "  + %s (apply installs it)\n", a)
		}
		for _, r := range d.Dropped {
			fmt.Fprintf(stdout, "  - %s (stays installed; %s to remove it)\n", r, d.RemoveWith)
		}
	}
	if !said && status == 0 {
		fmt.Fprintln(stdout, "no differences")
	}
	return status
}

// showPlan prints one planned file as a unified diff, with the system's
// diff; without one, it only says what would happen.
func showPlan(out io.Writer, p home.Plan) error {
	name := "~/" + p.Rel
	if p.Mode != "" && p.Old == p.New {
		_, err := fmt.Fprintf(out, "%s: permissions %s (content unchanged)\n", name, p.Mode)
		return err
	}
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
