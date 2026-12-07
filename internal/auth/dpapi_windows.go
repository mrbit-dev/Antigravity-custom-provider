//go:build windows

package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var crypt32 = syscall.NewLazyDLL("crypt32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var procCryptProtectData = crypt32.NewProc("CryptProtectData")
var procCryptUnprotectData = crypt32.NewProc("CryptUnprotectData")
var procLocalFree = kernel32.NewProc("LocalFree")

type dpapiBlob struct {
	cbData uint32
	pbData *byte
}
type PlatformStore struct{ path string }

// PlatformStore uses Windows user/machine DPAPI through CryptProtectData. The
// file is only an index of encrypted values; it never imports unrelated token
// databases or persists plaintext credentials.
func NewPlatformStore(path string) (TokenStore, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("platform store path required")
	}
	return &PlatformStore{path: filepath.Clean(path)}, nil
}

func (s *PlatformStore) Load(ctx context.Context, id string) (Token, error) {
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
	var records map[string]string
	if err := json.Unmarshal(data, &records); err != nil {
		return Token{}, fmt.Errorf("invalid DPAPI token store: %w", err)
	}
	encoded, ok := records[id]
	if !ok {
		return Token{}, fmt.Errorf("token not found")
	}
	ciphertext, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return Token{}, err
	}
	plain, err := unprotectDPAPI(ciphertext)
	if err != nil {
		return Token{}, err
	}
	var token Token
	if err := json.Unmarshal(plain, &token); err != nil {
		return Token{}, fmt.Errorf("invalid DPAPI token record: %w", err)
	}
	return token, nil
}

func (s *PlatformStore) Save(ctx context.Context, id string, token Token) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" || token.AccessToken == "" {
		return fmt.Errorf("token id and access token are required")
	}
	records := map[string]string{}
	if data, err := os.ReadFile(s.path); err == nil {
		if err := json.Unmarshal(data, &records); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	plain, err := json.Marshal(token)
	if err != nil {
		return err
	}
	ciphertext, err := protectDPAPI(plain)
	if err != nil {
		return err
	}
	records[id] = base64.RawStdEncoding.EncodeToString(ciphertext)
	data, err := json.Marshal(records)
	if err != nil {
		return err
	}
	return s.writeAtomic(data)
}

func (s *PlatformStore) Delete(ctx context.Context, id string) error {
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
	var records map[string]string
	if err := json.Unmarshal(data, &records); err != nil {
		return err
	}
	delete(records, id)
	next, err := json.Marshal(records)
	if err != nil {
		return err
	}
	return s.writeAtomic(next)
}

func (s *PlatformStore) rejectSymlink() error {
	if st, err := os.Lstat(s.path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink platform store")
	}
	return nil
}
func (s *PlatformStore) writeAtomic(data []byte) error {
	if err := s.rejectSymlink(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".arg-luna-dpapi-*.tmp")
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

func protectDPAPI(data []byte) ([]byte, error)   { return cryptDPAPI(procCryptProtectData, data) }
func unprotectDPAPI(data []byte) ([]byte, error) { return cryptDPAPI(procCryptUnprotectData, data) }
func cryptDPAPI(proc *syscall.LazyProc, data []byte) ([]byte, error) {
	in := dpapiBlob{cbData: uint32(len(data))}
	if len(data) > 0 {
		in.pbData = &data[0]
	}
	var out dpapiBlob
	ret, _, callErr := proc.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&out)))
	if ret == 0 {
		if callErr != nil {
			return nil, callErr
		}
		return nil, fmt.Errorf("DPAPI operation failed")
	}
	if out.cbData == 0 || out.pbData == nil {
		return nil, fmt.Errorf("DPAPI returned empty data")
	}
	result := make([]byte, out.cbData)
	copy(result, unsafe.Slice(out.pbData, out.cbData))
	_, _, _ = procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	return result, nil
}
