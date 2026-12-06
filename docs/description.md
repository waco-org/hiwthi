# Describing your home

Your repo holds:

| Path | What it is |
|---|---|
| `common.yml` | what every home made from your repo gets |
| `local.yml` | what a branch adds (empty on `main`) |
| `files/` | dotfiles, copied into your home |
| `key.age` | your key, protected by a passphrase (see [Secrets](secrets.md)) |
| `examples/` | examples from the template; Hiwthi never reads it |

`hiwthi config` shows the description as Hiwthi sees it, both files merged.

## `common.yml`

Every section is optional: what you leave out, Hiwthi leaves alone. The first line,
`hiwthi: 1`, is the version of the format; leave it as it is.

There are **no conditionals**. A setting for something the machine doesn't have is
skipped: an identity where neither git nor Mercurial is installed, Flatpaks where there's
no flatpak. `apply -verbose` and `check` tell you.

### `identity`

```yaml
identity:
  name: Ann Example
  email: ann@example.org
```

Your name and e-mail for git and Mercurial, where they are installed. Hiwthi writes them
into `~/.config/hiwthi/gitconfig` and `hgrc` and adds an include line to `~/.gitconfig` and
`~/.hgrc` (or `~/.config/git/config`, `~/.config/hg/hgrc` if that's what you use). The rest
of those files stays yours. A `[user]` section you write after the include line wins.

### `shell`

```yaml
shell:
  shells: [bash]            # bash, zsh or both
  editing_mode: emacs       # or vi
  path: [~/.local/bin, ~/bin]
  path_append: []
  environment:
    EDITOR: vim
  aliases:
    ll: ls -l
```

Hiwthi writes `~/.config/hiwthi/env.sh` (environment, `PATH`) and `interactive.sh`
(aliases, editing mode, mise), and adds one line to each startup file to read them:

| Shell | File | Reads |
|---|---|---|
| bash | `.bash_profile`, or `.bash_login` or `.profile` if that's the one bash uses | `env.sh` |
| bash | `.bashrc` | `interactive.sh` |
| zsh | `.zshenv` | `env.sh` |
| zsh | `.zshrc` | `interactive.sh` |

The line is recognised by what it points to, so you can move it within the file. The
rest of the file stays yours.

- `path` goes ahead of the system's directories, in this order; `path_append` after them.
  Directories that don't exist when the shell starts are left out.
- `environment` values are taken literally (`$HOME` isn't expanded), except for a leading
  `~/`.
- Anything else goes in `files/.config/hiwthi/local.bash` or `local.zsh`, which are read
  last. The template's `examples/` has a starting point.

### `tools`

```yaml
tools:
  gh: latest
  node: "22"
```

Per-user tools through [mise](https://mise.jdx.dev/), with their versions. Hiwthi uses the
system's mise, or downloads its own into `~/.local/share/hiwthi/bin`. `latest` means the
latest when first installed: Hiwthi installs what's missing and never upgrades
(`mise upgrade` does). Tools you add yourself with `mise use -g` stay yours, in
`~/.config/mise/config.toml`; Hiwthi's list is in `~/.config/mise/conf.d/hiwthi.toml`.

### `python`

```yaml
python:
  versions: ["3.14"]
  tools: [tox, ruff]
```

Python versions and command-line tools through [uv](https://docs.astral.sh/uv/), taken
from the system or downloaded like mise. `python: {}` installs uv alone.

### `flatpaks`

```yaml
flatpaks: [org.freac.freac]
```

Flatpaks from Flathub, installed for you (not system-wide), by ID. Those already installed
system-wide are left alone. Without flatpak on the machine the section is skipped.

### `gnome`

Accepted, but not applied yet: GNOME settings are planned for Hiwthi 0.0.3.

### Removing things

Taking an entry out of the description doesn't uninstall it or delete its file: `diff`
lists tools, Python versions and Flatpaks dropped since the last `apply`, with the command
that removes them.

## `files/`

Everything under `files/` is copied into your home at the same path: `files/.vimrc`
becomes `~/.vimrc`, `files/.config/foo/bar.conf` becomes `~/.config/foo/bar.conf`.

- Files are readable by everyone (0644), or executable (0755) when they are in the repo.
  Symbolic links are copied as links. `~/.ssh` and `~/.gnupg` are created private (0700).
- A file in your home that differs is **replaced**, after a copy is saved under
  `~/.local/state/hiwthi/backup/<date-time>/`. `hiwthi diff` shows the difference first.
- Files git ignores are left out: those matched by your repo's `.gitignore` or by your own
  global ignore file. So the swap and backup files your editor leaves next to a file you
  are editing (`.vimrc.swp`, `.vimrc~`) don't reach your home. The template's `.gitignore`
  covers the common editors; add your own patterns to it.
- Files whose name ends in `.age` are encrypted: see [Secrets](secrets.md).
- A startup file you keep here (`.bashrc`, `.gitconfig`, …) gets Hiwthi's line as it is
  copied. `hiwthi check` reminds you to add the line to the repo's copy too.
- Hiwthi's own files in `~/.config/hiwthi` (`env.sh`, `interactive.sh`, `gitconfig`,
  `hgrc`, `key.txt`) can't come from `files/`; `local.bash` and `local.zsh` can.

## `local.yml` and branches

Machines differ: a work laptop needs a proxy, a server no Flatpaks, one machine a second
monitor. For each kind of machine, or a single one, make a **branch** of your repo and put
what it adds in `local.yml` there. On `main`, `local.yml` stays empty, so merging `main`
into a branch never conflicts.

```sh
cd ~/.local/share/hiwthi/repo
git switch -c laptop
# edit local.yml
git commit -am "Laptop" && git push -u origin laptop
```

and on the laptop: `hiwthi init -branch laptop <your repo>`. To bring a change from `main`
to a branch: `git switch laptop && git merge main`.

When both files set the same thing, `local.yml` wins for a single value, lists are joined
(duplicates dropped) and dictionaries are merged key by key. A branch can add to a list,
not take an entry away.

A branch's `files/` can differ from `main`'s too.
