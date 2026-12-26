package easytcp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Exercise the same accept loop when the test runner disallows sockets.
type pipeListener struct {
	incoming chan net.Conn
	closed   chan struct{}
	once     sync.Once
}

func (p *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-p.incoming:
		return c, nil
	case <-p.closed:
		return nil, net.ErrClosed
	}
}
func (p *pipeListener) Addr() net.Addr { return &net.TCPAddr{} }
func (p *pipeListener) Close() error   { p.once.Do(func() { close(p.closed) }); return nil }
func (p *pipeListener) dial(t *testing.T) net.Conn {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	select {
	case p.incoming <- a:
	case <-time.After(time.Second):
		t.Fatal("accept stalled")
	}
	return b
}

func TestListener(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{MaxHandshakes: 2, MaxConnections: 2}).start(raw, sc)
	defer l.Close()
	stalled := raw.dial(t)
	peer, err := client.connect(t.Context(), raw.dial(t), "localhost")
	if err != nil {
		t.Fatal(err)
	}
	server, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetDeadline(time.Now().Add(3 * time.Second))
	peer.SetDeadline(time.Now().Add(3 * time.Second))
	exchange(t, server, peer)
	rejected := raw.dial(t)
	rejected.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := rejected.Read(make([]byte, 1)); err == nil || isTimeout(err) {
		t.Fatalf("capacity: %v", err)
	}
	wait := make(chan error, 1)
	go func() { _, err := l.Accept(); wait <- err }()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-wait; !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
	stalled.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := stalled.Read(make([]byte, 1)); err == nil || isTimeout(err) {
		t.Fatal("pending connection survived Close")
	}
	exchange(t, peer, server)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if !errors.Is(l.Shutdown(ctx), context.Canceled) {
		t.Fatal("expected cancellation")
	}
	if _, err := server.Write([]byte("x")); !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
}

func isTimeout(err error) bool { var e net.Error; return errors.As(err, &e) && e.Timeout() }

func tcpListener(t *testing.T) (*Listener, Client) {
	t.Helper()
	return loopbackListener(t, 10*time.Second)
}

func loopbackListener(t testing.TB, timeout time.Duration) (*Listener, Client) {
	t.Helper()
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	l, err := Listen("127.0.0.1:0", cert, key)
	if err != nil {
		if (errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES)) && os.Getenv("EASYTCP_REQUIRE_TCP") != "1" {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	timer := time.AfterFunc(timeout, func() { l.Close() })
	t.Cleanup(func() { timer.Stop(); l.Close() })
	return l, client
}

func TestTCP(t *testing.T) {
	l, client := tcpListener(t)
	peer, err := client.DialContext(t.Context(), l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	server, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	state := peer.(*tls.Conn).ConnectionState()
	if err := checkProfile(state); err != nil {
		t.Fatal(err)
	}
	t.Logf("client %s, %s, %s; server accepted only after matching profile", tls.VersionName(state.Version), state.CurveID, tls.CipherSuiteName(state.CipherSuite))
	server.SetDeadline(time.Now().Add(3 * time.Second))
	peer.SetDeadline(time.Now().Add(3 * time.Second))
	exchange(t, server, peer)
}

func TestCleanClose(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{}).start(raw, sc)
	defer l.Close()
	peer, err := client.connect(t.Context(), raw.dial(t), "localhost")
	if err != nil {
		t.Fatal(err)
	}
	server, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- server.Close() }()
	peer.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := peer.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("close: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := l.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestHandshakeCapacity(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{MaxHandshakes: 1, MaxConnections: 3, HandshakeTimeout: 150 * time.Millisecond}).start(raw, sc)
	defer l.Close()
	slow := raw.dial(t)
	slow.SetDeadline(time.Now().Add(time.Second))
	if _, err := slow.Write([]byte{22}); err != nil {
		t.Fatal(err)
	}
	rejected := raw.dial(t)
	rejected.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := rejected.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal("handshake limit", err)
	}
	if _, err := slow.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal("handshake deadline", err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		l.mu.Lock()
		pending := len(l.pending)
		l.mu.Unlock()
		if pending == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("capacity not released")
		}
		time.Sleep(time.Millisecond)
	}
	timer := time.AfterFunc(3*time.Second, func() { l.Close() })
	defer timer.Stop()
	c := raw.dial(t)
	peer, err := client.connect(t.Context(), c, "localhost")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	defer c.Close()
	time.Sleep(160 * time.Millisecond)
	peer.SetDeadline(time.Now().Add(time.Second))
	exchange(t, conn, peer)
}

func TestDialCancellation(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := (Client{}).connect(ctx, a, "localhost"); done <- err }()
	b.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := b.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("handshake did not stop")
	}
}

