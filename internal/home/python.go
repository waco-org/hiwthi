package home

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/waco-org/hiwthi/internal/config"
	"github.com/waco-org/hiwthi/internal/fetch"
)

// ApplyPython has uv install the Python versions and tools the python
// section lists, where missing; it never upgrades them. uv comes from PATH,
// or is downloaded. Without a python section it does nothing; with an empty
// one it only makes sure uv is there.
func (t Installer) ApplyPython(homeDir string, c *config.Config) ([]Change, error) {
	if c.Python == nil {
		return nil, nil
	}
	uv, err := t.Ensure(fetch.Uv)
	if err != nil {
		return nil, err
	}
	var changes []Change
	if uv.Installed {
		changes = append(changes, Change{filepath.Join(fetch.BinDir, "uv"),
			"installed uv " + fetch.Uv.Version})
	}
	// Each step goes on when another fails: a tool brings its own Python
	// if it must.
	var errs []error
	if v := c.Python.Versions; len(v) > 0 {
		// One call: uv installs those missing, in parallel.
		if err := t.Run(homeDir, uv.Path, append([]string{"python", "install"}, v...)...); err != nil {
			errs = append(errs, fmt.Errorf("uv python install: %w", err))
		}
	}
	// uv tool install takes one tool at a time.
	for _, tool := range c.Python.Tools {
		if err := t.Run(homeDir, uv.Path, "tool", "install", tool); err != nil {
			errs = append(errs, fmt.Errorf("uv tool install %s: %w", tool, err))
		}
	}
	return changes, errors.Join(errs...)
}
