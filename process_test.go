package easytcp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Two OS pipes provide a full-duplex transport even on socket-free runners.
type pipeTransport struct {
	*os.File
	out *os.File
}

func (p pipeTransport) Write(b []byte) (int, error)        { return p.out.Write(b) }
func (p pipeTransport) Close() error                       { p.out.Close(); return p.File.Close() }
func (p pipeTransport) LocalAddr() net.Addr                { return &net.TCPAddr{} }
func (p pipeTransport) RemoteAddr() net.Addr               { return &net.TCPAddr{} }
func (p pipeTransport) SetWriteDeadline(d time.Time) error { return p.out.SetWriteDeadline(d) }
func (p pipeTransport) SetDeadline(d time.Time) error {
	if err := p.SetReadDeadline(d); err != nil {
		return err
	}
	return p.SetWriteDeadline(d)
}

func TestProcessClient(t *testing.T) {
	if os.Getenv("EASYTCP_TEST_CHILD") != "1" {
		return
	}
	roots := x509.NewCertPool()
	pem, err := os.ReadFile(os.Getenv("EASYTCP_TEST_CERT"))
	if err != nil || !roots.AppendCertsFromPEM(pem) {
		t.Fatal("test roots")
	}
	peer, err := (Client{Roots: roots}).connect(t.Context(), pipeTransport{os.Stdin, os.Stdout}, "localhost")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkProfile(peer.(*tls.Conn).ConnectionState()); err != nil {
		t.Fatal(err)
	}
	if _, err := peer.Write([]byte("client")); err != nil {
		t.Fatal(err)
	}
	p := make([]byte, 6)
	if _, err := io.ReadFull(peer, p); err != nil || string(p) != "server" {
		t.Fatal("invalid reply", err)
	}
}

func TestTwoProcesses(t *testing.T) {
	cert, key, _ := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	defer sc.free()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProcessClient$")
	cmd.Env = append(os.Environ(), "EASYTCP_TEST_CHILD=1", "EASYTCP_TEST_CERT="+cert)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		if cmd.ProcessState == nil {
			cmd.Wait()
		}
	}()
	server, err := sc.accept(pipeTransport{out.(*os.File), in.(*os.File)})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	p := make([]byte, 6)
	if _, err := io.ReadFull(server, p); err != nil || string(p) != "client" {
		t.Fatal("invalid request", err)
	}
	if _, err := server.Write([]byte("server")); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}
