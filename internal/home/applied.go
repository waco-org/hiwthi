package home

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/startup"
)

// AppliedFile, relative to the home, records the per-user software sections
// as the last apply went through them, so that diff can tell what the
// description added or dropped since without asking mise, uv or flatpak.
const AppliedFile = ".local/state/hiwthi/applied.yml"

// Applied is the content of AppliedFile.
type Applied struct {
	Tools          map[string]string `yaml:"tools,omitempty"`
	PythonVersions []string          `yaml:"python_versions,omitempty"`
	PythonTools    []string          `yaml:"python_tools,omitempty"`
	Flatpaks       []string          `yaml:"flatpaks,omitempty"`
}

// Sections of Applied, as RecordApplied names them.
const (
	SectionTools    = "tools"
	SectionPython   = "python"
	SectionFlatpaks = "flatpaks"
)

// LoadApplied reads AppliedFile; nil if there is none.
func LoadApplied(homeDir string) (*Applied, error) {
	data, err := os.ReadFile(filepath.Join(homeDir, AppliedFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var a Applied
	if err := yaml.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("~/%s: %w", AppliedFile, err)
	}
	return &a, nil
}

// RecordApplied writes AppliedFile: the sections named in done as c has
// them, the others as prev had them (an apply that failed on a section
// leaves its record alone).
func RecordApplied(homeDir string, prev *Applied, c *config.Config, done []string) error {
	var a Applied
	if prev != nil {
		a = *prev
	}
	for _, s := range done {
		switch s {
		case SectionTools:
			a.Tools = c.Tools
		case SectionPython:
			a.PythonVersions, a.PythonTools = nil, nil
			if c.Python != nil {
				a.PythonVersions, a.PythonTools = c.Python.Versions, c.Python.Tools
			}
		case SectionFlatpaks:
			a.Flatpaks = c.Flatpaks
		}
	}
	data, err := yaml.Marshal(a)
	if err != nil {
		return err
	}
	content := "# Written by hiwthi apply: the tools, python and flatpaks sections as the\n" +
		"# last apply went through them, for hiwthi diff. Don't edit.\n" + string(data)
	_, err = startup.WriteFile(filepath.Join(homeDir, AppliedFile), content, 0o644)
	return err
}

// SoftwareDiff is how the description's software sections differ from the
// last apply: what apply would install, and what it would leave installed
// though the description no longer lists it. Each entry is "name" or, for
// tools, "name version".
type SoftwareDiff struct {
	Section        string // "tools (mise)", …
	Added, Dropped []string
	RemoveWith     string // the command that removes a dropped entry
}

// CompareApplied compares c with the last apply's record, which must not
// be nil. Sections without differences are left out.
func CompareApplied(prev *Applied, c *config.Config) []SoftwareDiff {
	var diffs []SoftwareDiff
	add := func(d SoftwareDiff) {
		if len(d.Added) > 0 || len(d.Dropped) > 0 {
			diffs = append(diffs, d)
		}
	}
	add(SoftwareDiff{Section: "tools (mise)", RemoveWith: "mise uninstall",
		Added: versioned(c.Tools, prev.Tools), Dropped: versioned(prev.Tools, c.Tools)})
	var versions, tools []string
	if c.Python != nil {
		versions, tools = c.Python.Versions, c.Python.Tools
	}
	add(SoftwareDiff{Section: "python versions (uv)", RemoveWith: "uv python uninstall",
		Added: missingFrom(versions, prev.PythonVersions), Dropped: missingFrom(prev.PythonVersions, versions)})
	add(SoftwareDiff{Section: "python tools (uv)", RemoveWith: "uv tool uninstall",
		Added: missingFrom(tools, prev.PythonTools), Dropped: missingFrom(prev.PythonTools, tools)})
	add(SoftwareDiff{Section: "flatpaks", RemoveWith: "flatpak uninstall --user",
		Added: missingFrom(c.Flatpaks, prev.Flatpaks), Dropped: missingFrom(prev.Flatpaks, c.Flatpaks)})
	return diffs
}

// versioned lists the "name version" pairs of a missing from b, sorted.
func versioned(a, b map[string]string) []string {
	var out []string
	for name, v := range a {
		if w, ok := b[name]; !ok || w != v {
			out = append(out, name+" "+v)
		}
	}
	slices.Sort(out)
	return out
}

// missingFrom lists the entries of a not in b, in a's order.
func missingFrom(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}
