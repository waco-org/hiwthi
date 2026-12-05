package fetch

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const platform = "linux/amd64"

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// serve serves files by path and counts the requests.
func serve(t *testing.T, files map[string][]byte) (*httptest.Server, *int) {
	t.Helper()
	n := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*n++
		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv, n
}

func tarGz(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name string
		data []byte
	}{{"README", []byte("readme")}, {name, content}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write(f.data)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// finder returns a Finder for an empty home, with no tool in PATH, whose
// executables report the version in their content.
func finder(t *testing.T) *Finder {
	t.Helper()
	return &Finder{
		Home:     t.TempDir(),
		Path:     t.TempDir(),
		Platform: platform,
		Version: func(path string) (string, error) {
			data, err := os.ReadFile(path)
			return string(data), err
		},
	}
}

func tool(url, sha, member string) Tool {
	return Tool{Name: "mise", Version: "1.2.3", Assets: map[string]Asset{
		platform: {URL: url, SHA256: sha, Member: member},
	}}
}

func TestEnsureUsesPATH(t *testing.T) {
	f := finder(t)
	sys := filepath.Join(f.Path, "mise")
	if err := os.WriteFile(sys, []byte("mise 0.1"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv, n := serve(t, nil)
	r, err := f.Ensure(tool(srv.URL+"/mise", "x", ""))
	if err != nil {
		t.Fatal(err)
	}
	if r.Path != sys || r.Installed || *n != 0 {
		t.Errorf("got %+v after %d requests, want the system copy, no download", r, *n)
	}
}

func TestEnsureSkipsNonExecutableAndOwnDir(t *testing.T) {
	f := finder(t)
	if err := os.WriteFile(filepath.Join(f.Path, "mise"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(f.Home, BinDir)
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	// An old copy of ours, in PATH as env.sh puts it there.
	if err := os.WriteFile(filepath.Join(own, "mise"), []byte("mise 1.0.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.Path += string(os.PathListSeparator) + own
	exe := []byte("mise 1.2.3")
	srv, _ := serve(t, map[string][]byte{"/mise": exe})
	r, err := f.Ensure(tool(srv.URL+"/mise", sum(exe), ""))
	if err != nil {
		t.Fatal(err)
	}
	if r.Path != filepath.Join(own, "mise") || !r.Installed {
		t.Errorf("got %+v, want our copy, replaced", r)
	}
}

func TestEnsureDownloadsOnceThenKeeps(t *testing.T) {
	f := finder(t)
	exe := []byte("mise 1.2.3 linux-x64")
	srv, n := serve(t, map[string][]byte{"/mise": exe})
	tl := tool(srv.URL+"/mise", sum(exe), "")

	r, err := f.Ensure(tl)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(f.Home, BinDir, "mise")
	if r.Path != want || !r.Installed {
		t.Fatalf("got %+v, want %s installed", r, want)
	}
	fi, err := os.Stat(want)
	if err != nil || fi.Mode().Perm() != 0o755 {
		t.Fatalf("installed file: %v, %v", fi, err)
	}

	r, err = f.Ensure(tl)
	if err != nil || r.Installed || *n != 1 {
		t.Errorf("second run: %+v, %v, %d requests; want no download", r, err, *n)
	}
	// Only the executable is left behind.
	entries, _ := os.ReadDir(filepath.Dir(want))
	if len(entries) != 1 {
		t.Errorf("BinDir holds %v", entries)
	}
}

func TestEnsureUnpacksMember(t *testing.T) {
	f := finder(t)
	exe := []byte("uv v1.2.3 (abc)")
	archive := tarGz(t, "uv-x86_64-unknown-linux-gnu/uv", exe)
	srv, _ := serve(t, map[string][]byte{"/uv.tar.gz": archive})
	tl := tool(srv.URL+"/uv.tar.gz", sum(archive), "uv-x86_64-unknown-linux-gnu/uv")
	tl.Name = "uv"
	r, err := f.Ensure(tl)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(r.Path); !bytes.Equal(got, exe) {
		t.Errorf("unpacked %q, want %q", got, exe)
	}
}

func TestEnsureErrors(t *testing.T) {
	exe := []byte("mise 1.2.3")
	archive := tarGz(t, "other", exe)
	srv, _ := serve(t, map[string][]byte{"/mise": exe, "/a.tar.gz": archive})
	for _, tc := range []struct {
		name string
		tool Tool
		want string
	}{
		{"bad checksum", tool(srv.URL+"/mise", sum([]byte("other")), ""), "checksum"},
		{"not found", tool(srv.URL+"/nothing", sum(exe), ""), "404"},
		{"member missing", tool(srv.URL+"/a.tar.gz", sum(archive), "mise"), "no mise in the archive"},
		{"no asset", Tool{Name: "mise", Version: "1"}, "no download of it for linux/amd64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := finder(t)
			_, err := f.Ensure(tc.tool)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want one mentioning %q", err, tc.want)
			}
			// Nothing installed, nothing left behind.
			entries, _ := os.ReadDir(filepath.Join(f.Home, BinDir))
			if len(entries) != 0 {
				t.Errorf("BinDir holds %v", entries)
			}
		})
	}
}

func TestReports(t *testing.T) {
	for _, tc := range []struct {
		out, version string
		want         bool
	}{
		{"2026.12.3 linux-x64 (2026-12-02)\n", "2026.12.3", true},
		{"uv 0.13.13 (x86_64-unknown-linux-gnu)\n", "0.13.13", true},
		{"mise v1.2.3\n", "1.2.3", true},
		{"uv 0.13.130\n", "0.13.13", false},
		{"", "1", false},
	} {
		if got := reports(tc.out, tc.version); got != tc.want {
			t.Errorf("reports(%q, %q) = %v", tc.out, tc.version, got)
		}
	}
}

// The pins must cover the release targets, with well-formed checksums.
func TestPins(t *testing.T) {
	for _, tl := range []Tool{Mise, Uv} {
		for _, p := range []string{"linux/amd64", "linux/arm64"} {
			a, ok := tl.Assets[p]
			if !ok {
				t.Errorf("%s: no asset for %s", tl.Name, p)
				continue
			}
			if b, err := hex.DecodeString(a.SHA256); err != nil || len(b) != sha256.Size {
				t.Errorf("%s %s: bad checksum %q", tl.Name, p, a.SHA256)
			}
			if !strings.Contains(a.URL, tl.Version) {
				t.Errorf("%s %s: URL %s doesn't name version %s", tl.Name, p, a.URL, tl.Version)
			}
		}
	}
}
