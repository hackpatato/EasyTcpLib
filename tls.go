// Package easytcp provides authenticated TLS streams over TCP.
package easytcp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"time"
)

const handshakeTimeout = 10 * time.Second

var ErrProfile = errors.New("easytcp: incompatible TLS profile")

func checkProfile(s tls.ConnectionState) error {
	if s.Version != tls.VersionTLS13 || s.CurveID != tls.SecP384r1MLKEM1024 || s.CipherSuite != tls.TLS_AES_256_GCM_SHA384 {
		return ErrProfile
	}
	return nil
}

// Client uses system roots by default. A non-nil Roots replaces them.
type Client struct{ Roots *x509.CertPool }

// DialContext verifies the host in address using the system trust store.
func DialContext(ctx context.Context, address string) (net.Conn, error) {
	return (Client{}).DialContext(ctx, address)
}

// DialContext applies ctx to both TCP setup and the TLS handshake.
func (c Client) DialContext(ctx context.Context, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	raw, err := new(net.Dialer).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	return c.connect(ctx, raw, host)
}

func (c Client) connect(ctx context.Context, raw net.Conn, host string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, handshakeTimeout)
	defer cancel()
	conn := tls.Client(raw, &tls.Config{
		ServerName: host, RootCAs: c.Roots, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.SecP384r1MLKEM1024}, VerifyConnection: checkProfile,
	})
	if err := conn.HandshakeContext(ctx); err != nil {
		raw.Close()
		return nil, err
	}
	return conn, nil
}
