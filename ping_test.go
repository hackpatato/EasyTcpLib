package easytcp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func controlPeer(t *testing.T) (*MessageConn, net.Conn) {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	b.SetDeadline(time.Now().Add(2 * time.Second))
	done := make(chan error, 1)
	go func() {
		if err := writeControl(b, enableFrame); err != nil {
			done <- err
			return
		}
		kind, _, err := readHeader(b, 32)
		if err == nil && kind != enableFrame {
			err = ErrMessage
		}
		done <- err
	}()
	m, err := (&MessageConn{conn: a, cfg: MessageConfig{EnablePing: true, Timeout: time.Second, MaxBytes: 32}}).startControls(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	return m, b
}

func TestPingTLS(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{}).start(raw, sc)
	defer l.Close()
	c := raw.dial(t)
	peer, err := client.connect(t.Context(), c, "localhost")
	if err != nil {
		t.Fatal(err)
	}
	cfg := MessageConfig{EnablePing: true, Timeout: 2 * time.Second, MaxBytes: 128}
	done := make(chan error, 1)
	var server *MessageConn
	go func() { var e error; server, e = l.AcceptMessages(cfg); done <- e }()
	m, err := (&MessageConn{conn: peer, cfg: cfg}).startControls(false)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer c.Close()
	if err := m.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := m.Ping(t.Context()); !errors.Is(err, ErrPingBusy) {
		t.Fatal(err)
	}
	if err := server.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := m.Send([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	p, err := server.Receive()
	if err != nil || string(p) != "hello" {
		t.Fatal(err, p)
	}
	if err := m.Send([]byte("unread")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	l.Shutdown(ctx)
	select {
	case <-server.ctrl.done:
	case <-time.After(time.Second):
		t.Fatal("reader leaked")
	}
	if stats := l.Stats(); stats.Active != 0 || stats.MessageBytes != 0 {
		t.Fatal(stats)
	}
}

func TestControlValidation(t *testing.T) {
	if err := new(MessageConn).Ping(t.Context()); !errors.Is(err, ErrPingDisabled) {
		t.Fatal(err)
	}
	for _, input := range [][]byte{{2, 0, 0, 0, 1}, {2, 255, 255, 255, 255}, {3, 0, 0, 0, 0}, {3, 0, 0, 0, 1}, {4, 0, 0, 0, 0}, {99, 0, 0, 0, 0}} {
		m, b := controlPeer(t)
		if _, err := b.Write(input); err != nil {
			t.Fatal(err)
		}
		if p, err := m.Receive(); p != nil || !errors.Is(err, ErrMessage) {
			t.Fatal(input, err)
		}
		if n, err := b.Read(make([]byte, 64)); n != 0 || err != io.EOF {
			t.Fatal("unexpected reply", n, err)
		}
	}
}

func TestControlBufferIsolation(t *testing.T) {
	first, b := controlPeer(t)
	scratch := make([]byte, 32)
	copy(scratch, "private test marker")
	sent := make(chan error, 1)
	go func() { sent <- first.Send(scratch) }()
	got := make([]byte, 5+len(scratch))
	if _, err := io.ReadFull(b, got); err != nil || !bytes.Equal(got[5:], scratch) {
		t.Fatal(err)
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	first.Close()
	second, peer := controlPeer(t)
	copy(scratch, []byte{2, 0, 0, 0, 0})
	if _, err := peer.Write(scratch[:5]); err != nil {
		t.Fatal(err)
	}
	var reply [5]byte
	if _, err := io.ReadFull(peer, reply[:]); err != nil || reply != [5]byte{3} {
		t.Fatal(reply, err)
	}
	scratch[4] = 1 // invalid PING payload length, same reused buffer
	if _, err := peer.Write(scratch[:5]); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Receive(); !errors.Is(err, ErrMessage) {
		t.Fatal(err)
	}
	if n, err := peer.Read(got); n != 0 || err != io.EOF {
		t.Fatal("extra bytes", n, err)
	}
}

func TestPingTimeout(t *testing.T) {
	m, b := controlPeer(t)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- m.Ping(ctx) }()
	if kind, _, err := readHeader(b, 32); err != nil || kind != pingFrame {
		t.Fatal(kind, err)
	}
	if err := m.Ping(t.Context()); !errors.Is(err, ErrPingBusy) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if n, err := b.Read(make([]byte, 1)); n != 0 || err != io.EOF {
		t.Fatal(n, err)
	}
}

func FuzzControl(f *testing.F) {
	for _, input := range [][]byte{{2}, {2, 0, 0, 0, 0}, {3, 0, 0, 0, 0}, {2, 0, 0, 0, 1}, {4, 0, 0, 0, 0}} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		kind, n, err := readHeader(bytes.NewReader(input), 32)
		if err != nil || kind == dataFrame {
			return
		}
		if kind < 2 || kind > 4 || n != 0 || !bytes.Equal(input[1:5], []byte{0, 0, 0, 0}) {
			t.Fatal("invalid control header")
		}
	})
}

func TestMixedTLSLoad(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{MaxConnections: 3, MaxHandshakes: 2}).start(raw, sc)
	defer l.Close()
	cfg := MessageConfig{EnablePing: true, Timeout: 500 * time.Millisecond, MaxBytes: 64}
	// The test peer uses the wire format directly to simulate stalled frames.
	pair := func() (*MessageConn, net.Conn) {
		c := raw.dial(t)
		peer, err := client.connect(t.Context(), c, "localhost")
		if err != nil {
			t.Fatal(err)
		}
		peer.SetDeadline(time.Now().Add(3 * time.Second))
		done := make(chan error, 1)
		go func() {
			if err := writeControl(peer, enableFrame); err != nil {
				done <- err
				return
			}
			kind, _, err := readHeader(peer, 64)
			if err == nil && kind != enableFrame {
				err = ErrMessage
			}
			done <- err
		}()
		m, err := l.AcceptMessages(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		return m, peer
	}
	slow, _ := pair()
	partial, writer := pair()
	flood, pinger := pair()
	if s := l.Stats(); s.Active != 3 || s.Pending != 0 {
		t.Fatal(s)
	}
	rejected := raw.dial(t)
	rejected.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := rejected.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- slow.Send(make([]byte, 64)) }()
	if _, err := writer.Write([]byte{1, 0, 0, 0, 64, 42}); err != nil {
		t.Fatal(err)
	}
	if err := writeControl(pinger, pingFrame); err != nil {
		t.Fatal(err)
	}
	if kind, _, err := readHeader(pinger, 64); err != nil || kind != pongFrame {
		t.Fatal(kind, err)
	}
	if err := writeControl(pinger, pingFrame); err != nil {
		t.Fatal(err)
	}
	if _, err := flood.Receive(); !errors.Is(err, ErrMessage) {
		t.Fatal(err)
	}
	if s := l.Stats(); s.MessageBytes > 128 || s.Active > 3 || s.Pending > 2 {
		t.Fatal(s)
	}
	if _, err := partial.Receive(); err == nil {
		t.Fatal("partial frame")
	}
	if err := <-result; err == nil {
		t.Fatal("write to stalled peer succeeded")
	}
	deadline := time.Now().Add(time.Second)
	for {
		s := l.Stats()
		if s.Active == 0 && s.MessageBytes == 0 && s.Pending == 0 && s.ProtocolErrors == 1 && s.Refused == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(s)
		}
		time.Sleep(time.Millisecond)
	}
	next, peer := pair()
	if _, err := peer.Write([]byte{1, 0, 0, 0, 1, 42}); err != nil {
		t.Fatal(err)
	}
	if p, err := next.Receive(); err != nil || !bytes.Equal(p, []byte{42}) {
		t.Fatal(p, err)
	}
	next.abort()
}

func TestControlNegotiationFailure(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	b.SetDeadline(time.Now().Add(time.Second))
	go func() { writeControl(b, pingFrame) }()
	m, err := (&MessageConn{conn: a, cfg: MessageConfig{EnablePing: true, Timeout: time.Second}}).startControls(true)
	if m != nil || !errors.Is(err, ErrMessage) {
		t.Fatal(err)
	}
	if n, err := b.Read(make([]byte, 5)); n != 0 || err != io.EOF {
		t.Fatal("unexpected response", n, err)
	}
}

func TestControlCancellation(t *testing.T) {
	m, b := controlPeer(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- m.Ping(ctx) }()
	if kind, _, err := readHeader(b, 32); err != nil || kind != pingFrame {
		t.Fatal(kind, err)
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := m.Receive(); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestTruncatedPing(t *testing.T) {
	m, b := controlPeer(t)
	if _, err := b.Write([]byte{2, 0, 0}); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if p, err := m.Receive(); p != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(p, err)
	}
}
