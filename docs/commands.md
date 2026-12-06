# Commands

Options may be written with one dash or two (`-verbose`, `--verbose`) and, for `init` and
`encrypt`, after the other arguments too. Every command that reads your repo takes
`-repo DIR`; the default is `~/.local/share/hiwthi/repo`.

| Command | What it does |
|---|---|
| `hiwthi init URL` | clone your repo, then apply it |
| `hiwthi update` | pull your repo, then apply it |
| `hiwthi apply` | make your home match the description |
| `hiwthi diff` | show what `apply` would change |
| `hiwthi check` | report what `apply` can't put right by itself |
| `hiwthi key` | make, store or get your key |
| `hiwthi encrypt FILE...` | encrypt files of your home into the repo |
| `hiwthi config` | show the description, both files merged |
| `hiwthi version` | show Hiwthi's version |

## `init [-branch NAME] [-no-apply] [-verbose] URL`

Clones your repo (over SSH with your SSH agent; a public repo over HTTPS works too) into `~/.local/share/hiwthi/repo` (or
`-repo DIR`), checks out `-branch NAME` if given, then applies it. If the repo holds
`key.age` and the machine has no key, it first asks for the passphrase (Enter skips). Safe
to run again: a directory that already holds the same repo is just applied again.

`-no-apply` clones without applying.

## `update [-verbose]`

Pulls your repo, fast-forward only, then applies it, even when nothing new came in. A
repo with commits of its own that aren't pushed can't be fast-forwarded: push or merge
first, with git.

## `apply [-verbose]`

Makes your home match the description, in this order: `files/`, the shell, the identity,
then the installations (tools, Python, Flatpaks), which take longest and need the network.
Each part goes on when another fails.

It prints one line per change, such as `~/.bashrc: line added` or
`~/.vimrc: replaced, old copy in ~/.local/state/hiwthi/backup/…`, and nothing when
everything was already in place.
Errors go to standard error and make the exit status 1.

When downloading or installing with mise or uv takes more than two seconds, a line on the
terminal says what is going on (`installing tools with mise…`).

`-verbose` also prints notes: what was skipped and why, which mise and uv were used, and
the full output of mise, uv and flatpak.

## `diff`

Shows, as a unified diff, what `apply` would change in the files it writes, without
writing anything: the files from `files/` (new ones in full), the lines in your startup
files and Hiwthi's own files in `~/.config/hiwthi`. A secret only made private is shown as
a change of permissions. For tools, Python versions and Flatpaks, it compares the description
with what the last `apply` installed: entries added (`apply` installs them) and dropped
(they stay installed; the command to remove them is given). Prints `no differences` when
there are none.

## `check`

Reports, without changing anything, what `apply` can't put right by itself:

- a missing system piece: no flatpak for `flatpaks:`, neither git nor Mercurial for
  `identity:`;
- the key: missing on this machine, or not yet stored in the repo;
- files in `files/` that `apply` leaves out, and why;
- Hiwthi's line missing from a startup file you keep in `files/`;
- copies of mise and uv Hiwthi downloaded that a system copy now makes unnecessary.

Prints `nothing to report` when all is well. Its exit status is 0 even with findings; 1
means the check itself failed.

## `key`

Makes sure this machine has your key and your repo a copy protected by a passphrase,
doing what is missing:

| Key on this machine | `key.age` in the repo | `hiwthi key` |
|---|---|---|
| no | no | makes a key, asks for a new passphrase twice, writes both |
| yes | no | asks for a new passphrase, writes `key.age` |
| no | yes | asks for the passphrase, writes the key |
| yes | yes | asks for the passphrase, checks they are the same key |

It needs a terminal, gives three tries, and never commits: commit and push `key.age`
yourself. See [Secrets](secrets.md).

## `encrypt FILE...`

Encrypts each file, which must be in your home, into `files/` as `.age`, for your key:
`~/.pypirc` becomes `files/.pypirc.age`. Refuses a file that `files/` already holds
unencrypted, and Hiwthi's own files. Says `unchanged` when the `.age` file already holds
the same content.

## `config`

Prints the description as Hiwthi sees it: `common.yml` and `local.yml` merged, after
checking both.
