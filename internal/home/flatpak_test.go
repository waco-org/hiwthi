package home

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/waco-org/hiwthi/internal/config"
)

const flatpakBin = "/usr/bin/flatpak"

func withFlatpak(list string) *fakeTools {
	return &fakeTools{
		system:  map[string]string{"flatpak": flatpakBin},
		outputs: map[string]string{"list": list},
	}
}

func TestFlatpaksAbsentOrEmptyDoNothing(t *testing.T) {
	for _, c := range []*config.Config{{}, {Flatpaks: []string{}}} {
		f := withFlatpak("")
		changes, err := f.tools().ApplyFlatpaks(t.TempDir(), c)
		if err != nil || len(changes) != 0 || len(f.ran) != 0 {
			t.Errorf("changes %v, err %v, ran %v: want nothing", changes, err, f.ran)
		}
	}
}

// Without flatpak on the system the section is skipped, not an error.
func TestFlatpaksWithoutFlatpakAreSkipped(t *testing.T) {
	f := &fakeTools{}
	changes, err := f.tools().ApplyFlatpaks(t.TempDir(), &config.Config{Flatpaks: []string{"org.freac.freac"}})
	if err != nil || len(f.ran) != 0 {
		t.Errorf("err %v, ran %v: want nothing", err, f.ran)
	}
	if want := []Change{note("", "flatpaks skipped: flatpak isn't installed")}; !slices.Equal(changes, want) {
		t.Errorf("changes %v, want %v", changes, want)
	}
}

func TestFlatpaksInstallsMissingOnly(t *testing.T) {
	home := t.TempDir()
	// As flatpak prints it: user and system installations together.
	f := withFlatpak("org.freac.freac\norg.freedesktop.Platform\norg.gnome.Platform\n")
	c := &config.Config{Flatpaks: []string{"org.freac.freac", "org.gnome.Calculator", "com.example.Two"}}
	if _, err := f.tools().ApplyFlatpaks(home, c); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{home, flatpakBin, "list", "--columns=application"},
		{home, flatpakBin, "remote-add", "--user", "--if-not-exists", Flathub, FlathubURL},
		{home, flatpakBin, "install", "--user", "--noninteractive", Flathub, "org.gnome.Calculator"},
		{home, flatpakBin, "install", "--user", "--noninteractive", Flathub, "com.example.Two"},
	}
	if !slices.EqualFunc(f.ran, want, slices.Equal) {
		t.Errorf("ran %v\nwant %v", f.ran, want)
	}
}

func TestFlatpaksAllInstalledRunsOnlyList(t *testing.T) {
	f := withFlatpak("org.freac.freac\n")
	if _, err := f.tools().ApplyFlatpaks(t.TempDir(), &config.Config{Flatpaks: []string{"org.freac.freac"}}); err != nil {
		t.Fatal(err)
	}
	if len(f.ran) != 1 {
		t.Errorf("ran %v, want only the list", f.ran)
	}
}

func TestFlatpaksErrors(t *testing.T) {
	c := &config.Config{Flatpaks: []string{"org.x.Bad", "org.x.Good"}}

	f := withFlatpak("")
	f.outErr = errors.New("exit status 1")
	if _, err := f.tools().ApplyFlatpaks(t.TempDir(), c); err == nil || !strings.Contains(err.Error(), "flatpak list") || len(f.ran) != 1 {
		t.Errorf("list failing: err %v, ran %v", err, f.ran)
	}

	// One app failing doesn't stop the next.
	f = withFlatpak("")
	f.runFails = []string{"org.x.Bad"}
	_, err := f.tools().ApplyFlatpaks(t.TempDir(), c)
	if err == nil || !strings.Contains(err.Error(), "flatpak install org.x.Bad") || len(f.ran) != 4 {
		t.Errorf("install failing: err %v, ran %v", err, f.ran)
	}

	// No remote, no installs.
	f = withFlatpak("")
	f.runFails = []string{FlathubURL}
	_, err = f.tools().ApplyFlatpaks(t.TempDir(), c)
	if err == nil || !strings.Contains(err.Error(), "remote-add") || len(f.ran) != 2 {
		t.Errorf("remote-add failing: err %v, ran %v", err, f.ran)
	}
}
