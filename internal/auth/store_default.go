package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// OpenDefaultTokenStore opens the safest available TokenStore for the current platform.
func OpenDefaultTokenStore(dir, backend string) (TokenStore, error) {
	mode := strings.ToLower(strings.TrimSpace(backend))
	if mode == "" || mode == "auto" {
		if runtime.GOOS == "windows" {
			mode = "dpapi"
		} else {
			mode = "encrypted-file"
		}
	}
	switch mode {
	case "memory":
		return NewMemoryStore(), nil
	case "dpapi":
		if strings.TrimSpace(dir) == "" {
			return nil, fmt.Errorf("dpapi storage directory is required")
		}
		return NewPlatformStore(filepath.Join(dir, "tokens.dpapi.json"))
	case "encrypted-file":
		if strings.TrimSpace(dir) == "" {
			return nil, fmt.Errorf("encrypted storage directory is required")
		}
		tokenPath := filepath.Join(dir, "tokens.enc")
		if strings.TrimSpace(os.Getenv("ARG_LUNA_STORAGE_KEY")) != "" {
			return NewEncryptedFileStoreFromEnv(tokenPath, "ARG_LUNA_STORAGE_KEY")
		}
		key, err := loadOrCreateStorageKey(filepath.Join(dir, "storage.key"))
		if err != nil {
			return nil, err
		}
		return NewEncryptedFileStore(tokenPath, key)
	default:
		return nil, fmt.Errorf("unsupported token storage backend %q", backend)
	}
}

func loadOrCreateStorageKey(keyPath string) ([]byte, error) {
	if st, err := os.Lstat(keyPath); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("refusing symlink storage key")
	}
	if raw, err := os.ReadFile(keyPath); err == nil {
		return decodeStorageKey(strings.TrimSpace(string(raw)))
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0700); err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	encoded := hex.EncodeToString(key) + "\n"
	f, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if os.IsExist(err) {
			raw, readErr := os.ReadFile(keyPath)
			if readErr != nil {
				return nil, readErr
			}
			return decodeStorageKey(strings.TrimSpace(string(raw)))
		}
		return nil, err
	}
	_, writeErr := f.WriteString(encoded)
	closeErr := f.Close()
	if writeErr != nil {
		return nil, writeErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return key, nil
}
