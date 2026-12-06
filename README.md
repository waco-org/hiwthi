# hiwthi

**Hiwthi** ("Home Is Where The Heart Is", provisional name) sets up your home directory
from a description kept in a git repo of your own: shell setup, per-user tools, Python
versions, Flatpaks, GNOME settings and plain dotfiles. One description, every machine you
use. It complements [Waco](https://github.com/waco-org/waco), which sets up the system,
but doesn't need it.

*Work in progress: not usable yet.*

- Your description starts from [hiwthi-template](https://github.com/waco-org/hiwthi-template):
  `common.yml` for every home, `local.yml` for what a branch adds, `files/` for dotfiles.
- One executable, no root needed. It calls the tools that do the job (mise, uv, flatpak,
  gsettings) and downloads into your home what the system doesn't have: mise and uv at
  the versions this Hiwthi pins, checksums verified, in `~/.local/share/hiwthi/bin`. A
  system-wide copy, such as the one [Waco](https://github.com/waco-org/waco) installs,
  is always preferred.
- Commands: `hiwthi init <repo>`, `apply`, `update`, `diff`, `check`, `key` and `encrypt`
  (secrets, with [age](https://age-encryption.org/) built in); planned:
  `capture`.

**[User guide](docs/README.md)**: getting started, describing your home, secrets,
commands.

Design notes are kept in a separate, private repo for now.

## Licence

[GPL-3.0](LICENSE), like Waco.
