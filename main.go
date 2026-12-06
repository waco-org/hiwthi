// Command hiwthi sets up a home directory from a description kept in git.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/fetch"
	"github.com/waco-org/hiwthi/internal/home"
	"github.com/waco-org/hiwthi/internal/repo"
)

const usage = `Usage: hiwthi <command> [options]

Commands:
  init [-repo DIR] [-branch NAME] [-no-apply] [-verbose] URL
                      clone your Hiwthi repo (the branch for this kind of
                      machine), then apply it
  update [-repo DIR] [-verbose]
                      pull your repo (fast-forward only), then apply it
  apply [-repo DIR] [-verbose]
                      make the home match the description (so far: files/,
                      shell, identity, tools, python, flatpaks)
  check [-repo DIR]   report what apply can't put right by itself: missing
                      system pieces or key, Hiwthi's line missing from
                      startup files in files/, files apply leaves alone,
                      local mise and uv copies no longer used
  diff [-repo DIR]    show, as a unified diff, what apply would change in the
                      files it writes; nothing is written
  key [-repo DIR]     make sure this machine has your age key, and your repo
                      a copy of it protected by a passphrase (key.age): make
                      the key, store the copy, or get the key from it
  encrypt [-repo DIR] FILE...
                      encrypt files of your home into the repo's files/
                      (files/.pypirc.age for ~/.pypirc), for your key
  config [-repo DIR]  show the merged description (common.yml + local.yml)
  version             show Hiwthi's version

DIR defaults to ~/.local/share/hiwthi/repo. Options may be written with one
dash or two. apply reports what it changes; -verbose also says what it
skipped and which mise and uv it used, and shows all their output, even
when they had nothing to install.

Planned: capture.
`

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one command and returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "update":
		return runUpdate(args[1:], stdout, stderr)
	case "apply":
		return runApply(args[1:], stdout, stderr)
	case "diff":
		return runDiff(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "key":
		return runKey(args[1:], stdout, stderr)
	case "encrypt":
		return runEncrypt(args[1:], stdout, stderr)
	case "config":
		return runConfig(args[1:], stdout, stderr)
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, "hiwthi", version)
		return 0
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "hiwthi: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

// runCheck reports what apply can't put right by itself. Findings aren't
// failures (a server may never have flatpak): the status is 1 only when the
// check can't be made.
func runCheck(args []string, stdout, stderr io.Writer) int {
	repo, ok := parseRepo("check", args, stderr, nil)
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
	finder := &fetch.Finder{Home: h, Path: home.ShellPath(h, c.Shell, os.Getenv("PATH"))}
	found := home.Check(h, repo, c, finder.Find)
	if len(found) == 0 {
		fmt.Fprintln(stdout, "nothing to report")
	}
	for _, f := range found {
		fmt.Fprintln(stdout, "- "+f)
	}
	return 0
}

func runConfig(args []string, stdout, stderr io.Writer) int {
	repo, ok := parseRepo("config", args, stderr, nil)
	if !ok {
		return 2
	}

	// Load checks everything; LoadNode gives the merged text to show.
	if _, err := config.Load(repo); err != nil {
		showError(stderr, err)
		return 1
	}
	merged, err := config.LoadNode(repo)
	if err != nil {
		showError(stderr, err)
		return 1
	}
	enc := yaml.NewEncoder(stdout)
	enc.SetIndent(2)
	if err := enc.Encode(merged); err != nil {
		showError(stderr, err)
		return 1
	}
	return 0
}

// defaultRepo is where hiwthi init will clone the user's repo, relative to
// the home.
const defaultRepo = ".local/share/hiwthi/repo"

// parseRepo parses the options shared by the commands that read the repo,
// and -verbose where verbose isn't nil.
func parseRepo(cmd string, args []string, stderr io.Writer, verbose *bool) (string, bool) {
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(stderr)
	repo := flags.String("repo", "", "the directory holding common.yml and local.yml\n(default ~/"+defaultRepo+")")
	if verbose != nil {
		flags.BoolVar(verbose, "verbose", false, verboseHelp)
	}
	if err := flags.Parse(args); err != nil {
		return "", false
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "hiwthi %s: unexpected argument %q\n", cmd, flags.Arg(0))
		return "", false
	}
	if *repo == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			showError(stderr, err)
			return "", false
		}
		*repo = filepath.Join(h, defaultRepo)
	}
	return *repo, true
}

func runApply(args []string, stdout, stderr io.Writer) int {
	var verbose bool
	repo, ok := parseRepo("apply", args, stderr, &verbose)
	if !ok {
		return 2
	}
	return apply(repo, verbose, stdout, stderr)
}

func runUpdate(args []string, stdout, stderr io.Writer) int {
	var verbose bool
	dir, ok := parseRepo("update", args, stderr, &verbose)
	if !ok {
		return 2
	}
	changed, err := repo.Pull(dir, stderr)
	if err != nil {
		showError(stderr, err)
		return 1
	}
	if !changed {
		fmt.Fprintln(stdout, "repo already up to date")
	}
	// Applied either way: the home may have drifted since the last apply.
	return apply(dir, verbose, stdout, stderr)
}

const verboseHelp = "also report what is skipped and which mise and uv are used,\nand show all their output"

