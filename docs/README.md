# Hiwthi user guide

Hiwthi sets up your home directory from a description kept in a git repo of your own:
shell setup, your git and Mercurial identity, per-user tools, Python versions, Flatpaks
and plain dotfiles. You describe your home once; every machine you use gets it.

*Hiwthi is young: the versions below 0.1.0 are previews. GNOME settings are planned for
0.0.3. Linux only so far (x86_64 and aarch64).*

1. [Getting started](getting-started.md): install Hiwthi, make your repo, set up a
   machine.
2. [Describing your home](description.md): `common.yml`, `local.yml`, branches and
   `files/`.
3. [Secrets](secrets.md): encrypted files, your key and its passphrase.
4. [Commands](commands.md): everything Hiwthi does, command by command.

## What Hiwthi does and doesn't do

- It **adds to your home and changes only what it manages**: the files you put in your
  repo, one marked line in each shell and version-control startup file, and its own files
  in `~/.config/hiwthi`. A file it replaces is saved first.
- It **installs what is missing and never upgrades**: tools, Python versions and Flatpaks
  you list are installed once; upgrading stays with mise, uv and flatpak.
- It **needs no root and no other software**: git and age are built in. It uses the
  system's mise and uv when there are any, and otherwise downloads its own, checked against
  checksums built into Hiwthi.
- It **doesn't set up the system**: system packages, services and other users are the job
  of the administrator, or of [Waco](https://github.com/waco-org/waco).
