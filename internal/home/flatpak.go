package home

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/waco-org/hiwthi/internal/config"
)

// Flathub is the remote Hiwthi installs Flatpaks from, added to the user's
// installation if missing.
const (
	Flathub    = "flathub"
	FlathubURL = "https://dl.flathub.org/repo/flathub.flatpakrepo"
)

// ApplyFlatpaks installs, for the user, the Flatpaks the flatpaks section
// lists and neither the user's nor the system's installation has. It never
// upgrades or removes. Without flatpak on the system it does nothing:
// Hiwthi doesn't install system pieces.
func (t Installer) ApplyFlatpaks(homeDir string, c *config.Config) ([]Change, error) {
	if len(c.Flatpaks) == 0 {
		return nil, nil
	}
	flatpak := t.Find("flatpak")
	if flatpak == "" {
		return []Change{note("", "flatpaks skipped: flatpak isn't installed")}, nil
	}
	// Both installations, apps and runtimes.
	out, err := t.Output(homeDir, flatpak, "list", "--columns=application")
	if err != nil {
		return nil, fmt.Errorf("flatpak list: %w", err)
	}
	installed := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		if f := strings.Fields(line); len(f) > 0 {
			installed[f[0]] = true
		}
	}
	var missing []string
	for _, id := range c.Flatpaks {
		if !installed[id] && !slices.Contains(missing, id) {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil, nil
	}

	if err := t.Run(homeDir, flatpak, "remote-add", "--user", "--if-not-exists", Flathub, FlathubURL); err != nil {
		return nil, fmt.Errorf("flatpak remote-add: %w", err)
	}
	// One at a time: a misspelt ID doesn't stop the others.
	var errs []error
	for _, id := range missing {
		if err := t.Run(homeDir, flatpak, "install", "--user", "--noninteractive", Flathub, id); err != nil {
			errs = append(errs, fmt.Errorf("flatpak install %s: %w", id, err))
		}
	}
	return nil, errors.Join(errs...)
}
