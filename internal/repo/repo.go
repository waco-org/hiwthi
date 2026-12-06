// Package repo handles the user's Hiwthi repo: the git clone holding
// common.yml, local.yml and files/. Git is built in (go-git), so a machine
// needs no git of its own.
package repo

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/storer"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/client"
	"github.com/go-git/go-git/v5/plumbing/transport/server"
	"github.com/go-git/go-git/v5/storage/memory"
)

// go-git serves local paths and file:// URLs by running the system's git.
// Where there is none, its own server does the same in process, so no git
// is needed at all. That server is the fallback only: it fails ("object not
// found") when a pull offers commits it doesn't have, so a diverged branch
// isn't reported as such. Its default loader only opens bare repositories,
// hence workTreeLoader.
func init() {
	if _, err := exec.LookPath("git"); err != nil {
		client.InstallProtocol("file", server.NewServer(workTreeLoader{}))
	}
}

// workTreeLoader opens a repository for go-git's server: the .git directory
// of a working copy, or the path itself for a bare repository.
type workTreeLoader struct{}

func (workTreeLoader) Load(ep *transport.Endpoint) (storer.Storer, error) {
	path := ep.Path
	if fi, err := os.Stat(filepath.Join(path, git.GitDirName)); err == nil && fi.IsDir() {
		path = filepath.Join(path, git.GitDirName)
	}
	return server.DefaultLoader.Load(&transport.Endpoint{Protocol: ep.Protocol, Path: path})
}

// ErrAlreadyCloned is returned by Clone when the directory already holds a
// clone of the same URL: init has been run before.
var ErrAlreadyCloned = errors.New("already cloned")

// CloneOptions say what to clone where.
type CloneOptions struct {
	URL    string
	Dir    string
	Branch string    // the variant; empty for the remote's default branch
	Output io.Writer // git's progress messages; nil for none
}

// Clone clones the user's repo into o.Dir. It clones into a temporary
// directory next to it first, so a failed clone leaves nothing behind.
func Clone(o CloneOptions) error {
	if err := checkTarget(o.Dir, o.URL); err != nil {
		return err
	}
	parent := filepath.Dir(o.Dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("cloning into %s: %w", o.Dir, err)
	}
	tmp, err := os.MkdirTemp(parent, "."+filepath.Base(o.Dir)+".init-*")
	if err != nil {
		return fmt.Errorf("cloning into %s: %w", o.Dir, err)
	}
	defer os.RemoveAll(tmp) // empty after the rename

	opts := &git.CloneOptions{URL: o.URL, Progress: o.Output}
	if o.Branch != "" {
		opts.ReferenceName = plumbing.NewBranchReferenceName(o.Branch)
		opts.SingleBranch = false
	}
	if _, err := git.PlainClone(tmp, false, opts); err != nil {
		if e := explain(o, err); e != nil {
			return e
		}
		return fmt.Errorf("cloning %s: %w%s", o.URL, err, hint(o.URL, err))
	}
	if err := os.Rename(tmp, o.Dir); err != nil {
		return fmt.Errorf("cloning into %s: %w", o.Dir, err)
	}
	return nil
}

// checkTarget makes sure dir is free for the clone: missing or empty. A clone
// of the same URL gives ErrAlreadyCloned.
func checkTarget(dir, url string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return os.Remove(dir) // the rename needs it gone
	}
	if r, err := git.PlainOpen(dir); err == nil {
		if origin, err := r.Remote("origin"); err == nil &&
			len(origin.Config().URLs) > 0 && origin.Config().URLs[0] == url {
			return fmt.Errorf("%s: %w from %s", dir, ErrAlreadyCloned, url)
		}
	}
	return fmt.Errorf("%s already exists and isn't empty", dir)
}

