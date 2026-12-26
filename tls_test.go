package easytcp

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"os"
	"testing"
	"time"
)

func identity(t testing.TB, expiry time.Time) (string, string, Client) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, NotBefore: time.Now().Add(-time.Hour), NotAfter: expiry, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := dir + "/" + name
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(cert) {
		t.Fatal("certificate")
	}
	return write("cert", cert), write("key", pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: raw})), Client{roots}
}

func exchange(t *testing.T, a, b net.Conn) {
	t.Helper()
	data := bytes.Repeat([]byte("easy"), 12000)
	for range 2 {
		done := make(chan error, 1)
		go func(src net.Conn) { _, err := src.Write(data); done <- err }(a)
		got := make([]byte, len(data))
		if _, err := io.ReadFull(b, got); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, got) {
			t.Fatal("data mismatch")
		}
		a, b = b, a
	}
}

func TestHandshake(t *testing.T) {
	for _, test := range []string{"valid", "wrong-host", "expired", "unknown-root"} {
		t.Run(test, func(t *testing.T) {
			expiry := time.Now().Add(time.Hour)
			if test == "expired" {
				expiry = time.Now().Add(-time.Minute)
			}
			cert, key, client := identity(t, expiry)
			sc, err := loadContext(cert, key)
			if err != nil {
				t.Fatal(err)
			}
			defer sc.free()
			host := "localhost"
			if test == "wrong-host" {
				host = "other.invalid"
			}
			if test == "unknown-root" {
				client.Roots = x509.NewCertPool()
			}
			a, b := net.Pipe()
			defer a.Close()
			defer b.Close()
			a.SetDeadline(time.Now().Add(3 * time.Second))
			b.SetDeadline(time.Now().Add(3 * time.Second))
			done := make(chan error, 1)
			var server *stream
			go func() { var e error; server, e = sc.accept(a); done <- e }()
			conn, err := client.connect(context.Background(), b, host)
			serverErr := <-done
			if server != nil {
				defer server.Close()
			}
			if test != "valid" {
				var verify *tls.CertificateVerificationError
				if !errors.As(err, &verify) || serverErr == nil {
					t.Fatalf("client %v server %v", err, serverErr)
				}
				return
			}
			if err != nil || serverErr != nil {
				t.Fatalf("client %v server %v", err, serverErr)
			}
			s := conn.(*tls.Conn).ConnectionState()
			t.Log(tls.VersionName(s.Version), s.CurveID, tls.CipherSuiteName(s.CipherSuite))
			if err := checkProfile(s); err != nil {
				t.Fatal(err)
			}
			exchange(t, conn, server)
		})
	}
}

// Corrupt only application records after a successful handshake.
type corruptConn struct {
	net.Conn
	corrupt bool
}

func (c *corruptConn) Write(p []byte) (int, error) {
	if c.corrupt && len(p) > 0 {
		p = bytes.Clone(p)
		p[len(p)-1] ^= 1
	}
	return c.Conn.Write(p)
}

func TestCorruptRecord(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	defer sc.free()
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	a.SetDeadline(time.Now().Add(3 * time.Second))
	b.SetDeadline(time.Now().Add(3 * time.Second))
	raw := &corruptConn{Conn: b}
	done := make(chan error, 1)
	go func() {
		conn, err := client.connect(t.Context(), raw, "localhost")
		if err == nil {
			raw.corrupt = true
			_, err = conn.Write([]byte("test"))
		}
		done <- err
	}()
	server, err := sc.accept(a)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	n, err := server.Read(make([]byte, 8))
	if n != 0 || !errors.Is(err, errTLS) {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestRejectOtherSuite(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	pair, err := tls.LoadX509KeyPair(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	a.SetDeadline(time.Now().Add(3 * time.Second))
	b.SetDeadline(time.Now().Add(3 * time.Second))
	server := tls.Server(a, &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS13, CurvePreferences: []tls.CurveID{tls.SecP384r1MLKEM1024}, CipherSuites: []uint16{tls.TLS_AES_256_GCM_SHA384}})
	done := make(chan error, 1)
	go func() { done <- server.Handshake() }()
	conn, err := client.connect(t.Context(), b, "localhost")
	serverErr := <-done
	if err == nil && serverErr == nil {
		if checkProfile(conn.(*tls.Conn).ConnectionState()) != nil {
			t.Fatal("accepted incompatible profile")
		}
		t.Skip("standard server selected the required suite")
	}
	if !errors.Is(err, ErrProfile) || conn != nil {
		t.Fatalf("client %v server %v", err, serverErr)
	}
}

func TestErrorsOmitPrivateData(t *testing.T) {
	const marker = "private-fixture-do-not-log"
	check := func(err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected failure")
		}
		if bytes.Contains([]byte(err.Error()), []byte(marker)) {
			t.Fatal("error exposed private data")
		}
	}
	cert, _, _ := identity(t, time.Now().Add(time.Hour))
	path := t.TempDir() + "/" + marker
	if err := os.WriteFile(path, []byte(marker), 0600); err != nil {
		t.Fatal(err)
	}
	sc, err := loadContext(cert, path)
	if sc != nil {
		sc.free()
		t.Fatal("invalid key accepted")
	}
	check(err)

	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	m := MessageConn{conn: a, cfg: MessageConfig{MaxBytes: 4, Timeout: time.Second}}
	check(m.Send([]byte(marker)))
	b.SetDeadline(time.Now().Add(time.Second))
	sent := make(chan error, 1)
	go func() {
		_, err := b.Write([]byte{1, 0, 0, 0, byte(len(marker))})
		sent <- err
	}()
	p, err := m.Receive()
	if p != nil || !errors.Is(err, ErrMessage) {
		t.Fatal("unexpected frame result")
	}
	check(err)
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	if _, err := b.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal("transport not closed")
	}
}
