package auth

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncryptedFileStoreRoundTripAndNoPlaintext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.enc")
	key := []byte(strings.Repeat("k", 32))
	store, err := NewEncryptedFileStore(path, key)
	if err != nil {
		t.Fatal(err)
	}
	secret := Token{AccessToken: "access-secret", RefreshToken: "refresh-secret"}
	if err := store.Save(context.Background(), "account", secret); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "access-secret") || strings.Contains(string(data), "refresh-secret") {
		t.Fatal("plaintext token persisted")
	}
	got, err := store.Load(context.Background(), "account")
	if err != nil || got != secret {
		t.Fatalf("got=%#v err=%v", got, err)
	}
}

func TestEncryptedFileStoreRejectsWrongKeyAndSymlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tokens.enc")
	store, _ := NewEncryptedFileStore(path, []byte(strings.Repeat("a", 32)))
	if err := store.Save(context.Background(), "a", Token{AccessToken: "x"}); err != nil {
		t.Fatal(err)
	}
	wrong, _ := NewEncryptedFileStore(path, []byte(strings.Repeat("b", 32)))
	if _, err := wrong.Load(context.Background(), "a"); err == nil {
		t.Fatal("wrong key accepted")
	}
	link := filepath.Join(dir, "link.enc")
	if err := os.Symlink(path, link); err != nil {
		t.Skip(err)
	}
	linked, _ := NewEncryptedFileStore(link, []byte(strings.Repeat("a", 32)))
	if _, err := linked.Load(context.Background(), "a"); err == nil {
		t.Fatal("symlink accepted")
	}
}
