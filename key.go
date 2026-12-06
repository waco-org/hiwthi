package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/waco-org/hiwthi/internal/home"
	"github.com/waco-org/hiwthi/internal/secret"
)

// The terminal, for passphrases. Tests replace both.
var (
	haveTerminal   = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }
	readPassphrase = func(prompt string, out io.Writer) (string, error) {
		fmt.Fprint(out, prompt)
		p, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(out)
		return string(p), err
	}
)

// tries is how many passphrases are asked before giving up.
const tries = 3

// errNoTerminal: a passphrase is needed and there is no terminal to ask.
var errNoTerminal = errors.New("a passphrase is needed, and there is no terminal to type it in")

// keyFiles are the machine's key and the repo's protected copy.
type keyFiles struct {
	home, repo string // paths
}

func newKeyFiles(homeDir, repoDir string) keyFiles {
	return keyFiles{
		home: filepath.Join(homeDir, home.KeyFile),
		repo: filepath.Join(repoDir, secret.RepoFile),
	}
}

// read returns the content of a file, nil if it doesn't exist.
func read(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return b, err
}

// writeKey writes the machine's key, readable only by the user.
func (k keyFiles) writeKey(text []byte) error {
	if err := os.MkdirAll(filepath.Dir(k.home), 0o755); err != nil {
		return err
	}
	return os.WriteFile(k.home, text, 0o600)
}

// unlock asks for the passphrase of the repo's copy, up to tries times,
// and returns the key. With skip, an empty passphrase gives up: nil, nil.
func unlock(protected []byte, skip bool, stderr io.Writer) ([]byte, error) {
	prompt := "Passphrase of " + secret.RepoFile + ": "
	if skip {
		prompt = "Passphrase of " + secret.RepoFile + " (Enter to skip): "
	}
	for i := 0; ; i++ {
		p, err := readPassphrase(prompt, stderr)
		if err != nil {
			return nil, err
		}
		if p == "" && skip {
			return nil, nil
		}
		text, err := secret.Unlock(protected, p)
		if errors.Is(err, secret.ErrWrongPassphrase) && i < tries-1 {
			fmt.Fprintln(stderr, "wrong passphrase, try again")
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", secret.RepoFile, err)
		}
		return text, nil
	}
}

// newPassphrase asks for a new passphrase twice.
func newPassphrase(stderr io.Writer) (string, error) {
	for i := 0; ; i++ {
		p, err := readPassphrase("New passphrase for "+secret.RepoFile+": ", stderr)
		if err != nil {
			return "", err
		}
		again, err := readPassphrase("The same again: ", stderr)
		if err != nil {
			return "", err
		}
		var problem string
		switch {
		case p == "":
			problem = "the passphrase can't be empty"
		case p != again:
			problem = "the two don't match"
		default:
			return p, nil
		}
		if i == tries-1 {
			return "", errors.New(problem)
		}
		fmt.Fprintln(stderr, problem+", try again")
	}
}

// runKey makes sure this machine has the key and the repo its protected
// copy, doing what the two files present call for.
func runKey(args []string, stdout, stderr io.Writer) int {
	repoDir, ok := parseRepo("key", args, stderr, nil)
	if !ok {
		return 2
	}
	if err := key(repoDir, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, "hiwthi:", err)
		return 1
	}
	return 0
}

func key(repoDir string, stdout, stderr io.Writer) error {
	if _, err := os.Stat(repoDir); err != nil {
		return fmt.Errorf("the repo: %w", err)
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	k := newKeyFiles(h, repoDir)
	mine, err := read(k.home)
	if err != nil {
		return err
	}
	protected, err := read(k.repo)
	if err != nil {
		return err
	}
	if !haveTerminal() {
		return errNoTerminal
	}
	switch {
	case mine == nil && protected == nil:
		text, public, err := secret.Generate(time.Now())
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, "Making a new key. Its passphrase lets your other machines get it from the repo.")
		p, err := newPassphrase(stderr)
		if err != nil {
			return err
		}
		if err := k.writeKey(text); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "~/%s: new key written; public key %s\n", home.KeyFile, public)
		return k.protect(text, p, stdout)

	case protected == nil:
		if _, _, err := secret.Parse(mine); err != nil {
			return fmt.Errorf("~/%s: %w", home.KeyFile, err)
		}
		fmt.Fprintf(stdout, "Storing a protected copy of ~/%s in the repo.\n", home.KeyFile)
		p, err := newPassphrase(stderr)
		if err != nil {
			return err
		}
		return k.protect(mine, p, stdout)

	case mine == nil:
		text, err := unlock(protected, false, stderr)
		if err != nil {
			return err
		}
		if err := k.writeKey(text); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "~/%s: written from the repo's %s\n", home.KeyFile, secret.RepoFile)
		return nil

	default:
		text, err := unlock(protected, false, stderr)
		if err != nil {
			return err
		}
		same, err := secret.Same(mine, text)
		if err != nil {
			return fmt.Errorf("~/%s: %w", home.KeyFile, err)
		}
		if !same {
			return fmt.Errorf("~/%s and the repo's %s hold different keys; "+
				"move one of them away and run hiwthi key again", home.KeyFile, secret.RepoFile)
		}
		fmt.Fprintf(stdout, "~/%s and the repo's %s hold the same key\n", home.KeyFile, secret.RepoFile)
		return nil
	}
}

