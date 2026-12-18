package antigravity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

var systemCAPaths = []string{
	"/etc/ssl/cert.pem",
	"/etc/ssl/certs/ca-certificates.crt",
	"/etc/pki/tls/certs/ca-bundle.crt",
	"/etc/ssl/ca-bundle.pem",
}

// EnsureLoopbackCerts creates or reuses a local ECDSA P-256 CA and loopback
// server certificate under certsDir. On non-Windows hosts where a system PEM
// bundle exists, it also writes ca-bundle.pem combining the system bundle and
// the local CA for SSL_CERT_FILE consumers. On Windows caBundlePath is empty so
// native Win32/Schannel trust stores are never bypassed.
func EnsureLoopbackCerts(certsDir string) (cert tls.Certificate, caBundlePath string, err error) {
	if certsDir == "" {
		return tls.Certificate{}, "", fmt.Errorf("certs directory is required")
	}
	if err := os.MkdirAll(certsDir, 0700); err != nil {
		return tls.Certificate{}, "", err
	}

	caCertPath := filepath.Join(certsDir, "ca.crt")
	caKeyPath := filepath.Join(certsDir, "ca.key")
	caCert, caPEM, caKey, err := loadOrCreateLocalCA(caCertPath, caKeyPath)
	if err != nil {
		return tls.Certificate{}, "", err
	}

	leafCertPath := filepath.Join(certsDir, "server.crt")
	leafKeyPath := filepath.Join(certsDir, "server.key")
	cert, err = loadOrCreateLeafCert(leafCertPath, leafKeyPath, caCert, caKey)
	if err != nil {
		return tls.Certificate{}, "", err
	}

	if runtime.GOOS != "windows" {
		if bundlePath, bundleErr := ensureCABundle(filepath.Join(certsDir, "ca-bundle.pem"), caPEM); bundleErr == nil {
			caBundlePath = bundlePath
		}
	}
	return cert, caBundlePath, nil
}

func loadOrCreateLocalCA(certPath, keyPath string) (*x509.Certificate, []byte, *ecdsa.PrivateKey, error) {
	now := time.Now()
	if certPEM, err := os.ReadFile(certPath); err == nil {
		if keyPEM, kerr := os.ReadFile(keyPath); kerr == nil {
			if cert, key, ok := parseCA(certPEM, keyPEM); ok && now.Add(90*24*time.Hour).Before(cert.NotAfter) {
				return cert, certPEM, key, nil
			}
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, err
	}
	serial, err := randSerial()
	if err != nil {
		return nil, nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "arg-luna Local Root CA", Organization: []string{"arg-luna"}},
		NotBefore:             now.Add(-5 * time.Minute),
		NotAfter:              now.Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            0,
		MaxPathLenZero:        true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, nil, err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := writeCertFile(certPath, certPEM, 0644); err != nil {
		return nil, nil, nil, err
	}
	if err := writeCertFile(keyPath, keyPEM, 0600); err != nil {
		return nil, nil, nil, err
	}
	return cert, certPEM, key, nil
}

func parseCA(certPEM, keyPEM []byte) (*x509.Certificate, *ecdsa.PrivateKey, bool) {
	cb, _ := pem.Decode(certPEM)
	kb, _ := pem.Decode(keyPEM)
	if cb == nil || kb == nil {
		return nil, nil, false
	}
	cert, err := x509.ParseCertificate(cb.Bytes)
	if err != nil || !cert.IsCA {
		return nil, nil, false
	}
	key, err := x509.ParseECPrivateKey(kb.Bytes)
	if err != nil {
		return nil, nil, false
	}
	return cert, key, true
}

func loadOrCreateLeafCert(certPath, keyPath string, caCert *x509.Certificate, caKey *ecdsa.PrivateKey) (tls.Certificate, error) {
	now := time.Now()
	if pair, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil && len(pair.Certificate) > 0 {
		if parsed, perr := x509.ParseCertificate(pair.Certificate[0]); perr == nil {
			if now.Add(30*24*time.Hour).Before(parsed.NotAfter) && parsed.VerifyHostname("127.0.0.1") == nil && parsed.VerifyHostname("localhost") == nil {
				return pair, nil
			}
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	serial, err := randSerial()
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "localhost", Organization: []string{"arg-luna"}},
		NotBefore:    now.Add(-5 * time.Minute),
		NotAfter:     now.Add(825 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &key.PublicKey, caKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := writeCertFile(certPath, certPEM, 0644); err != nil {
		return tls.Certificate{}, err
	}
	if err := writeCertFile(keyPath, keyPEM, 0600); err != nil {
		return tls.Certificate{}, err
	}
	return tls.X509KeyPair(certPEM, keyPEM)
}

func ensureCABundle(bundlePath string, caPEM []byte) (string, error) {
	var sysPEM []byte
	for _, p := range systemCAPaths {
		if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
			sysPEM = data
			break
		}
	}
	if len(sysPEM) == 0 {
		return "", fmt.Errorf("no system CA bundle found")
	}
	combined := append([]byte{}, sysPEM...)
	if combined[len(combined)-1] != '\n' {
		combined = append(combined, '\n')
	}
	combined = append(combined, caPEM...)
	if err := writeCertFile(bundlePath, combined, 0644); err != nil {
		return "", err
	}
	return bundlePath, nil
}

func writeCertFile(path string, data []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_ = f.Chmod(mode)
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func randSerial() (*big.Int, error) {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	return rand.Int(rand.Reader, limit)
}
