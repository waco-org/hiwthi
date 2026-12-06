package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/waco-org/hiwthi/internal/home"
	"github.com/waco-org/hiwthi/internal/secret"
)

func init() { secret.WorkFactor = 10 } // fast tests

// keyTest is a home and a repo, and a terminal that types answers.
type keyTest struct {
	t          *testing.T
	home, repo string
	answers    []string
}

func newKeyTest(t *testing.T) *keyTest {
	t.Helper()
	k := &keyTest{t: t, home: t.TempDir(), repo: t.TempDir()}
	t.Setenv("HOME", k.home)
	oldTerminal, oldRead := haveTerminal, readPassphrase
	t.Cleanup(func() { haveTerminal, readPassphrase = oldTerminal, oldRead })
	haveTerminal = func() bool { return true }
	readPassphrase = func(prompt string, out io.Writer) (string, error) {
		if len(k.answers) == 0 {
			t.Fatalf("unexpected prompt %q", prompt)
		}
		a := k.answers[0]
		k.answers = k.answers[1:]
		return a, nil
	}
	t.Cleanup(func() {
		if len(k.answers) > 0 {
			t.Errorf("answers left over: %q", k.answers)
		}
	})
	return k
}

// run runs hiwthi with -repo, typing the answers; it returns the status
// and the output, stdout and stderr together.
func (k *keyTest) run(answers []string, args ...string) (int, string) {
	k.answers = answers
	var out bytes.Buffer
	status := run(append(args, "-repo", k.repo), &out, &out)
	return status, out.String()
}

func (k *keyTest) mustRun(answers []string, args ...string) string {
	k.t.Helper()
	status, out := k.run(answers, args...)
	if status != 0 {
		k.t.Fatalf("hiwthi %v: status %d\n%s", args, status, out)
	}
	return out
}

func (k *keyTest) keyText() []byte {
	b, err := os.ReadFile(filepath.Join(k.home, home.KeyFile))
	if err != nil {
		k.t.Fatal(err)
	}
	return b
}

func TestKeyNewThenNewMachine(t *testing.T) {
	k := newKeyTest(t)
	// A typo in the confirmation, then right.
	out := k.mustRun([]string{"pass", "pas", "pass", "pass"}, "key")
	if !strings.Contains(out, "the two don't match") || !strings.Contains(out, "commit and push") {
		t.Errorf("output:\n%s", out)
	}
	mine := k.keyText()
	info, _ := os.Stat(filepath.Join(k.home, home.KeyFile))
	if info.Mode().Perm() != 0o600 {
		t.Errorf("key mode %v", info.Mode().Perm())
	}

	// Both there: the passphrase checks they match.
	out = k.mustRun([]string{"pass"}, "key")
	if !strings.Contains(out, "hold the same key") {
		t.Errorf("output:\n%s", out)
	}

	// A new machine: same repo, empty home; a wrong passphrase first.
	os.Remove(filepath.Join(k.home, home.KeyFile))
	out = k.mustRun([]string{"nope", "pass"}, "key")
	if !strings.Contains(out, "wrong passphrase, try again") {
		t.Errorf("output:\n%s", out)
	}
	if !bytes.Equal(k.keyText(), mine) {
		t.Error("the key written isn't the one made")
	}

	// Three wrong ones: an error, no key.
	os.Remove(filepath.Join(k.home, home.KeyFile))
	if status, out := k.run([]string{"a", "b", "c"}, "key"); status != 1 || !strings.Contains(out, "wrong passphrase") {
		t.Errorf("status %d\n%s", status, out)
	}
	if _, err := os.Stat(filepath.Join(k.home, home.KeyFile)); err == nil {
		t.Error("key written after three wrong passphrases")
	}
}

func TestKeyProtectsHandCopiedKey(t *testing.T) {
	k := newKeyTest(t)
	text, _, err := secret.Generate(timeZero)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(k.home, home.ConfigDir), 0o755)
	os.WriteFile(filepath.Join(k.home, home.KeyFile), text, 0o600)
	k.mustRun([]string{"p", "p"}, "key")
	protected, err := os.ReadFile(filepath.Join(k.repo, secret.RepoFile))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := secret.Unlock(protected, "p"); err != nil || !bytes.Equal(got, text) {
		t.Fatalf("protected copy: %v", err)
	}

	// Another key on this machine than in the repo.
	other, _, _ := secret.Generate(timeZero)
	os.WriteFile(filepath.Join(k.home, home.KeyFile), other, 0o600)
	if status, out := k.run([]string{"p"}, "key"); status != 1 || !strings.Contains(out, "different keys") {
		t.Errorf("status %d\n%s", status, out)
	}
}

