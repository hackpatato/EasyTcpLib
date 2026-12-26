package easytcp

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"
)

func TestFrames(t *testing.T) {
	m := MessageConn{cfg: MessageConfig{MaxBytes: 4}}
	data := []byte{1, 0, 0, 0, 4, 1, 2, 3, 4, 1, 0, 0, 0, 0, 2, 0, 0, 0, 0}
	for _, r := range []io.Reader{bytes.NewReader(data), iotest.OneByteReader(bytes.NewReader(data))} {
		p, err := m.readFrame(r)
		if err != nil || !bytes.Equal(p, []byte{1, 2, 3, 4}) {
			t.Fatal(p, err)
		}
		if p, err = m.readFrame(r); err != nil || len(p) != 0 {
			t.Fatal(p, err)
		}
		if p, err = m.readFrame(r); !errors.Is(err, ErrMessage) || p != nil {
			t.Fatal(p, err)
		}
	}
	for _, in := range [][]byte{nil, {1, 0}, {1, 0, 0, 0, 3, 1}, {1, 0, 0, 0, 5}, {1, 255, 255, 255, 255}} {
		if p, err := m.readFrame(bytes.NewReader(in)); err == nil || p != nil {
			t.Fatal(p, err)
		}
	}
}

func FuzzFrame(f *testing.F) {
	for _, in := range [][]byte{nil, {1}, {1, 0, 0, 0, 0}, {1, 0, 0, 0, 1, 42}, {2, 0, 0, 0, 1}, {1, 255, 255, 255, 255}} {
		f.Add(in)
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		m := MessageConn{cfg: MessageConfig{MaxBytes: 1024}}
		r := bytes.NewReader(in)
		p, err := m.readFrame(r)
		if err != nil {
			if p != nil {
				t.Fatal("partial payload")
			}
			return
		}
		if len(p) > 1024 || in[0] != 1 || len(in)-r.Len() != 5+len(p) || !bytes.Equal(p, in[5:5+len(p)]) {
			t.Fatal("frame bounds")
		}
	})
}

type shortWriter struct{ net.Conn }

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestMessageLimits(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	defer a.Close()
	var budget atomic.Int64
	m := MessageConn{conn: a, cfg: MessageConfig{MaxBytes: 4, Timeout: 30 * time.Millisecond}, budget: &budget}
	if err := m.Send([]byte("12345")); !errors.Is(err, ErrMessage) {
		t.Fatal(err)
	}
	budget.Store(64 << 20)
	if err := m.Send([]byte("1")); !errors.Is(err, ErrCapacity) {
		t.Fatal(err)
	}
	budget.Store(0)
	m.conn = shortWriter{a}
	if err := m.Send([]byte("1234")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if budget.Load() != 0 || m.queued.Load() != 0 {
		t.Fatal("leaked bytes")
	}
	if _, err := b.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal(err)
	}
}

func TestMessageTimeout(t *testing.T) {
	for _, read := range []bool{true, false} {
		a, b := net.Pipe()
		m := MessageConn{conn: a, cfg: MessageConfig{MaxBytes: 4, Timeout: 30 * time.Millisecond}, budget: new(atomic.Int64)}
		var err error
		if read {
			go func() { b.Write([]byte{1, 0, 0, 0, 4, 1}) }()
			_, err = m.Receive()
		} else {
			err = m.Send([]byte("1234"))
		}
		b.Close()
		if !errors.Is(err, os.ErrDeadlineExceeded) || m.budget.Load() != 0 {
			t.Fatal(err, m.budget.Load())
		}
	}
}

func TestMessagesTLS(t *testing.T) {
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
	cfg := MessageConfig{MaxBytes: 1024, Timeout: time.Second}
	server, err := l.AcceptMessages(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer c.Close()
	receiver := MessageConn{conn: peer, cfg: cfg}
	done := make(chan error, 16)
	for i := range 16 {
		go func() { done <- server.Send(bytes.Repeat([]byte{byte(i)}, 64)) }()
	}
	seen := map[byte]bool{}
	for range 16 {
		p, err := receiver.Receive()
		if err != nil || len(p) != 64 || seen[p[0]] || !bytes.Equal(p, bytes.Repeat(p[:1], 64)) {
			t.Fatal("message", err)
		}
		seen[p[0]] = true
	}
	for range 16 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if l.messageBytes.Load() != 0 {
		t.Fatal("budget leak")
	}
}

func TestMixedMessageLoad(t *testing.T) {
	var budget atomic.Int64
	cfg := MessageConfig{MaxBytes: 64, Timeout: 100 * time.Millisecond}
	done := make(chan error, 3)
	for i := range 3 {
		a, b := net.Pipe()
		defer b.Close()
		m := &MessageConn{conn: a, cfg: cfg, budget: &budget}
		go func() {
			if i == 0 {
				done <- m.Send(make([]byte, 64))
				return
			}
			_, err := m.Receive()
			done <- err
		}()
		if i == 1 {
			go func() { b.Write([]byte{1, 0, 0, 0, 64, 1}) }()
		}
		if i == 2 {
			go func() { b.Write([]byte{2, 0, 0, 0, 0}) }()
		}
	}
	var invalid, timeouts int
	for range 3 {
		select {
		case err := <-done:
			if errors.Is(err, ErrMessage) {
				invalid++
			}
			if errors.Is(err, os.ErrDeadlineExceeded) {
				timeouts++
			}
		case <-time.After(time.Second):
			t.Fatal("stalled frame")
		}
	}
	if invalid != 1 || timeouts != 2 || budget.Load() != 0 {
		t.Fatal(invalid, timeouts, budget.Load())
	}
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	next := MessageConn{conn: a, cfg: cfg, budget: &budget}
	go func() { b.Write([]byte{1, 0, 0, 0, 1, 42}) }()
	if p, err := next.Receive(); err != nil || !bytes.Equal(p, []byte{42}) {
		t.Fatal(p, err)
	}
}
