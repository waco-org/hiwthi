# Secrets

Tokens, passwords and private configuration can live in your repo **encrypted**, with
[age](https://age-encryption.org/), which is built into Hiwthi. A file in `files/` whose
name ends in `.age` is decrypted on the way: `files/.pypirc.age` becomes `~/.pypirc`,
readable only by you.

## One key for all your machines

All your machines share one key. It lives in `~/.config/hiwthi/key.txt` on each machine
and, **protected by a passphrase**, in your repo as `key.age`. A new machine gets the key by
asking you for the passphrase; nothing has to be copied by hand.

So your secrets are as safe as your repo and your passphrase together:

- keep the repo **private**;
- choose a **long passphrase** you don't use anywhere else, and keep it somewhere safe
  (a password manager). Without it, a new machine can't decrypt your secrets.

## Make the key, once

```sh
hiwthi key
```

On a machine where neither the key nor `key.age` exists yet, `hiwthi key` makes a key,
asks for a passphrase twice and writes both files. Commit and push `key.age`:

```sh
cd ~/.local/share/hiwthi/repo
git add key.age && git commit -m "My key" && git push
```

`hiwthi key` needs a terminal to ask for the passphrase.

## Encrypt a file

```sh
hiwthi encrypt ~/.pypirc
```

writes `files/.pypirc.age`. Commit the `.age` file, **never the plain one**. After
changing the file in your home, run `hiwthi encrypt` again; it says `unchanged` if there is
nothing new. Several files at once are fine: `hiwthi encrypt ~/.pypirc ~/.netrc`.

If a secret was ever committed unencrypted and pushed, removing it isn't enough: it stays
in the repository's history. Change the secret (a new token, a new password).

## On another machine

`hiwthi init` sees `key.age` in your repo and asks for the passphrase before applying.
Press Enter to skip: everything else is applied, and the encrypted files are left out
until you run

```sh
hiwthi key
```

which asks again and writes the key. Then `hiwthi apply`.

Where the machine has both the key and `key.age`, `hiwthi key` asks for the passphrase and
checks that they are the same key: a quick way to make sure you still remember it.

## Without Hiwthi

`key.age` is an ordinary age file: `age -d key.age` gives the key back. The `.age` files
under `files/` decrypt with it: `age -d -i key.txt files/.pypirc.age`.

## Good to know

- Decrypted files are readable only by you (0600). If the file was already in your home
  with the same content but readable by others, `apply` makes it private.
- A machine without the key gets everything else; the encrypted files are skipped, and
  `apply -verbose` and `check` say so.
- A key that doesn't decrypt a file is an error for that file only.
- Copying `key.txt` from another machine by hand works too (keep it readable only by you:
  `chmod 600`).
- Changing the passphrase, or replacing the key, aren't supported yet.
