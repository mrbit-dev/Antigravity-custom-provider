package server

import (
	"arg-luna/internal/antigravity"
	"bufio"
	"crypto/tls"
	"net"
	"os"
	"path/filepath"
	"time"
)

type peekConn struct {
	net.Conn
	br *bufio.Reader
}

func (c *peekConn) Read(p []byte) (int, error) {
	return c.br.Read(p)
}

type peekMuxListener struct {
	net.Listener
	tlsConfig *tls.Config
}

func (l *peekMuxListener) Accept() (net.Conn, error) {
	raw, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	if l.tlsConfig == nil {
		return raw, nil
	}
	br := bufio.NewReader(raw)
	_ = raw.SetReadDeadline(time.Now().Add(5 * time.Second))
	first, peekErr := br.Peek(1)
	_ = raw.SetReadDeadline(time.Time{})
	pc := &peekConn{Conn: raw, br: br}
	if peekErr == nil && len(first) == 1 && first[0] == 0x16 {
		return tls.Server(pc, l.tlsConfig), nil
	}
	return pc, nil
}

// WrapLoopbackTLSMux multiplexes HTTP and TLS (byte 0x16 ClientHello) on ln
// using the given certificate. When cert has no leaf certificates, ln is returned unchanged.
func WrapLoopbackTLSMux(ln net.Listener, cert tls.Certificate) net.Listener {
	if len(cert.Certificate) == 0 {
		return ln
	}
	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
		NextProtos:   []string{"h2", "http/1.1"},
	}
	return &peekMuxListener{Listener: ln, tlsConfig: tlsCfg}
}

// ListenAndServeWithHook binds the server listener (with automatic loopback TLS
// multiplexing when local certs can be prepared), invokes onListening right before
// serving, and serves incoming requests until Shutdown or error.
func (s *Server) ListenAndServeWithHook(onListening func()) error {
	ln, err := net.Listen("tcp", s.http.Addr)
	if err != nil {
		return err
	}
	if os.Getenv("ARG_LUNA_DISABLE_LOOPBACK_TLS") != "1" {
		certsDir := filepath.Join(filepath.Dir(s.configStore().Path()), "certs")
		if cert, _, certErr := antigravity.EnsureLoopbackCerts(certsDir); certErr == nil {
			ln = WrapLoopbackTLSMux(ln, cert)
		} else if s.log != nil {
			s.log.Warn("loopback TLS setup skipped; serving plain HTTP only", "err", certErr)
		}
	}
	if onListening != nil {
		onListening()
	}
	return s.http.Serve(ln)
}
