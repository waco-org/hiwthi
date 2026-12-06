package repo

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-billy/v5/osfs"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

// Ignored returns git's ignore rules for the repo in dir, as git applies
// them: the user's global ones (core.excludesFile in ~/.gitconfig, or
// ~/.config/git/ignore), then the repo's .git/info/exclude and .gitignore
// files. The function it returns tells whether a path relative to dir is
// ignored.
func Ignored(dir string) (func(rel string, isDir bool) bool, error) {
	ps, err := gitignore.LoadGlobalPatterns(osfs.New("/"))
	if err != nil {
		return nil, err
	}
	if len(ps) == 0 {
		ps = defaultGlobal()
	}
	repo, err := gitignore.ReadPatterns(osfs.New(dir), nil)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	m := gitignore.NewMatcher(append(ps, repo...))
	return func(rel string, isDir bool) bool {
		return m.Match(strings.Split(filepath.ToSlash(rel), "/"), isDir)
	}, nil
}

// defaultGlobal reads git's default global ignore file,
// $XDG_CONFIG_HOME/git/ignore, used when core.excludesFile isn't set.
func defaultGlobal() []gitignore.Pattern {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		base = filepath.Join(h, ".config")
	}
	f, err := os.Open(filepath.Join(base, "git", "ignore"))
	if err != nil {
		return nil
	}
	defer f.Close()
	var ps []gitignore.Pattern
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			ps = append(ps, gitignore.ParsePattern(line, nil))
		}
	}
	return ps
}