// explain turns the errors for an empty repo or a missing branch into what
// to do about them; nil for other errors.
func explain(o CloneOptions, err error) error {
	switch {
	case errors.Is(err, transport.ErrEmptyRemoteRepository):
		return fmt.Errorf("cloning %s: the repo is empty: push your copy of the template to it first", o.URL)
	case !errors.Is(err, plumbing.ErrReferenceNotFound):
		return nil
	}
	head, branches := remoteBranches(o.URL)
	list := "it has no branches"
	if len(branches) > 0 {
		list = "its branches: " + strings.Join(branches, ", ")
	}
	if o.Branch != "" {
		return fmt.Errorf("cloning %s: it has no branch %s; %s", o.URL, o.Branch, list)
	}
	what := "its default branch doesn't exist"
	if head != "" {
		what = fmt.Sprintf("its default branch (%s) doesn't exist", head)
	}
	return fmt.Errorf("cloning %s: %s; %s\n(name one with -branch, or set the repo's default branch on the server)",
		o.URL, what, list)
}

// remoteBranches lists a remote's branches and the branch its HEAD names,
// as far as the remote tells.
func remoteBranches(url string) (head string, branches []string) {
	r := git.NewRemote(memory.NewStorage(), &config.RemoteConfig{Name: "origin", URLs: []string{url}})
	refs, err := r.List(&git.ListOptions{})
	if err != nil {
		return "", nil
	}
	for _, ref := range refs {
		switch {
		case ref.Name() == plumbing.HEAD && ref.Type() == plumbing.SymbolicReference:
			head = ref.Target().Short()
		case ref.Name().IsBranch():
			branches = append(branches, ref.Name().Short())
		}
	}
	slices.Sort(branches)
	return head, branches
}

// hint adds advice for the errors people meet first with SSH URLs.
func hint(url string, err error) string {
	ssh := strings.HasPrefix(url, "ssh://") ||
		(strings.Contains(url, "@") && !strings.Contains(url, "://"))
	if !ssh {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "SSH_AUTH_SOCK"):
		return "\n(Hiwthi uses your SSH agent: start one and add your key with ssh-add)"
	case strings.Contains(msg, "knownhosts"):
		return "\n(the server isn't in ~/.ssh/known_hosts yet: connect once with ssh to check and add it)"
	case strings.Contains(msg, "unable to authenticate"):
		return "\n(is your key in the agent (ssh-add -l) and registered with the server?)"
	}
	return ""
}

// Pull brings the clone in dir up to date with its remote: the branch
// checked out, fast-forward only. It tells whether anything changed. Local
// changes, committed or not, stop it: they are the user's to sort out with
// git.
func Pull(dir string, output io.Writer) (bool, error) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return false, fmt.Errorf("%s: %w", dir, err)
	}
	head, err := r.Head()
	if err != nil {
		return false, fmt.Errorf("%s: %w", dir, err)
	}
	if !head.Name().IsBranch() {
		return false, fmt.Errorf("%s: no branch checked out (detached HEAD)", dir)
	}
	wt, err := r.Worktree()
	if err != nil {
		return false, err
	}
	status, err := wt.Status()
	if err != nil {
		return false, err
	}
	if !status.IsClean() {
		return false, fmt.Errorf("%s has uncommitted changes: commit or discard them first", dir)
	}

	url := ""
	if origin, err := r.Remote("origin"); err == nil && len(origin.Config().URLs) > 0 {
		url = origin.Config().URLs[0]
	}
	// Without ReferenceName go-git pulls the remote's default branch, not
	// the one checked out.
	err = wt.Pull(&git.PullOptions{ReferenceName: head.Name(), Progress: output})
	switch {
	case errors.Is(err, git.NoErrAlreadyUpToDate):
		return false, nil
	case errors.Is(err, git.ErrNonFastForwardUpdate):
		return false, fmt.Errorf("%s: branch %s has commits the remote doesn't: "+
			"push or merge them with git first", dir, head.Name().Short())
	case err != nil:
		return false, fmt.Errorf("pulling %s: %w%s", url, err, hint(url, err))
	}
	return true, nil
}
