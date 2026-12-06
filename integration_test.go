//go:build integration

// Integration tests: the real hiwthi binary, an empty HOME, real downloads.
// They need the network. Run with
//
//	go test -tags integration -run Integration -v .
//
// Locally, run them in a clean container (scripts/integration.sh IMAGE), so
// that no mise or uv of the machine is found in PATH. HIWTHI_BIN names a
// hiwthi built beforehand; without it the test builds one.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/waco-org/hiwthi/internal/fetch"
)

// itest is a fresh home and a repo for one integration test.
type itest struct {
	t    *testing.T
	bin  string // the hiwthi executable
	home string
	repo string
	path string // PATH for hiwthi and the shells
	// stderr of the last apply: the tools' own output.
	stderr string
}

func newItest(t *testing.T, common string) *itest {
	t.Helper()
	dir := t.TempDir()
	it := &itest{t: t, bin: filepath.Join(dir, "hiwthi"), home: filepath.Join(dir, "home"),
		repo: filepath.Join(dir, "repo"), path: "/usr/local/bin:/usr/bin:/bin"}
	if bin := os.Getenv("HIWTHI_BIN"); bin != "" {
		it.bin = bin // built outside, as in a container without Go
	} else {
		build := exec.Command("go", "build", "-o", it.bin, ".")
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
	}
	for _, d := range []string{it.home, it.repo} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(it.repo, "common.yml"), []byte(common), 0o644); err != nil {
		t.Fatal(err)
	}
	return it
}

// env is a minimal environment for the home, with what a CI runner needs
// to reach GitHub's API without its anonymous rate limit.
func (it *itest) env() []string {
	env := []string{"HOME=" + it.home, "PATH=" + it.path, "TERM=dumb", "LANG=C.UTF-8"}
	for _, k := range []string{"GITHUB_TOKEN", "HTTPS_PROXY", "https_proxy", "SSL_CERT_FILE"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return env
}

// wantNoDiff fails unless hiwthi diff finds no differences.
func (it *itest) wantNoDiff() {
	it.t.Helper()
	cmd := exec.Command(it.bin, "diff", "-repo", it.repo)
	cmd.Env = it.env()
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "no differences\n" {
		it.t.Errorf("hiwthi diff: %v\n%s", err, out)
	}
}

// apply runs hiwthi apply and returns its standard output.
func (it *itest) apply() string {
	it.t.Helper()
	cmd := exec.Command(it.bin, "apply", "-repo", it.repo)
	cmd.Env = it.env()
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		it.t.Fatalf("hiwthi apply: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	it.t.Logf("hiwthi apply:\n%s%s", stdout.String(), stderr.String())
	it.stderr = stderr.String()
	return stdout.String()
}

// bash runs a command in a bash login and interactive shell of the home.
func (it *itest) bash(command string) string {
	it.t.Helper()
	cmd := exec.Command("bash", "-l", "-i", "-c", command)
	cmd.Env = it.env()
	out, err := cmd.Output()
	if err != nil {
		it.t.Fatalf("bash -lic %q: %v\n%s", command, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestIntegrationMise(t *testing.T) {
	it := newItest(t, `hiwthi: 1
shell:
  shells: [bash]
tools:
  jq: latest
`)
	if _, err := exec.LookPath("mise"); err == nil {
		t.Log("a mise is in this PATH: the download isn't exercised")
	}

	out := it.apply()
	own := filepath.Join(it.home, fetch.BinDir, "mise")
	if _, err := os.Stat(own); err == nil {
		if !strings.Contains(out, "installed mise "+fetch.Mise.Version) {
			t.Errorf("mise downloaded but not reported:\n%s", out)
		}
	}
	if !strings.Contains(out, ".config/mise/conf.d/hiwthi.toml: written") {
		t.Errorf("mise config not reported:\n%s", out)
	}

	// A new shell finds mise and, activated, the tool it installed.
	if got := it.bash("jq --version"); !strings.HasPrefix(got, "jq-") {
		t.Errorf("jq --version in a new shell: %q", got)
	}

	// A second apply changes nothing, and the tool's "already installed"
	// is left out; diff agrees.
	if out := it.apply(); out != "" || it.stderr != "" {
		t.Errorf("second apply: stdout %q, stderr %q", out, it.stderr)
	}
	it.wantNoDiff()
}

func TestIntegrationPython(t *testing.T) {
	it := newItest(t, `hiwthi: 1
shell:
  shells: [bash]
  path: [~/.local/bin]
python:
  versions: ["3.13"]
  tools: [ruff]
`)
	if _, err := exec.LookPath("uv"); err == nil {
		t.Log("a uv is in this PATH: the download isn't exercised")
	}

	out := it.apply()
	if _, err := os.Stat(filepath.Join(it.home, fetch.BinDir, "uv")); err == nil {
		if !strings.Contains(out, "installed uv "+fetch.Uv.Version) {
			t.Errorf("uv downloaded but not reported:\n%s", out)
		}
	}

	// uv runs with the PATH new shells get, ~/.local/bin included.
	if strings.Contains(it.stderr, "not on your PATH") {
		t.Error("uv warned about PATH")
	}

	// uv puts python3.13 and the tools in ~/.local/bin.
	if got := it.bash("python3.13 --version"); !strings.HasPrefix(got, "Python 3.13.") {
		t.Errorf("python3.13 --version in a new shell: %q", got)
	}
	if got := it.bash("ruff --version"); !strings.HasPrefix(got, "ruff ") {
		t.Errorf("ruff --version in a new shell: %q", got)
	}

	// A second apply changes nothing, and the tool's "already installed"
	// is left out; diff agrees.
	if out := it.apply(); out != "" || it.stderr != "" {
		t.Errorf("second apply: stdout %q, stderr %q", out, it.stderr)
	}
	it.wantNoDiff()
}

// Off unless HIWTHI_TEST_FLATPAK=1: it needs flatpak, which containers and
// CI runners lack, and downloads the app's runtime too where the system
// doesn't have it (org.gnome.Platform, about 1 GB). Meant for a machine or
// VM with GNOME's runtime installed system-wide.
func TestIntegrationFlatpak(t *testing.T) {
	if os.Getenv("HIWTHI_TEST_FLATPAK") != "1" {
		t.Skip("HIWTHI_TEST_FLATPAK=1 not set")
	}
	if _, err := exec.LookPath("flatpak"); err != nil {
		t.Skip("no flatpak")
	}
	const app = "org.gnome.Characters" // 1.5 MB, on org.gnome.Platform
	it := newItest(t, "hiwthi: 1\nflatpaks: ["+app+"]\n")

	it.apply()
	list := exec.Command("flatpak", "list", "--user", "--columns=application")
	list.Env = it.env()
	out, err := list.Output()
	if err != nil {
		t.Fatalf("flatpak list --user: %v", err)
	}
	if !strings.Contains(string(out), app) {
		t.Errorf("%s not in the user's installation:\n%s", app, out)
	}

	// A second apply finds it installed and runs nothing more.
	if out := it.apply(); out != "" || it.stderr != "" {
		t.Errorf("second apply: stdout %q, stderr %q", out, it.stderr)
	}
}