// apply makes the home match the description in repo. verbose shows notes,
// and the tools' output even when it only says that nothing was needed.
func apply(repo string, verbose bool, stdout, stderr io.Writer) int {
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
	backup := filepath.Join(home.BackupDir, time.Now().Format("20060102-150405"))
	// mise and uv are looked for, and run, with the PATH the description
	// gives new shells.
	path := home.ShellPath(h, c.Shell, os.Getenv("PATH"))
	finder := &fetch.Finder{Home: h, Path: path}
	installer := home.Installer{
		Ensure: func(t fetch.Tool) (r fetch.Result, err error) {
			err = slowly(stderr, "downloading "+t.Name+" "+t.Version, func() error {
				r, err = finder.Ensure(t)
				return err
			})
			return r, err
		},
		Find:   finder.Find,
		Run:    runner(stderr, path, verbose),
		Output: outputRunner(stderr, path),
	}
	// Each part goes on when another fails: they touch different files.
	status := 0
	run := func(part home.Part) bool {
		changes, err := part(h, c)
		for _, ch := range changes {
			if ch.Note && !verbose {
				continue
			}
			line := ch.What
			if ch.Path != "" {
				line = "~/" + ch.Path + ": " + line
			}
			if ch.Note {
				line = "note: " + line
			}
			fmt.Fprintln(stdout, line)
		}
		if err != nil {
			showError(stderr, err)
			status = 1
		}
		return err == nil
	}
	prev, err := home.LoadApplied(h)
	if err != nil {
		showError(stderr, err)
		status = 1
	}
	for _, part := range home.FileParts(nil, repo, backup) {
		run(part)
	}
	// Installations last: they take the longest and need the network. Each
	// section that went through is recorded, for diff.
	var done []string
	for _, s := range []struct {
		name string
		part home.Part
	}{
		{home.SectionTools, installer.ApplyTools},
		{home.SectionPython, installer.ApplyPython},
		{home.SectionFlatpaks, installer.ApplyFlatpaks},
	} {
		ok := run(s.part)
		// Skipped for lack of flatpak isn't done: once flatpak comes,
		// diff should still list them as to install.
		if ok && (s.name != home.SectionFlatpaks || finder.Find("flatpak") != "") {
			done = append(done, s.name)
		}
	}
	if err := home.RecordApplied(h, prev, c, done); err != nil {
		showError(stderr, err)
		status = 1
	}
	return status
}

// runner returns a home.Runner whose programs run with PATH set to path,
// write to out and never wait for an answer. Unless verbose, their output
// is left out when all it says is that nothing needed doing.
func runner(out io.Writer, path string, verbose bool) home.Runner {
	run := runQuietly(out, path, verbose)
	return func(dir, exe string, args ...string) error {
		return slowly(out, slowStep(exe, args), func() error { return run(dir, exe, args...) })
	}
}

// runQuietly is runner without the message for slow steps.
func runQuietly(out io.Writer, path string, verbose bool) home.Runner {
	return func(dir, exe string, args ...string) error {
		cmd := exec.Command(exe, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+path, "MISE_YES=1")
		if verbose {
			cmd.Stdout, cmd.Stderr = out, out
			return cmd.Run()
		}
		q := &quietWriter{out: out}
		cmd.Stdout, cmd.Stderr = q, q
		err := cmd.Run()
		if ferr := q.finish(err == nil); err == nil {
			err = ferr
		}
		return err
	}
}

// outputRunner is runner for programs whose output Hiwthi reads: only their
// standard error goes to errOut.
func outputRunner(errOut io.Writer, path string) func(dir, exe string, args ...string) (string, error) {
	return func(dir, exe string, args ...string) (string, error) {
		cmd := exec.Command(exe, args...)
		cmd.Dir = dir
		cmd.Stderr = errOut
		cmd.Env = append(os.Environ(), "PATH="+path)
		out, err := cmd.Output()
		return string(out), err
	}
}

func runInit(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("repo", "", "where to clone (default ~/"+defaultRepo+")")
	branch := flags.String("branch", "", "the branch to check out (default: the remote's)")
	noApply := flags.Bool("no-apply", false, "clone only, don't apply")
	verbose := flags.Bool("verbose", false, verboseHelp)
	// Options may also come after the URL: parse again after it.
	var urls []string
	for {
		if err := flags.Parse(args); err != nil {
			return 2
		}
		if flags.NArg() == 0 {
			break
		}
		urls = append(urls, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if len(urls) != 1 {
		fmt.Fprintln(stderr, "hiwthi init: expected one URL, your Hiwthi repo")
		return 2
	}
	if *dir == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			showError(stderr, err)
			return 1
		}
		*dir = filepath.Join(h, defaultRepo)
	}

	err := repo.Clone(repo.CloneOptions{URL: urls[0], Dir: *dir, Branch: *branch, Output: stderr})
	switch {
	case errors.Is(err, repo.ErrAlreadyCloned):
		fmt.Fprintf(stdout, "%s already holds %s\n", *dir, urls[0])
	case err != nil:
		showError(stderr, err)
		return 1
	default:
		fmt.Fprintf(stdout, "cloned %s into %s\n", urls[0], *dir)
	}
	// The key before apply, so that it decrypts the secrets.
	status := 0
	if err := initKey(*dir, stdout, stderr); err != nil {
		showError(stderr, err)
		status = 1
	}
	if *noApply {
		return status
	}
	return max(status, apply(*dir, *verbose, stdout, stderr))
}

// showError prints an error, with paths in the home shown as ~/…, as
// Hiwthi shows them elsewhere.
func showError(stderr io.Writer, err error) {
	msg := err.Error()
	if h, herr := os.UserHomeDir(); herr == nil && h != "/" {
		msg = strings.ReplaceAll(msg, h+string(filepath.Separator), "~/")
	}
	fmt.Fprintln(stderr, "hiwthi:", msg)
}