func TestKeyNeedsTerminal(t *testing.T) {
	k := newKeyTest(t)
	haveTerminal = func() bool { return false }
	if status, out := k.run(nil, "key"); status != 1 || !strings.Contains(out, "no terminal") {
		t.Errorf("status %d\n%s", status, out)
	}
}

func TestInitKey(t *testing.T) {
	k := newKeyTest(t)
	k.mustRun([]string{"p", "p"}, "key")
	mine := k.keyText()
	os.Remove(filepath.Join(k.home, home.KeyFile))

	// Enter skips.
	k.answers = []string{""}
	var out bytes.Buffer
	if err := initKey(k.repo, &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "skipped") {
		t.Errorf("output:\n%s", out.String())
	}
	// No terminal: only a hint.
	haveTerminal = func() bool { return false }
	out.Reset()
	if err := initKey(k.repo, &out, &out); err != nil || !strings.Contains(out.String(), "run hiwthi key") {
		t.Errorf("%v\n%s", err, out.String())
	}
	haveTerminal = func() bool { return true }
	k.answers = []string{"p"}
	if err := initKey(k.repo, &out, &out); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(k.keyText(), mine) {
		t.Error("wrong key written")
	}
	// The key there: nothing asked.
	if err := initKey(k.repo, &out, &out); err != nil {
		t.Fatal(err)
	}
}

func TestEncrypt(t *testing.T) {
	k := newKeyTest(t)
	pypirc := filepath.Join(k.home, ".pypirc")
	os.WriteFile(pypirc, []byte("token\n"), 0o600)

	// No key yet.
	if status, out := k.run(nil, "encrypt", pypirc); status != 1 || !strings.Contains(out, "hiwthi key makes one") {
		t.Errorf("status %d\n%s", status, out)
	}
	k.mustRun([]string{"p", "p"}, "key")

	out := k.mustRun(nil, "encrypt", pypirc)
	if !strings.Contains(out, "files/.pypirc.age: written from ~/.pypirc") {
		t.Errorf("output:\n%s", out)
	}
	age := filepath.Join(k.repo, home.FilesDir, ".pypirc.age")
	b, err := os.ReadFile(age)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := secret.Decrypt(k.keyText(), b); err != nil || string(got) != "token\n" {
		t.Fatalf("decrypted %q, %v", got, err)
	}
	if out := k.mustRun(nil, "encrypt", pypirc); !strings.Contains(out, "unchanged") {
		t.Errorf("output:\n%s", out)
	}
	os.WriteFile(pypirc, []byte("new token\n"), 0o600)
	if out := k.mustRun(nil, "encrypt", pypirc); !strings.Contains(out, "updated") {
		t.Errorf("output:\n%s", out)
	}

	// Refused: outside the home, in the repo, Hiwthi's own, a plain copy in files/.
	outside := filepath.Join(t.TempDir(), "x")
	os.WriteFile(outside, []byte("x"), 0o600)
	netrc := filepath.Join(k.home, ".netrc")
	os.WriteFile(netrc, []byte("x"), 0o600)
	os.WriteFile(filepath.Join(k.repo, home.FilesDir, ".netrc"), []byte("x"), 0o644)
	for file, want := range map[string]string{
		outside:                             "not in your home",
		age:                                 "it is in the repo",
		filepath.Join(k.home, home.KeyFile): "Hiwthi writes this file itself",
		netrc:                               "holds it unencrypted",
		filepath.Join(k.home, "missing"):    "no such file",
	} {
		if status, out := k.run(nil, "encrypt", file); status != 1 || !strings.Contains(out, want) {
			t.Errorf("%s: status %d, want %q\n%s", file, status, want, out)
		}
	}
}

func TestEncryptHomeBehindLink(t *testing.T) {
	k := newKeyTest(t)
	k.mustRun([]string{"p", "p"}, "key")
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(k.home, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", link)
	os.MkdirAll(filepath.Join(k.home, ".config", "app"), 0o755)
	os.WriteFile(filepath.Join(k.home, ".config", "app", "token"), []byte("t"), 0o600)
	// Given through the real path, the file is still found in the home.
	out := k.mustRun(nil, "encrypt", filepath.Join(k.home, ".config", "app", "token"))
	if !strings.Contains(out, "files/.config/app/token.age: written") {
		t.Errorf("output:\n%s", out)
	}
}

var timeZero = time.Time{}

func TestErrorsShowHomeAsTilde(t *testing.T) {
	k := newKeyTest(t)
	var out bytes.Buffer
	showError(&out, fmt.Errorf("mkdir %s: permission denied", filepath.Join(k.home, ".local", "share")))
	if got := out.String(); got != "hiwthi: mkdir ~/.local/share: permission denied\n" {
		t.Errorf("got %q", got)
	}
}