// protect writes the repo's protected copy of the key.
func (k keyFiles) protect(text []byte, passphrase string, stdout io.Writer) error {
	b, err := secret.Protect(text, passphrase)
	if err != nil {
		return err
	}
	if err := os.WriteFile(k.repo, b, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s written; commit and push it\n", k.repo)
	return nil
}

// initKey, for init: where the repo has a protected key and the machine
// none, asks for the passphrase. Enter skips; without a terminal it only
// says how to do it later.
func initKey(repoDir string, stdout, stderr io.Writer) error {
	h, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	k := newKeyFiles(h, repoDir)
	protected, err := read(k.repo)
	if err != nil || protected == nil {
		return err
	}
	if _, err := os.Stat(k.home); err == nil {
		return nil
	}
	if !haveTerminal() {
		fmt.Fprintf(stdout, "%s: no terminal to ask its passphrase; run hiwthi key to get your secrets\n",
			secret.RepoFile)
		return nil
	}
	fmt.Fprintf(stdout, "Your repo holds your key, protected by a passphrase (%s).\n", secret.RepoFile)
	text, err := unlock(protected, true, stderr)
	if err != nil {
		return err
	}
	if text == nil {
		fmt.Fprintln(stdout, "skipped: encrypted files are left out; hiwthi key gets the key later")
		return nil
	}
	if err := k.writeKey(text); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "~/%s: written from the repo's %s\n", home.KeyFile, secret.RepoFile)
	return nil
}

// runEncrypt encrypts files of the home into the repo's files/, for the
// machine's key.
func runEncrypt(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("encrypt", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("repo", "", "the directory holding common.yml and local.yml\n(default ~/"+defaultRepo+")")
	// Options may also come after the files.
	var files []string
	for {
		if err := flags.Parse(args); err != nil {
			return 2
		}
		if flags.NArg() == 0 {
			break
		}
		files = append(files, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, "hiwthi encrypt: expected the files to encrypt, from your home")
		return 2
	}
	h, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "hiwthi:", err)
		return 1
	}
	if *dir == "" {
		*dir = filepath.Join(h, defaultRepo)
	}
	if _, err := os.Stat(*dir); err != nil {
		fmt.Fprintln(stderr, "hiwthi: the repo:", err)
		return 1
	}
	keyText, err := read(filepath.Join(h, home.KeyFile))
	if err == nil && keyText == nil {
		err = fmt.Errorf("no ~/%s: hiwthi key makes one, or gets it from the repo", home.KeyFile)
	}
	if err != nil {
		fmt.Fprintln(stderr, "hiwthi:", err)
		return 1
	}
	status := 0
	for _, f := range files {
		if err := encryptOne(h, *dir, keyText, f, stdout); err != nil {
			fmt.Fprintf(stderr, "hiwthi: %s: %v\n", f, err)
			status = 1
		}
	}
	if status == 0 {
		fmt.Fprintln(stdout, "commit the .age files; never the plain ones")
	}
	return status
}

// encryptOne encrypts one file of the home into files/, unless the .age
// file there already holds the same content.
func encryptOne(homeDir, repoDir string, keyText []byte, file string, stdout io.Writer) error {
	rel, err := inHome(homeDir, repoDir, file)
	if err != nil {
		return err
	}
	if home.Owned(rel) {
		return errors.New("Hiwthi writes this file itself")
	}
	plain := filepath.Join(repoDir, home.FilesDir, rel)
	if _, err := os.Lstat(plain); err == nil {
		return fmt.Errorf("%s/%s holds it unencrypted: remove it from the repo first "+
			"(and change the secret if it was ever pushed)", home.FilesDir, rel)
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	target := plain + ".age"
	name := home.FilesDir + "/" + rel + ".age"
	old, err := read(target)
	if err != nil {
		return err
	}
	if old != nil {
		if was, err := secret.Decrypt(keyText, old); err == nil && bytes.Equal(was, content) {
			fmt.Fprintf(stdout, "%s: unchanged\n", name)
			return nil
		}
	}
	b, err := secret.Encrypt(keyText, content)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		return err
	}
	what := "written"
	if old != nil {
		what = "updated"
	}
	fmt.Fprintf(stdout, "%s: %s from ~/%s\n", name, what, rel)
	return nil
}

// inHome returns where a file is in the home, as apply would write it:
// symbolic links in the directories leading to it are resolved, the file
// itself may be one. Files outside the home, or in the repo, are refused.
func inHome(homeDir, repoDir, file string) (string, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("not a regular file")
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	abs = filepath.Join(dir, filepath.Base(abs))
	within := func(root string) (string, bool) {
		if r, err := filepath.Abs(root); err == nil {
			root = r
		}
		if r, err := filepath.EvalSymlinks(root); err == nil {
			root = r
		}
		rel, err := filepath.Rel(root, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", false
		}
		return rel, true
	}
	if _, ok := within(repoDir); ok {
		return "", errors.New("it is in the repo; give the file in your home")
	}
	rel, ok := within(homeDir)
	if !ok {
		return "", errors.New("not in your home")
	}
	return rel, nil
}