func TestTCPConcurrent(t *testing.T) {
	l, client := tcpListener(t)
	addr := l.Addr().String()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.DialContext(ctx, addr); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	const count = 4
	results := make(chan error, count)
	for i := range count {
		go func() {
			peer, err := client.DialContext(t.Context(), addr)
			if err != nil {
				results <- err
				return
			}
			defer peer.Close()
			peer.SetDeadline(time.Now().Add(5 * time.Second))
			if _, err := peer.Write([]byte{byte(i)}); err != nil {
				results <- err
				return
			}
			var p [1]byte
			_, err = io.ReadFull(peer, p[:])
			if err == nil && p[0] != byte(i) {
				err = errors.New("incorrect echo")
			}
			if err == nil {
				_, err = peer.Read(p[:])
				if err == io.EOF {
					err = nil
				} else if err == nil {
					err = errors.New("extra byte")
				}
			}
			results <- err
		}()
	}
	for range count {
		conn, err := l.Accept()
		if err != nil {
			t.Fatal(err)
		}
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		var p [1]byte
		if _, err := io.ReadFull(conn, p[:]); err != nil {
			t.Fatal(err)
		}
		conn.SetReadDeadline(time.Now().Add(-time.Second))
		if _, err := conn.Read(make([]byte, 1)); !isTimeout(err) {
			t.Fatal(err)
		}
		if _, err := conn.Write(p[:]); err != nil {
			t.Fatal(err)
		}
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for range count {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// A rejected peer must not interfere with the next message-mode connection.
func TestTCPMessages(t *testing.T) {
	l, client := tcpListener(t)
	addr := l.Addr().String()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	untrusted := Client{Roots: x509.NewCertPool()}
	bad, err := untrusted.DialContext(ctx, addr)
	var verify *tls.CertificateVerificationError
	if bad != nil {
		bad.Close()
		t.Fatal("untrusted certificate accepted")
	}
	if !errors.As(err, &verify) {
		t.Fatal(err)
	}
	cfg := MessageConfig{EnablePing: true, Timeout: 3 * time.Second}
	result := make(chan error, 1)
	go func() {
		c, err := client.DialMessages(ctx, addr, cfg)
		if err != nil {
			result <- err
			return
		}
		defer c.Close()
		if err = c.Ping(ctx); err == nil {
			err = c.Send([]byte("hello"))
		}
		if err == nil {
			var reply []byte
			reply, err = c.Receive()
			if err == nil && string(reply) != "world" {
				err = errors.New("wrong message reply")
			}
		}
		result <- err
	}()
	server, err := l.AcceptMessages(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	p, err := server.Receive()
	if err != nil || string(p) != "hello" {
		t.Fatal("message not received", err)
	}
	if err := server.Send([]byte("world")); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

// Hold an interrupted handshake just before its read returns. Shutdown must
// wait until the worker has actually relinquished the session.
type delayedRead struct {
	net.Conn
	started chan struct{}
	release chan struct{}
}

func (c *delayedRead) Read(p []byte) (int, error) {
	close(c.started)
	n, err := c.Conn.Read(p)
	<-c.release
	return n, err
}

func TestShutdownWaitsForHandshake(t *testing.T) {
	cert, key, _ := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{}).start(raw, sc)
	defer l.Close()
	a, b := net.Pipe()
	defer b.Close()
	c := &delayedRead{Conn: a, started: make(chan struct{}), release: make(chan struct{})}
	raw.incoming <- c
	<-c.started
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	err = l.Shutdown(ctx)
	close(c.release)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown with worker still running: %v", err)
	}
	retry, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	if err := l.Shutdown(retry); err != nil {
		t.Fatal(err)
	}
	if s := l.Stats(); s.Active != 0 || s.Pending != 0 {
		t.Fatal(s)
	}
}

// A completed TLS session still consumes capacity until Accept takes it.
func TestAcceptTimeoutReleasesCapacity(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{MaxConnections: 1, HandshakeTimeout: 300 * time.Millisecond}).start(raw, sc)
	defer l.Close()
	timer := time.AfterFunc(4*time.Second, func() { l.Close() })
	defer timer.Stop()
	dial := func() net.Conn {
		t.Helper()
		peer, err := client.connect(t.Context(), raw.dial(t), "localhost")
		if err != nil {
			t.Fatal(err)
		}
		return peer
	}
	peer := dial()
	// Leave the session waiting for Accept until its original deadline.
	if err := peer.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := peer.Read(make([]byte, 1)); err == nil || isTimeout(err) {
		t.Fatalf("undelivered session still open: %v", err)
	}
	until := time.Now().Add(time.Second)
	for l.Stats().Pending != 0 && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
	}
	if s := l.Stats(); s.Pending != 0 || s.Active != 0 || s.HandshakeErrors != 0 || s.AcceptTimeouts != 1 {
		t.Fatalf("after delivery timeout: %+v", s)
	}
	next := dial()
	server, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer next.(*tls.Conn).NetConn().Close()
	next.SetDeadline(time.Now().Add(time.Second))
	exchange(t, server, next)
	if s := l.Stats(); s.Active != 1 || s.AcceptTimeouts != 1 {
		t.Fatalf("after reuse: %+v", s)
	}
}
