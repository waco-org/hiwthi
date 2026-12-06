package main

import (
	"strings"
	"testing"
)

// What mise and uv print on an apply with nothing to do (mise 2026.12.3,
// uv 0.13.13), and when they install something.
const (
	miseIdle = "mise by @jdx – installing 1 tool\n" +
		"mise ⇢ jq@latest  0ms · already installed\n" +
		"mise ████████████████ 1/1 · installed 0 tools · 1 already installed in 1ms\n" +
		"mise all tools are installed\n"
	miseBusy = "mise by @jdx – installing 1 tool\n" +
		"mise ✓ jq@1.8.2  1.6s  jq-linux-amd64\n" +
		"mise ████████████████ 1/1 · installed 1 tool in 2.9s\n"
	uvIdle = "Python 3.13 is already installed\n"
	uvBusy = "Downloading cpython-3.13.18-linux-x86_64-gnu (download) (34.0MiB)\n" +
		" Downloaded cpython-3.13.18-linux-x86_64-gnu (download)\n" +
		"Installed Python 3.13.18 in 1.12s\n"
)

// quietly writes out through a quietWriter in pieces of size n, then
// finishes with ok, and returns what came through.
func quietly(out string, n int, ok bool) string {
	var b strings.Builder
	w := &quietWriter{out: &b}
	for len(out) > 0 {
		k := min(n, len(out))
		if m, err := w.Write([]byte(out[:k])); m != k || err != nil {
			panic("short write")
		}
		out = out[k:]
	}
	w.finish(ok)
	return b.String()
}

func TestQuietWriter(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		ok       bool
		want     string
	}{
		{"mise idle", miseIdle, true, ""},
		{"uv idle", uvIdle + "`ruff` is already installed\n", true, ""},
		{"mise busy", miseBusy, true, miseBusy},
		{"uv busy", uvBusy, true, uvBusy},
		{"idle then busy", uvIdle + uvBusy, true, uvIdle + uvBusy},
		{"idle but failed", miseIdle, false, miseIdle},
		{"unknown wording", "Nothing to do\n", true, "Nothing to do\n"},
		{"unended idle line", "mise all tools are installed", true, ""},
		{"unended other line", uvIdle + "error: no network", true, uvIdle + "error: no network"},
		{"empty", "", true, ""},
	} {
		for _, n := range []int{1, 7, 4096} {
			if got := quietly(tc.in, n, tc.ok); got != tc.want {
				t.Errorf("%s, pieces of %d: got %q, want %q", tc.name, n, got, tc.want)
			}
		}
	}
}
