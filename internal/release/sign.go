package release

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
)

func SignManifest(path string, private ed25519.PrivateKey) error {
	if len(private) != ed25519.PrivateKeySize {
		return fmt.Errorf("invalid Ed25519 private key")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sig := ed25519.Sign(private, data)
	return os.WriteFile(path+".sig", sig, 0600)
}

func VerifyManifestSignature(path, signaturePath string, public ed25519.PublicKey) error {
	if len(public) != ed25519.PublicKeySize {
		return fmt.Errorf("invalid Ed25519 public key")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(signaturePath)
	if err != nil {
		return err
	}
	if !ed25519.Verify(public, data, sig) {
		return fmt.Errorf("release signature verification failed")
	}
	return nil
}

func GenerateSigningKey() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(rand.Reader)
}

func DecodePrivateKey(raw string) (ed25519.PrivateKey, error) {
	if data, err := hex.DecodeString(raw); err == nil && len(data) == ed25519.PrivateKeySize {
		return ed25519.PrivateKey(data), nil
	}
	data, err := base64.RawStdEncoding.DecodeString(raw)
	if err != nil || len(data) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("private key must be 64-byte hex or base64")
	}
	return ed25519.PrivateKey(data), nil
}
func DecodePublicKey(raw string) (ed25519.PublicKey, error) {
	if data, err := hex.DecodeString(raw); err == nil && len(data) == ed25519.PublicKeySize {
		return ed25519.PublicKey(data), nil
	}
	data, err := base64.RawStdEncoding.DecodeString(raw)
	if err != nil || len(data) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key must be 32-byte hex or base64")
	}
	return ed25519.PublicKey(data), nil
}
