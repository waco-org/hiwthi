package home

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/fetch"
	"github.com/waco-org/hiwthi/internal/secret"
)

// noSystem is a find that finds nothing.
func noSystem(string) string { return "" }

// wantFindings fails unless each finding contains the fragment in the same
// place, and there are no others.
func wantFindings(t *testing.T, got []string, fragments ...string) {
	t.Helper()
	ok := len(got) == len(fragments)
	for i := 0; ok && i < len(got); i++ {
		ok = strings.Contains(got[i], fragments[i])
	}
	if !ok {
		t.Errorf("findings:\n%s\nwant, in order, ones containing:\n%s",
			strings.Join(got, "\n"), strings.Join(fragments, "\n"))
	}
}

func TestCheckNothingToReport(t *testing.T) {
	withTools(t, "git", "hg")
	home := t.TempDir()
	repo := repoWith(t, map[string]string{".vimrc": "x\n"})
	c := &config.Config{Identity: identity("Ann", "ann@example.org").Identity, Shell: bashAndZsh.Shell}
	wantFindings(t, Check(home, repo, c, noSystem))
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Errorf("check wrote in the home: %v", entries)
	}
}

func TestCheckMissingSystemPieces(t *testing.T) {
	withTools(t)
	c := &config.Config{Identity: identity("Ann", "").Identity, Flatpaks: []string{"org.gnome.Characters"}}
	wantFindings(t, Check(t.TempDir(), repoWith(t, nil), c, noSystem),
		"identity: neither git nor hg is installed",
		"flatpaks: flatpak isn't installed")

	// One of the two is enough.
	withTools(t, "hg")
	c.Flatpaks = nil
	wantFindings(t, Check(t.TempDir(), repoWith(t, nil), c, noSystem))

	// Without an identity or flatpaks, nothing is missing.
	withTools(t)
	c.Identity = nil
	wantFindings(t, Check(t.TempDir(), repoWith(t, nil), c, noSystem))
}

func TestCheckEncryptedWithoutKey(t *testing.T) {
	home := t.TempDir()
	repo := repoWith(t, nil)
	id := newKey(t)
	encrypt(t, repo, ".pypirc", "secret", id.Recipient())
	encrypt(t, repo, ".netrc", "secret", id.Recipient())
	wantFindings(t, Check(home, repo, &config.Config{}, noSystem),
		"2 encrypted file(s) skipped (~/.netrc, ~/.pypirc): no ~/"+KeyFile)

	// With the key, only its missing protected copy is reported.
	giveKey(t, home, id)
	wantFindings(t, Check(home, repo, &config.Config{}, noSystem),
		"has no protected copy in the repo")
	if err := os.WriteFile(filepath.Join(repo, secret.RepoFile), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantFindings(t, Check(home, repo, &config.Config{}, noSystem))

	// The protected copy without the key: hiwthi key.
	if err := os.Remove(filepath.Join(home, KeyFile)); err != nil {
		t.Fatal(err)
	}
	wantFindings(t, Check(home, repo, &config.Config{}, noSystem),
		"key.age: this machine has no ~/"+KeyFile)
	giveKey(t, home, id)

	// A broken key is reported.
	if err := os.WriteFile(filepath.Join(home, KeyFile), []byte("junk\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantFindings(t, Check(home, repo, &config.Config{}, noSystem), KeyFile)
}

func TestCheckFilesErrors(t *testing.T) {
	repo := repoWith(t, map[string]string{".config/hiwthi/env.sh": "x\n"})
	wantFindings(t, Check(t.TempDir(), repo, &config.Config{}, noSystem),
		"files/.config/hiwthi/env.sh: Hiwthi writes this file itself")
}

// Startup files in files/ should carry Hiwthi's line, which apply adds only
// to the copy in the home.
func TestCheckLineMissingInFiles(t *testing.T) {
	withTools(t, "git", "hg")
	repo := repoWith(t, map[string]string{
		".bashrc":       "alias ll='ls -l'\n",
		".bash_profile": "[ -r ~/.config/hiwthi/env.sh ] && . ~/.config/hiwthi/env.sh\n",
		".zshrc":        ". ~/.config/hiwthi/interactive.sh\n",
		".gitconfig":    "[core]\n\teditor = vi\n",
	})
	c := &config.Config{Shell: &config.Shell{Shells: []string{"bash", "zsh"}},
		Identity: identity("Ann", "").Identity}
	got := Check(t.TempDir(), repo, c, noSystem)
	wantFindings(t, got,
		"files/.bashrc: Hiwthi's line is missing",
		"files/.zshrc: Hiwthi's line is different",
		"files/.gitconfig: Hiwthi's line is missing")
	if len(got) == 3 && !strings.HasSuffix(got[2], "\n    [include]\n        path = ~/.config/hiwthi/gitconfig") {
		t.Errorf("the .gitconfig finding doesn't show the lines to add:\n%s", got[2])
	}
}

func TestCheckSeveralLines(t *testing.T) {
	home := t.TempDir()
	line := "[ -r ~/.config/hiwthi/interactive.sh ] && . ~/.config/hiwthi/interactive.sh\n"
	if err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte(line+line), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := repoWith(t, map[string]string{".zshrc": line + "# comment\n" + line})
	got := Check(home, repo, bashAndZsh, noSystem)
	wantFindings(t, got,
		"~/.bashrc: more than one line points at ~/.config/hiwthi/interactive.sh (lines 1 and 2)",
		"files/.zshrc: more than one line")
}

func TestCheckRedundantCopies(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"mise", "uv"} {
		p := filepath.Join(home, fetch.BinDir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	find := func(name string) string {
		if name == "uv" {
			return "/usr/bin/uv"
		}
		return ""
	}
	wantFindings(t, Check(home, repoWith(t, nil), &config.Config{}, find),
		"~/"+fetch.BinDir+"/uv isn't used any more: /usr/bin/uv is found first")
}
