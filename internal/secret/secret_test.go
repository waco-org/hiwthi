package secret

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func init() { WorkFactor = 10 } // fast tests

func TestProtectUnlock(t *testing.T) {
	text, public, err := Generate(time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(public, "age1") || !strings.Contains(string(text), "# public key: "+public) {
		t.Fatalf("key file:\n%s", text)
	}
	protected, err := Protect(text, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(protected), "-----BEGIN AGE ENCRYPTED FILE-----") ||
		bytes.Contains(protected, []byte("AGE-SECRET-KEY")) {
		t.Fatalf("protected copy:\n%s", protected)
	}
	if _, err := Unlock(protected, "wrong"); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("wrong passphrase: %v", err)
	}
	got, err := Unlock(protected, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, text) {
		t.Fatalf("unlocked:\n%s\nwant:\n%s", got, text)
	}

	// Something else protected by a passphrase isn't a key.
	notKey, err := Protect([]byte("hello\n"), "p")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Unlock(notKey, "p"); err == nil || errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("not a key: %v", err)
	}
}

func TestEncryptDecrypt(t *testing.T) {
	text, _, err := Generate(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Encrypt(text, []byte("s3cret"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decrypt(text, b)
	if err != nil || string(got) != "s3cret" {
		t.Fatalf("decrypted %q, %v", got, err)
	}
	other, _, _ := Generate(time.Now())
	if _, err := Decrypt(other, b); err == nil {
		t.Fatal("decrypted with another key")
	}
}

func TestSame(t *testing.T) {
	a, _, _ := Generate(time.Now())
	b, _, _ := Generate(time.Now())
	// Comments don't count.
	lines := strings.Split(strings.TrimSpace(string(a)), "\n")
	bare := []byte(lines[len(lines)-1] + "\n")
	if same, err := Same(a, bare); err != nil || !same {
		t.Fatalf("same key, comments aside: %v, %v", same, err)
	}
	if same, err := Same(a, b); err != nil || same {
		t.Fatalf("different keys: %v, %v", same, err)
	}
	if _, err := Same(a, []byte("junk\n")); err == nil {
		t.Fatal("junk accepted")
	}
}
