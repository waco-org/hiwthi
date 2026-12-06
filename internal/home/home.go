// Package home applies a description to a home directory, one part at a
// time.
package home

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/startup"
)

// ConfigDir is where Hiwthi keeps the files it owns, relative to the home.
// Fixed, not $XDG_CONFIG_HOME: the marked lines name it.
const ConfigDir = ".config/hiwthi"

// Change is one file Hiwthi created or changed or, with Note set, something
// worth knowing that changed nothing: a part skipped, the copy of a tool in
// use. Notes are shown only on request (apply -verbose).
type Change struct {
	Path string // relative to the home; "" for a note about no file
	What string
	Note bool
}

// note returns a Change that is a note.
func note(path, what string) Change {
	return Change{Path: path, What: what, Note: true}
}

// Part applies one part of the description to the home.
type Part func(homeDir string, c *config.Config) ([]Change, error)

// FileParts are the parts that only write files, in the order apply runs
// them, writing through w: files/ first, so that the others find the
// startup files it brings. hiwthi diff runs them with a dry Writer. backup
// is where files/ saves what it replaces, relative to the home.
func FileParts(w *Writer, repoDir, backup string) []Part {
	return []Part{
		func(h string, c *config.Config) ([]Change, error) { return ApplyFiles(w, h, repoDir, backup, c) },
		func(h string, c *config.Config) ([]Change, error) { return ApplyShell(w, h, c) },
		func(h string, c *config.Config) ([]Change, error) { return ApplyIdentity(w, h, c) },
		func(h string, c *config.Config) ([]Change, error) { return WriteMiseConfig(w, h, c) },
	}
}

// writeOwned writes one of the files Hiwthi owns in ConfigDir.
func writeOwned(w *Writer, homeDir, name, content string) ([]Change, error) {
	rel := filepath.Join(ConfigDir, name)
	wrote, err := w.writeFile(rel, filepath.Join(homeDir, rel), content, 0o644)
	if err != nil || !wrote {
		return nil, err
	}
	return []Change{{Path: rel, What: "written"}}, nil
}

// hookSpec is one marked line to keep in a file Hiwthi doesn't own.
type hookSpec struct {
	rel   string // relative to the home
	line  startup.Line
	extra []string // written after the line when the file is created
}

// hook makes sure the file has Hiwthi's line.
func hook(w *Writer, homeDir string, h hookSpec) ([]Change, error) {
	if !w.dry() {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(homeDir, h.rel)), 0o755); err != nil {
			return nil, err
		}
	}
	r, err := w.ensure(homeDir, h.rel, h.line, h.extra...)
	if err != nil || r == startup.Unchanged {
		return nil, err
	}
	return []Change{{Path: h.rel, What: fmt.Sprintf("line %s", r)}}, nil
}
