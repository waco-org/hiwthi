# Getting started

## 1. Install Hiwthi

Hiwthi is a single executable. On a machine set up with
[Waco](https://github.com/waco-org/waco), it may already be installed: try
`hiwthi version`.

Otherwise, download it from the [releases](https://github.com/waco-org/hiwthi/releases),
check it, and put it in `~/.local/bin`:

```sh
v=0.0.2                     # the release you want
f=hiwthi-$v-linux-$(uname -m)
cd "$(mktemp -d)"
curl -fLO https://github.com/waco-org/hiwthi/releases/download/v$v/$f
curl -fLO https://github.com/waco-org/hiwthi/releases/download/v$v/SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS    # must say: OK
mkdir -p ~/.local/bin
install -m 755 $f ~/.local/bin/hiwthi
hiwthi version
```

If the last line says `command not found`, `~/.local/bin` isn't on your `PATH` yet: open
a new terminal (most distributions add it once it exists), or run `~/.local/bin/hiwthi`
for now. Once Hiwthi has set up your shell, the `path:` setting can take care of it.

## 2. Make your repo

Your description lives in a git repo of your own, made once from
[hiwthi-template](https://github.com/waco-org/hiwthi-template).

- **On GitHub:** open the template, "Use this template", and make the new repository
  **private**.
- **Elsewhere** (GitLab, your own server): create an empty private repository, then
  ```sh
  git clone https://github.com/waco-org/hiwthi-template my-home
  cd my-home
  git remote set-url origin <your repository's URL>
  git push -u origin main
  ```

Keep it private: it describes your home, and its secrets are only as safe as your
passphrase (see [Secrets](secrets.md)).

Hiwthi clones it over **SSH** (`git@github.com:you/my-home.git`), with the key in your SSH
agent, as `git` does. Private repositories over HTTPS aren't supported yet.

## 3. Set up a machine

```sh
hiwthi init git@github.com:you/my-home.git
```

`init` clones your repo into `~/.local/share/hiwthi/repo` and applies it. Fresh from the
template, everything is commented out, so it changes almost nothing yet: that's the point
of starting here. It's safe to run `init` again.

For a machine that uses a branch of your repo (see [branches](description.md#localyml-and-branches)):
`hiwthi init -branch laptop git@github.com:you/my-home.git`.

## 4. Describe your home

Your copy of the repo is `~/.local/share/hiwthi/repo`. Edit `common.yml` there: uncomment
a section, fill it in (see [Describing your home](description.md)), then

```sh
hiwthi diff      # what apply would change; nothing is written
hiwthi apply     # do it
hiwthi check     # anything apply can't put right by itself
```

`diff` covers everything `apply` writes: the files from `files/`, the lines in your
startup files and Hiwthi's own files, shown as a unified diff, and the tools, Python
versions and Flatpaks added or dropped since the last `apply`.

`apply` prints one line per thing it changes and nothing when everything is already in
place. When a download or an installation takes more than a moment, it says what it is
doing. Add `-verbose` to also see what it skipped and why. Open a new terminal to get the
new shell settings.

To keep a dotfile in your repo, copy it under `files/` at its path in your home
(`files/.vimrc` becomes `~/.vimrc`). When `apply` replaces a file that differs, it saves
the old one under `~/.local/state/hiwthi/backup/<date-time>/` first.

When you are happy, commit and push with git, from the repo:

```sh
cd ~/.local/share/hiwthi/repo
git add -A && git commit -m "My shell" && git push
```

Hiwthi doesn't need git, but you do for this step: install it if the machine has none.

## 5. Keep machines in step

On your other machines:

```sh
hiwthi update
```

`update` pulls your repo (fast-forward only: commit your local changes first, or the
pull is refused) and applies it, even when nothing new came in, so it also puts back
anything that drifted.

## Next

- [Secrets](secrets.md): keep tokens and passwords in your repo, encrypted.
- [Commands](commands.md): all commands and their options.
