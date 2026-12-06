package main

import (
	"bytes"
	"io"
	"testing"
	"time"
)

func TestSlowly(t *testing.T) {
	old, oldTerm := slowAfter, isTerminal
	t.Cleanup(func() { slowAfter, isTerminal = old, oldTerm })
	slowAfter = 10 * time.Millisecond
	terminal := true
	isTerminal = func(io.Writer) bool { return terminal }

	var out bytes.Buffer
	slowly(&out, "installing tools with mise", func() error { time.Sleep(50 * time.Millisecond); return nil })
	if out.String() != "installing tools with mise…\n" {
		t.Errorf("slow step: %q", out.String())
	}
	out.Reset()
	slowly(&out, "installing tools with mise", func() error { return nil })
	if out.Len() != 0 {
		t.Errorf("fast step: %q", out.String())
	}
	terminal = false
	slowly(&out, "installing tools with mise", func() error { time.Sleep(50 * time.Millisecond); return nil })
	if out.Len() != 0 {
		t.Errorf("not a terminal: %q", out.String())
	}
}

func TestSlowStep(t *testing.T) {
	for _, c := range []struct {
		exe  string
		args []string
		want string
	}{
		{"/usr/bin/mise", []string{"install"}, "installing tools with mise"},
		{"/x/uv", []string{"python", "install", "3.14", "3.13"}, "installing Python 3.14, 3.13 with uv"},
		{"uv", []string{"tool", "install", "tox"}, "installing tox with uv"},
		{"flatpak", []string{"install", "--user", "flathub", "x"}, ""},
	} {
		if got := slowStep(c.exe, c.args); got != c.want {
			t.Errorf("%s %v: %q, want %q", c.exe, c.args, got, c.want)
		}
	}
}
