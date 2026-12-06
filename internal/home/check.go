package home

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/fetch"
	"github.com/waco-org/hiwthi/internal/secret"
	"github.com/waco-org/hiwthi/internal/startup"
)

// Check reports, without changing anything, what apply can't put right by
// itself: parts skipped for a missing system piece or key, files apply
// leaves alone, Hiwthi's lines missing from startup files kept in files/,
// and copies of mise and uv in Hiwthi's bin made redundant by system ones.
// find returns a program's path outside Hiwthi's bin ("" if there is none),
// with the PATH new shells get. Each finding is one sentence.
func Check(homeDir, repoDir string, c *config.Config, find func(string) string) []string {
	var found []string
	add := func(format string, args ...any) { found = append(found, fmt.Sprintf(format, args...)) }

	// System pieces.
	// The identity only when it serves neither git nor Mercurial: most
	// machines lack one of the two, and apply -verbose notes which.
	if id := c.Identity; id != nil && (id.Name != "" || id.Email != "") &&
		!installed("git") && !installed("hg") {
		add("identity: neither git nor hg is installed, so it isn't written anywhere")
	}
	if len(c.Flatpaks) > 0 && find("flatpak") == "" {
		add("flatpaks: flatpak isn't installed; install it system-wide (Waco's flatpak role) to get them")
	}

	// files/: errors that make apply leave a file out, encrypted files
	// without a key.
	entries, locked, errs := readFiles(filepath.Join(repoDir, FilesDir), nil)
	for _, err := range errs {
		add("%v", err)
	}
	_, keyErr := os.Stat(filepath.Join(homeDir, KeyFile))
	_, repoKeyErr := os.Stat(filepath.Join(repoDir, secret.RepoFile))
	switch {
	case keyErr != nil && repoKeyErr == nil:
		add("%s: this machine has no ~/%s; hiwthi key makes it from this protected copy "+
			"(it asks for the passphrase)", secret.RepoFile, KeyFile)
	case len(locked) > 0 && keyErr != nil:
		add("%s/: %d encrypted file(s) skipped (%s): no ~/%s on this machine",
			FilesDir, len(locked), joinHome(locked), KeyFile)
	case len(locked) > 0:
		if _, err := loadKey(homeDir); err != nil {
			add("%v", err)
		} else if repoKeyErr != nil {
			add("~/%s has no protected copy in the repo; hiwthi key stores one (%s), "+
				"so a new machine gets the key with its passphrase", KeyFile, secret.RepoFile)
		}
	}

	// Hiwthi's lines, as apply plans them once files/ is copied.
	plain := map[string]entry{}
	present := map[string]bool{}
	for _, e := range entries {
		present[e.rel] = true
		if e.link == "" {
			plain[e.rel] = e
		}
	}
	for _, rel := range locked {
		present[rel] = true
	}
	home := (*Writer)(nil).inHome(homeDir)
	exists := func(rel string) bool { return present[rel] || home(rel) }
	for _, h := range append(shellHooks(c, exists), identityHooks(c, exists)...) {
		if e, ok := plain[h.rel]; ok {
			_, r, err := startup.EnsureText(string(e.content), false, h.line)
			switch {
			case err != nil:
				add("%s/%s: %v; apply leaves ~/%s alone", FilesDir, h.rel, err, h.rel)
			case r != startup.Unchanged:
				add("%s/%s: Hiwthi's line is %s; apply puts it in the copy in the home, "+
					"add it to the repo too:\n%s", FilesDir, h.rel, missingOrOld(r), indent(h.line))
			}
			continue
		}
		if present[h.rel] {
			continue // encrypted, or a symbolic link from files/
		}
		text, err := os.ReadFile(filepath.Join(homeDir, h.rel))
		if err != nil {
			continue // missing or unreadable: apply creates it or says why not
		}
		if _, _, err := startup.EnsureText(string(text), false, h.line); errors.Is(err, startup.ErrSeveral) {
			add("~/%s: %v; apply leaves it alone until one is removed", h.rel, err)
		}
	}

	// Hiwthi's own copies, once a system copy is found first.
	for _, t := range []fetch.Tool{fetch.Mise, fetch.Uv} {
		own := filepath.Join(homeDir, fetch.BinDir, t.Name)
		if _, err := os.Stat(own); err != nil {
			continue
		}
		if sys := find(t.Name); sys != "" {
			add("~/%s/%s isn't used any more: %s is found first; it can be removed",
				fetch.BinDir, t.Name, sys)
		}
	}
	return found
}

func missingOrOld(r startup.Result) string {
	if r == startup.Replaced {
		return "different from the one it writes"
	}
	return "missing"
}

// indent returns the lines to add, as apply writes them, indented for
// display.
func indent(l startup.Line) string {
	if l.Header != "" {
		return "    " + l.Header + "\n        " + strings.TrimSpace(l.Text)
	}
	return "    " + l.Text
}

func joinHome(rels []string) string {
	s := make([]string, len(rels))
	for i, r := range rels {
		s[i] = "~/" + r
	}
	return strings.Join(s, ", ")
}
