package home

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/waco-org/hiwthi/internal/config"
)

// snapshot maps every file and link under dir to its content or target.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		m[rel] = asText(path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func runParts(t *testing.T, w *Writer, home, repo string, c *config.Config) []Change {
	t.Helper()
	var all []Change
	for _, part := range FileParts(w, repo, backup) {
		changes, err := part(home, c)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, changes...)
	}
	return all
}

// A dry run writes nothing, and plans exactly what apply then writes.
func TestDryRunPlansWhatApplyWrites(t *testing.T) {
	t.Run("home", func(t *testing.T) { testDryRun(t, t.TempDir()) })
	// As on macOS (/var → /private/var) or Fedora Atomic (/home → /var/home).
	t.Run("home through a symbolic link", func(t *testing.T) {
		link := filepath.Join(t.TempDir(), "home")
		if err := os.Symlink(t.TempDir(), link); err != nil {
			t.Fatal(err)
		}
		testDryRun(t, link)
	})
}

func testDryRun(t *testing.T, home string) {
	withTools(t, "git")
	for name, content := range map[string]string{
		".bashrc":    "# the distro's\n",
		".gitconfig": "[core]\n\teditor = vi\n",
		".vimrc":     "set nu\n",
	} {
		if err := os.WriteFile(filepath.Join(home, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	other := t.TempDir()
	if err := os.Symlink(filepath.Join(other, "real"), filepath.Join(home, ".inputrc")); err != nil {
		t.Fatal(err)
	}
	repo := repoWith(t, map[string]string{
		".bashrc":    "alias ll='ls -l'\n", // gets Hiwthi's line from files/, not again from the shell part
		".vimrc":     "set nu\n",           // unchanged
		".profile":   "export EDITOR=vi\n",
		"bin/hello*": "#!/bin/sh\necho hello\n",
	})
	if err := os.Symlink("/etc/inputrc", filepath.Join(repo, FilesDir, ".inputrc")); err != nil {
		t.Fatal(err)
	}
	c := &config.Config{
		Shell:    &config.Shell{Shells: []string{"bash"}},
		Identity: identity("Ann", "ann@example.org").Identity,
		Tools:    map[string]string{"jq": "latest"},
	}

	before := snapshot(t, home)
	w := &Writer{Dry: true}
	dryChanges := runParts(t, w, home, repo, c)
	if after := snapshot(t, home); !mapsEqual(before, after) {
		t.Fatalf("the dry run changed the home:\nbefore %v\nafter %v", before, after)
	}
	plans := w.Plans()
	var planned []string
	for _, p := range plans {
		planned = append(planned, p.Rel)
	}
	want := []string{".bashrc", ".inputrc", ".profile", "bin/hello",
		".config/hiwthi/env.sh", ".config/hiwthi/interactive.sh",
		".config/hiwthi/gitconfig", ".gitconfig", MiseConfig}
	if !slices.Equal(planned, want) {
		t.Errorf("planned %v\nwant    %v", planned, want)
	}

	realChanges := runParts(t, nil, home, repo, c)
	if len(realChanges) != len(dryChanges) {
		t.Errorf("apply reported %v\nthe dry run %v", realChanges, dryChanges)
	}
	for _, p := range plans {
		if got := asText(filepath.Join(home, p.Rel)); got != p.New {
			t.Errorf("~/%s after apply:\n%q\nplanned:\n%q", p.Rel, got, p.New)
		}
		if p.Created != (before[p.Rel] == "" && p.Rel != ".inputrc") {
			t.Errorf("~/%s: Created %v", p.Rel, p.Created)
		}
		if !p.Created && p.Old != before[p.Rel] {
			t.Errorf("~/%s: Old %q, want %q", p.Rel, p.Old, before[p.Rel])
		}
	}

	// Once applied, nothing is planned.
	w = &Writer{Dry: true}
	runParts(t, w, home, repo, c)
	if p := w.Plans(); len(p) != 0 {
		t.Errorf("planned after apply: %v", p)
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}
