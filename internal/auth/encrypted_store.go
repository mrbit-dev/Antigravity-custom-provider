package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type SecureStore interface{ TokenStore }

type EncryptedFileStore struct {
	path string
	key  []byte
}

func NewEncryptedFileStore(path string, key []byte) (*EncryptedFileStore, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("secure store path required")
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("secure store key must be 32 bytes")
	}
	return &EncryptedFileStore{path: filepath.Clean(path), key: append([]byte(nil), key...)}, nil
}

func NewEncryptedFileStoreFromEnv(path, env string) (*EncryptedFileStore, error) {
	if env == "" {
		env = "ARG_LUNA_STORAGE_KEY"
	}
	raw := strings.TrimSpace(os.Getenv(env))
	if raw == "" {
		return nil, fmt.Errorf("secure store key environment variable is empty")
	}
	key, err := decodeStorageKey(raw)
	if err != nil {
		return nil, err
	}
	return NewEncryptedFileStore(path, key)
}

func decodeStorageKey(raw string) ([]byte, error) {
	if key, err := hex.DecodeString(raw); err == nil && len(key) == 32 {
		return key, nil
	}
	key, err := base64.RawStdEncoding.DecodeString(raw)
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("secure store key must be 32-byte hex or base64")
	}
	return key, nil
}

func (s *EncryptedFileStore) Load(ctx context.Context, id string) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, err
	}
	if err := s.rejectSymlink(); err != nil {
		return Token{}, err
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return Token{}, err
	}
	plain, err := s.decrypt(data)
	if err != nil {
		return Token{}, err
	}
	var tokens map[string]Token
	if err := json.Unmarshal(plain, &tokens); err != nil {
		return Token{}, fmt.Errorf("invalid secure token store: %w", err)
	}
	token, ok := tokens[id]
	if !ok {
		return Token{}, fmt.Errorf("token not found")
	}
	return token, nil
}

func (s *EncryptedFileStore) Save(ctx context.Context, id string, token Token) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" || token.AccessToken == "" {
		return fmt.Errorf("token id and access token are required")
	}
	tokens := map[string]Token{}
	if data, err := os.ReadFile(s.path); err == nil {
		plain, e := s.decrypt(data)
		if e != nil {
			return e
		}
		if e := json.Unmarshal(plain, &tokens); e != nil {
			return e
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	tokens[id] = token
	plain, err := json.Marshal(tokens)
	if err != nil {
		return err
	}
	return s.writeAtomic(s.encrypt(plain))
}

func (s *EncryptedFileStore) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	plain, err := s.decrypt(data)
	if err != nil {
		return err
	}
	var tokens map[string]Token
	if err := json.Unmarshal(plain, &tokens); err != nil {
		return err
	}
	delete(tokens, id)
	next, err := json.Marshal(tokens)
	if err != nil {
		return err
	}
	return s.writeAtomic(s.encrypt(next))
}

func (s *EncryptedFileStore) rejectSymlink() error {
	if st, err := os.Lstat(s.path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink secure store")
	}
	return nil
}
func (s *EncryptedFileStore) encrypt(plain []byte) []byte {
	block, _ := aes.NewCipher(s.key)
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	_, _ = io.ReadFull(rand.Reader, nonce)
	return append(nonce, gcm.Seal(nil, nonce, plain, nil)...)
}
func (s *EncryptedFileStore) decrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(data) < gcm.NonceSize() {
		return nil, fmt.Errorf("invalid encrypted token store")
	}
	return gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
}
func (s *EncryptedFileStore) writeAtomic(data []byte) error {
	if err := s.rejectSymlink(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".arg-luna-token-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0600); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, s.path)
}
