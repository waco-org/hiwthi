package home

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/fetch"
)

func TestPythonAbsentDoesNothing(t *testing.T) {
	f := &fakeTools{}
	changes, err := f.tools().ApplyPython(t.TempDir(), &config.Config{})
	if err != nil || len(changes) != 0 || len(f.ensured) != 0 || len(f.ran) != 0 {
		t.Errorf("changes %v, err %v, ensured %v, ran %v: want nothing", changes, err, f.ensured, f.ran)
	}
}

// python: {} makes sure uv is there, with nothing to install.
func TestPythonEmptyOnlyEnsuresUv(t *testing.T) {
	f := &fakeTools{result: fetch.Result{Path: "/usr/bin/uv"}}
	changes, err := f.tools().ApplyPython(t.TempDir(), &config.Config{Python: &config.Python{}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Change{note("", "using /usr/bin/uv")}; !slices.Equal(changes, want) {
		t.Errorf("changes %v, want %v", changes, want)
	}
	if !slices.Equal(f.ensured, []string{"uv"}) || len(f.ran) != 0 {
		t.Errorf("ensured %v, ran %v", f.ensured, f.ran)
	}
}

func TestPythonInstalls(t *testing.T) {
	home := t.TempDir()
	own := filepath.Join(home, fetch.BinDir, "uv")
	f := &fakeTools{result: fetch.Result{Path: own, Installed: true}}
	c := &config.Config{Python: &config.Python{
		Versions: []string{"3.13", "3.14"},
		Tools:    []string{"tox", "ruff>=0.9"},
	}}
	changes, err := f.tools().ApplyPython(home, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0] != (Change{Path: filepath.Join(fetch.BinDir, "uv"), What: "installed uv " + fetch.Uv.Version}) {
		t.Errorf("changes = %v", changes)
	}
	want := [][]string{
		{home, own, "python", "install", "3.13", "3.14"},
		{home, own, "tool", "install", "tox"},
		{home, own, "tool", "install", "ruff>=0.9"},
	}
	if !slices.EqualFunc(f.ran, want, slices.Equal) {
		t.Errorf("ran %v\nwant %v", f.ran, want)
	}
}

func TestPythonErrors(t *testing.T) {
	c := &config.Config{Python: &config.Python{Versions: []string{"3.14"}, Tools: []string{"tox", "ruff"}}}

	f := &fakeTools{ensErr: errors.New("no network")}
	if _, err := f.tools().ApplyPython(t.TempDir(), c); err == nil || len(f.ran) != 0 {
		t.Errorf("ensure failing: err %v, ran %v", err, f.ran)
	}

	// Every step is tried, every failure reported.
	f = &fakeTools{result: fetch.Result{Path: "/usr/bin/uv"}, runErr: errors.New("exit status 2")}
	_, err := f.tools().ApplyPython(t.TempDir(), c)
	if len(f.ran) != 3 {
		t.Errorf("ran %v, want all three steps", f.ran)
	}
	for _, want := range []string{"uv python install: exit status 2", "uv tool install tox", "uv tool install ruff"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error %v, want it to mention %q", err, want)
		}
	}
}
