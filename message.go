package eaystcp

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrMessage  = errors.New("eaystcp: invalid message")
	ErrCapacity = errors.New("eaystcp: message budget exhausted")
)

// MessageConfig applies independently to each direction of a message stream.
type MessageConfig struct {
	EnablePing bool          // both endpoints must opt in
	MaxBytes   int           // default 1 MiB, maximum 16 MiB
	Timeout    time.Duration // total per frame, default 30 seconds
}

func (cfg *MessageConfig) defaults() error {
	if cfg.MaxBytes < 0 || cfg.MaxBytes > 16<<20 || cfg.Timeout < 0 {
		return ErrMessage
	}
	if cfg.MaxBytes == 0 {
		cfg.MaxBytes = 1 << 20
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	return nil
}

// MessageConn owns its TLS stream. One sender and one receiver may progress concurrently.
type MessageConn struct {
	conn       net.Conn
	ctrl       *controls
	cfg        MessageConfig
	send, recv sync.Mutex
	budget     *atomic.Int64
	queued     atomic.Int64
}

// AcceptMessages accepts one verified connection in message mode.
func (l *Listener) AcceptMessages(cfg MessageConfig) (*MessageConn, error) {
	if err := cfg.defaults(); err != nil {
		return nil, err
	}
	c, err := l.Accept()
	if err != nil {
		return nil, err
	}
	return (&MessageConn{conn: c, cfg: cfg, budget: &l.messageBytes}).startControls(true)
}

// DialMessages connects in message mode. Both endpoints must use this mode.
func (c Client) DialMessages(ctx context.Context, address string, cfg MessageConfig) (*MessageConn, error) {
	if err := cfg.defaults(); err != nil {
		return nil, err
	}
	conn, err := c.DialContext(ctx, address)
	if err != nil {
		return nil, err
	}
	m := &MessageConn{conn: conn, cfg: cfg}
	if !cfg.EnablePing {
		return m, nil
	}
	stop := context.AfterFunc(ctx, m.abort)
	result, err := m.startControls(false)
	if !stop() {
		m.abort()
		return nil, ctx.Err()
	}
	return result, err
}

func (m *MessageConn) Close() error {
	if m.ctrl != nil {
		m.ctrl.finish(net.ErrClosed)
	}
	return m.conn.Close()
}

// An incomplete frame cannot be resumed. Do not wait for a close alert
// on a transport that may already have exceeded its write deadline.
func (m *MessageConn) abort() {
	switch c := m.conn.(type) {
	case *tracked:
		c.close(false)
	case *tls.Conn:
		c.NetConn().Close()
	default:
		c.Close()
	}
}

func (m *MessageConn) reserve(n int) bool {
	if m.budget == nil {
		return true
	}
	return take(m.budget, int64(n), 64<<20)
}

func take(budget *atomic.Int64, n, limit int64) bool {
	for {
		used := budget.Load()
		if n > limit-used {
			return false
		}
		if budget.CompareAndSwap(used, used+n) {
			return true
		}
	}
}
func (m *MessageConn) release(n int) {
	if m.budget != nil {
		m.budget.Add(-int64(n))
	}
}

// Send writes a complete frame. Oversized messages are rejected before writing.
func (m *MessageConn) Send(p []byte) error {
	if len(p) > m.cfg.MaxBytes {
		return ErrMessage
	}
	// Count callers waiting for the writer as well as the current frame.
	cost := int64(len(p) + 5)
	if !take(&m.queued, cost, 2*int64(m.cfg.MaxBytes+5)) {
		return ErrCapacity
	}
	defer m.queued.Add(-cost)
	if !m.reserve(len(p)) {
		return ErrCapacity
	}
	defer m.release(len(p))
	m.send.Lock()
	defer m.send.Unlock()
	if err := m.conn.SetWriteDeadline(time.Now().Add(m.cfg.Timeout)); err != nil {
		return err
	}
	var header [5]byte
	header[0] = dataFrame
	binary.BigEndian.PutUint32(header[1:], uint32(len(p)))
	for _, part := range [][]byte{header[:], p} {
		if len(part) == 0 {
			continue
		}
		n, err := m.conn.Write(part)
		if err == nil && n != len(part) {
			err = io.ErrShortWrite
		}
		if err != nil {
			m.fail(err)
			return err
		}
	}
	return nil
}

// Receive returns a complete payload or closes the stream on a framing failure.
func (m *MessageConn) Receive() ([]byte, error) {
	if c := m.ctrl; c != nil {
		select {
		case p := <-c.inbox:
			return p, nil
		case <-c.done:
			return nil, c.err
		}
	}
	m.recv.Lock()
	defer m.recv.Unlock()
	if err := m.conn.SetReadDeadline(time.Now().Add(m.cfg.Timeout)); err != nil {
		return nil, err
	}
	p, err := m.readFrame(m.conn)
	if err != nil {
		m.fail(err)
	}
	return p, err
}

func readHeader(r io.Reader, maxBytes int) (byte, int, error) {
	var h [5]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return 0, 0, err
	}
	n := binary.BigEndian.Uint32(h[1:])
	switch h[0] {
	case dataFrame:
		if n > uint32(maxBytes) {
			return 0, 0, ErrMessage
		}
	case pingFrame, pongFrame, enableFrame:
		if n != 0 {
			return 0, 0, ErrMessage
		}
	default:
		return 0, 0, ErrMessage
	}
	return h[0], int(n), nil
}

func (m *MessageConn) readFrame(r io.Reader) ([]byte, error) {
	kind, n, err := readHeader(r, m.cfg.MaxBytes)
	if err != nil {
		return nil, err
	}
	if kind != dataFrame {
		return nil, ErrMessage
	}
	if !m.reserve(n) {
		return nil, ErrCapacity
	}
	defer m.release(n)
	return readBody(r, n)
}

func readBody(r io.Reader, n int) ([]byte, error) {
	p := make([]byte, n)
	if _, err := io.ReadFull(r, p); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return p, nil
}
