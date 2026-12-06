package home

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/waco-org/hiwthi/internal/startup"
)

// Writer makes the parts' changes to files in the home. A nil Writer, or
// one without Dry, writes them. With Dry it only plans them: it records
// each file's old and new content, and later reads through it see the
// planned content, so that one part builds on another as in a real apply.
// hiwthi diff shows the plans.
type Writer struct {
	Dry   bool
	plans map[string]*Plan // by canonical path
	order []string
}

// Plan is a file a dry Writer would write.
type Plan struct {
	Rel     string // as named in the home
	Old     string // its content now ("" if Created)
	New     string // its content after apply
	Created bool
	// Mode, when set, is a change of permissions alone ("0644 → 0600"):
	// Old and New are then the same.
	Mode string
}

// Plans returns the files a dry Writer would write, in the order they were
// first planned.
func (w *Writer) Plans() []Plan {
	if w == nil {
		return nil
	}
	plans := make([]Plan, len(w.order))
	for i, path := range w.order {
		plans[i] = *w.plans[path]
	}
	return plans
}

func (w *Writer) dry() bool { return w != nil && w.Dry }

// planned returns the content planned for path, if any.
func (w *Writer) planned(path string) (string, bool) {
	if !w.dry() {
		return "", false
	}
	p, ok := w.plans[canonical(path)]
	if !ok {
		return "", false
	}
	return p.New, true
}

// canonical returns path with every symbolic link followed, for the parts
// that exist: the same file gets the same key however it was reached, and
// the home itself may be behind a link (/var → /private/var on macOS,
// /home → /var/home on Fedora Atomic).
func canonical(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	dir := filepath.Dir(path)
	if dir == path {
		return path
	}
	return filepath.Join(canonical(dir), filepath.Base(path))
}

// read reads a file, as planned if it is.
func (w *Writer) read(path string) ([]byte, error) {
	if text, ok := w.planned(path); ok {
		return []byte(text), nil
	}
	return os.ReadFile(path)
}

// record plans path's new content; old is what is there now.
func (w *Writer) record(rel, path, old, content string, created bool) {
	path = canonical(path)
	if p, ok := w.plans[path]; ok {
		p.New = content
		return
	}
	if w.plans == nil {
		w.plans = map[string]*Plan{}
	}
	w.plans[path] = &Plan{Rel: rel, Old: old, New: content, Created: created}
	w.order = append(w.order, path)
}

// recordMode plans a change of permissions alone.
func (w *Writer) recordMode(rel, path, content string, from, to fs.FileMode) {
	w.record(rel, path, content, content, false)
	w.plans[canonical(path)].Mode = fmt.Sprintf("%04o → %04o", from, to)
}

// writeFile writes content to path (rel in the home) if it differs, and
// tells whether it did, or would.
func (w *Writer) writeFile(rel, path, content string, perm fs.FileMode) (bool, error) {
	if !w.dry() {
		return startup.WriteFile(path, content, perm)
	}
	old, err := w.read(path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return false, err
	}
	if !missing && string(old) == content {
		return false, nil
	}
	w.record(rel, path, string(old), content, missing)
	return true, nil
}

// ensure makes the file rel in the home carry l, as startup.Ensure does.
func (w *Writer) ensure(homeDir, rel string, l startup.Line, extra ...string) (startup.Result, error) {
	path := filepath.Join(homeDir, rel)
	if !w.dry() {
		return startup.Ensure(path, l, extra...)
	}
	p, err := startup.Prepare(path, l, w.read, extra...)
	if err != nil || p.Result == startup.Unchanged {
		return startup.Unchanged, err
	}
	old, _ := w.read(p.Path)
	w.record(rel, p.Path, string(old), p.Text, p.Result == startup.Created)
	return p.Result, nil
}

// inHome returns a function telling whether a file, relative to homeDir,
// exists (a dangling symbolic link included), or is planned.
func (w *Writer) inHome(homeDir string) func(string) bool {
	return func(rel string) bool {
		path := filepath.Join(homeDir, rel)
		if _, ok := w.planned(path); ok {
			return true
		}
		_, err := os.Lstat(path)
		return err == nil
	}
}
