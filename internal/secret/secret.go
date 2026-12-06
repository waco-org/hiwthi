// Package secret handles the age key that decrypts a repo's secrets: making
// it, keeping a passphrase-protected copy of it in the repo, and encrypting
// files with it.
//
// One key serves all the user's machines. A new machine gets it from the
// repo by typing the passphrase; copying the key file by hand works too.
package secret

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"filippo.io/age"
	"filippo.io/age/armor"
)

// RepoFile is the passphrase-protected copy of the key, at the top of the
// repo: outside files/, so apply never copies it into the home.
const RepoFile = "key.age"

// ErrWrongPassphrase is returned by Unlock when the passphrase doesn't open
// the protected key.
var ErrWrongPassphrase = errors.New("wrong passphrase")

// WorkFactor is scrypt's for the protected key: age's default, about a
// second and 256 MiB on a current machine. Tests lower it.
var WorkFactor = 18

// Generate makes a new key and returns it in age's key file format, as
// age-keygen writes it, with its public key.
func Generate(now time.Time) (text []byte, public string, _ error) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, "", err
	}
	public = id.Recipient().String()
	text = fmt.Appendf(nil, "# created: %s\n# public key: %s\n%s\n",
		now.Format(time.RFC3339), public, id)
	return text, public, nil
}

// Parse reads a key file: one key or more, and comments. It returns the
// public keys that encrypt for them, as text and as recipients.
func Parse(text []byte) (public []string, _ []age.Recipient, _ error) {
	ids, err := age.ParseIdentities(bytes.NewReader(text))
	if err != nil {
		return nil, nil, err
	}
	var rs []age.Recipient
	for _, id := range ids {
		switch id := id.(type) {
		case *age.X25519Identity:
			rs = append(rs, id.Recipient())
			public = append(public, id.Recipient().String())
		case *age.HybridIdentity:
			rs = append(rs, id.Recipient())
			public = append(public, id.Recipient().String())
		}
	}
	if len(rs) == 0 {
		return nil, nil, errors.New("no key Hiwthi can encrypt with")
	}
	return public, rs, nil
}

// Same reports whether two key files hold the same keys, comments aside.
func Same(a, b []byte) (bool, error) {
	pa, _, err := Parse(a)
	if err != nil {
		return false, err
	}
	pb, _, err := Parse(b)
	if err != nil {
		return false, err
	}
	slices.Sort(pa)
	slices.Sort(pb)
	return slices.Equal(pa, pb), nil
}

// Protect encrypts a key file with a passphrase, armored: the content of
// RepoFile. age -d decrypts it too.
func Protect(text []byte, passphrase string) ([]byte, error) {
	r, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, err
	}
	r.SetWorkFactor(WorkFactor)
	var buf bytes.Buffer
	a := armor.NewWriter(&buf)
	w, err := age.Encrypt(a, r)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(text); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	if err := a.Close(); err != nil {
		return nil, err
	}
	buf.WriteString("\n")
	return buf.Bytes(), nil
}

// Unlock decrypts RepoFile's content with the passphrase and checks that
// it is a key file.
func Unlock(protected []byte, passphrase string) ([]byte, error) {
	id, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, err
	}
	var src io.Reader = bytes.NewReader(protected)
	if strings.HasPrefix(strings.TrimSpace(string(protected)), armor.Header) {
		src = armor.NewReader(src)
	}
	r, err := age.Decrypt(src, id)
	if err != nil {
		var nomatch *age.NoIdentityMatchError
		if errors.As(err, &nomatch) {
			return nil, ErrWrongPassphrase
		}
		return nil, err
	}
	text, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if _, _, err := Parse(text); err != nil {
		return nil, fmt.Errorf("not an age key: %w", err)
	}
	return text, nil
}

// Encrypt encrypts content for the keys of a key file, unarmored, as age -r
// does by default.
func Encrypt(keyText, content []byte) ([]byte, error) {
	_, rs, err := Parse(keyText)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, rs...)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(content); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Decrypt decrypts unarmored content with the keys of a key file.
func Decrypt(keyText, content []byte) ([]byte, error) {
	ids, err := age.ParseIdentities(bytes.NewReader(keyText))
	if err != nil {
		return nil, err
	}
	r, err := age.Decrypt(bytes.NewReader(content), ids...)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}
