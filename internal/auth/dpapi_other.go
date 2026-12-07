//go:build !windows

package auth

import (
	"context"
	"fmt"
)

type PlatformStore struct{}

func NewPlatformStore(_ string) (TokenStore, error) {
	return nil, fmt.Errorf("native platform secure storage is unavailable on this platform; use encrypted file storage")
}

func (PlatformStore) Load(context.Context, string) (Token, error) {
	return Token{}, fmt.Errorf("platform store unavailable")
}
func (PlatformStore) Save(context.Context, string, Token) error {
	return fmt.Errorf("platform store unavailable")
}
func (PlatformStore) Delete(context.Context, string) error {
	return fmt.Errorf("platform store unavailable")
}
