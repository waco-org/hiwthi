// Package fetch finds the tools Hiwthi works through (mise, uv) and, where
// the system has none, downloads the version pinned in this Hiwthi into
// Hiwthi's own directory, checking it against the SHA256 built in.
package fetch

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// BinDir is where Hiwthi keeps the tools it downloads, relative to the home.
// Not ~/.local/bin: that usually comes first in PATH, so a copy there would
// keep hiding a system one installed later. env.sh appends BinDir to PATH.
const BinDir = ".local/share/hiwthi/bin"

// Tool is a program Hiwthi can download, at one version.
type Tool struct {
	Name    string
	Version string
	// Assets by platform, GOOS/GOARCH.
	Assets map[string]Asset
}

// Asset is one release file and how to get the executable out of it.
type Asset struct {
	URL    string
	SHA256 string // of the file at URL
	// Member is the executable's path inside a .tar.gz; empty when the file
	// is the executable itself.
	Member string
}

// Finder locates or installs tools.
type Finder struct {
	Home string // the user's home
	// Path is the PATH to search, as in the environment.
	Path string
	// Platform is GOOS/GOARCH; empty means this machine's.
	Platform string
	// Client downloads; nil means http.DefaultClient.
	Client *http.Client
	// Version returns what an executable reports with --version; nil means
	// running it.
	Version func(path string) (string, error)
}

// Result says which copy of a tool Ensure settled on.
type Result struct {
	Path      string
	Installed bool // downloaded now, into BinDir
}

// Ensure returns a usable copy of t: one in PATH outside BinDir if there is
// one, otherwise Hiwthi's own in BinDir, downloaded if it is missing or
// reports another version.
func (f *Finder) Ensure(t Tool) (Result, error) {
	bin := filepath.Join(f.Home, BinDir)
	if p := f.lookPath(t.Name, bin); p != "" {
		return Result{Path: p}, nil
	}
	own := filepath.Join(bin, t.Name)
	if _, err := os.Stat(own); err == nil {
		if v, err := f.version(own); err == nil && reports(v, t.Version) {
			return Result{Path: own}, nil
		}
	}
	platform := f.Platform
	if platform == "" {
		platform = runtime.GOOS + "/" + runtime.GOARCH
	}
	a, ok := t.Assets[platform]
	if !ok {
		return Result{}, fmt.Errorf("%s isn't installed, and Hiwthi has no download of it for %s", t.Name, platform)
	}
	if err := f.download(a, own); err != nil {
		return Result{}, fmt.Errorf("downloading %s %s: %w", t.Name, t.Version, err)
	}
	return Result{Path: own, Installed: true}, nil
}

// lookPath searches PATH for an executable name, skipping skip (Hiwthi's
// own directory, which env.sh puts in PATH).
func (f *Finder) lookPath(name, skip string) string {
	for _, dir := range filepath.SplitList(f.Path) {
		if dir == "" || !filepath.IsAbs(dir) || filepath.Clean(dir) == filepath.Clean(skip) {
			continue
		}
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
}

func (f *Finder) version(path string) (string, error) {
	if f.Version != nil {
		return f.Version(path)
	}
	out, err := exec.Command(path, "--version").Output()
	return string(out), err
}

// reports tells whether --version output names version: as a word of its
// own, with or without a leading v ("uv 0.13.13 (…)", "2026.12.3 linux-x64 (…)").
func reports(output, version string) bool {
	for _, w := range strings.Fields(output) {
		if strings.TrimPrefix(w, "v") == version {
			return true
		}
	}
	return false
}

// download fetches a, checks its checksum and installs the executable as
// dest, replacing any previous copy only once all went well.
func (f *Finder) download(a Asset, dest string) error {
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+filepath.Base(dest)+".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	client := f.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Get(a.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", a.URL, resp.Status)
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, h), resp.Body); err != nil {
		return fmt.Errorf("%s: %w", a.URL, err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != a.SHA256 {
		return fmt.Errorf("%s: checksum %s, expected %s", a.URL, got, a.SHA256)
	}

	exe := file
	if a.Member != "" {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return err
		}
		exe, err = os.CreateTemp(dir, "."+filepath.Base(dest)+".unpack-*")
		if err != nil {
			return err
		}
		defer os.Remove(exe.Name())
		defer exe.Close()
		if err := extract(file, a.Member, exe); err != nil {
			return fmt.Errorf("%s: %w", a.URL, err)
		}
	}
	if err := exe.Chmod(0o755); err != nil {
		return err
	}
	if err := exe.Close(); err != nil {
		return err
	}
	return os.Rename(exe.Name(), dest)
}

// extract copies member from the .tar.gz r to w.
func extract(r io.Reader, member string, w io.Writer) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("no %s in the archive", member)
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Clean(hdr.Name) == member {
			_, err := io.Copy(w, tr)
			return err
		}
	}
}

// Find returns the path of an executable in PATH outside BinDir, or "" if
// there is none: for system tools Hiwthi never downloads, such as flatpak.
func (f *Finder) Find(name string) string {
	return f.lookPath(name, filepath.Join(f.Home, BinDir))
}
