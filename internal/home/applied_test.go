package home

import (
	"reflect"
	"strings"
	"testing"

	"github.com/waco-org/hiwthi/internal/config"
)

func TestAppliedRecordAndLoad(t *testing.T) {
	home := t.TempDir()
	if a, err := LoadApplied(home); a != nil || err != nil {
		t.Fatalf("no record yet: got %v, %v", a, err)
	}
	c := &config.Config{
		Tools:    map[string]string{"jq": "latest"},
		Python:   &config.Python{Versions: []string{"3.13"}, Tools: []string{"ruff"}},
		Flatpaks: []string{"org.gnome.Characters"},
	}
	if err := RecordApplied(home, nil, c, []string{SectionTools, SectionPython, SectionFlatpaks}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(read(t, home, AppliedFile), "# Written by hiwthi apply") {
		t.Errorf("%s:\n%s", AppliedFile, read(t, home, AppliedFile))
	}
	got, err := LoadApplied(home)
	want := &Applied{Tools: c.Tools, PythonVersions: []string{"3.13"}, PythonTools: []string{"ruff"},
		Flatpaks: c.Flatpaks}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %+v, %v\nwant %+v", got, err, want)
	}

	// A section that failed keeps its old record; one that went through
	// takes the description's, even when the description dropped it.
	c2 := &config.Config{Tools: map[string]string{"gh": "latest"}, Flatpaks: []string{"org.freac.freac"}}
	if err := RecordApplied(home, got, c2, []string{SectionTools, SectionPython}); err != nil {
		t.Fatal(err)
	}
	got, _ = LoadApplied(home)
	want = &Applied{Tools: c2.Tools, Flatpaks: []string{"org.gnome.Characters"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("loaded %+v\nwant %+v", got, want)
	}
}

func TestCompareApplied(t *testing.T) {
	prev := &Applied{
		Tools:          map[string]string{"jq": "latest", "gh": "2.60", "rg": "14"},
		PythonVersions: []string{"3.12", "3.13"},
		PythonTools:    []string{"ruff"},
		Flatpaks:       []string{"org.gnome.Characters"},
	}
	c := &config.Config{
		Tools:    map[string]string{"jq": "latest", "gh": "2.61", "fd": "latest"},
		Python:   &config.Python{Versions: []string{"3.13", "3.14"}, Tools: []string{"ruff"}},
		Flatpaks: []string{"org.gnome.Characters"},
	}
	got := CompareApplied(prev, c)
	want := []SoftwareDiff{
		{Section: "tools (mise)", RemoveWith: "mise uninstall",
			Added: []string{"fd latest", "gh 2.61"}, Dropped: []string{"gh 2.60", "rg 14"}},
		{Section: "python versions (uv)", RemoveWith: "uv python uninstall",
			Added: []string{"3.14"}, Dropped: []string{"3.12"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	// Sections gone from the description: everything dropped.
	got = CompareApplied(prev, &config.Config{})
	if len(got) != 4 || got[3].Section != "flatpaks" || got[3].Dropped[0] != "org.gnome.Characters" {
		t.Errorf("all dropped: %+v", got)
	}
	if got := CompareApplied(prev, c); len(got) == 0 {
		t.Error("no differences found")
	}
}
