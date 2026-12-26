package eaystcp

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

const (
	dataFrame    byte = 1
	pingFrame    byte = 2
	pongFrame    byte = 3
	enableFrame  byte = 4
	pingInterval      = time.Second
)

var (
	ErrPingDisabled = errors.New("eaystcp: ping disabled")
	ErrPingBusy     = errors.New("eaystcp: ping pending or rate limited")
)

type controls struct {
	inbox          chan []byte
	done           chan struct{}
	once           sync.Once
	mu             sync.Mutex
	err            error
	pending        chan struct{}
	writingPing    bool
	sent, received time.Time
}

// startControls runs before handing the connection to the caller. Only the
// optional mode exchanges a fixed capability header inside TLS.
func (m *MessageConn) startControls(server bool) (*MessageConn, error) {
	if !m.cfg.EnablePing {
		return m, nil
	}
	deadline := time.Now().Add(m.cfg.Timeout)
	if err := m.conn.SetDeadline(deadline); err != nil {
		m.abort()
		return nil, err
	}
	read := func() error {
		kind, _, err := readHeader(m.conn, m.cfg.MaxBytes)
		if err != nil {
			return err
		}
		if kind != enableFrame {
			return ErrMessage
		}
		return nil
	}
	write := func() error { return writeControl(m.conn, enableFrame) }
	first, second := write, read
	if server {
		first, second = read, write
	}
	for _, op := range []func() error{first, second} {
		if err := op(); err != nil {
			m.fail(err)
			return nil, err
		}
	}
	if err := m.conn.SetDeadline(time.Time{}); err != nil {
		m.abort()
		return nil, err
	}
	m.ctrl = &controls{inbox: make(chan []byte), done: make(chan struct{})}
	go m.readLoop()
	return m, nil
}

func writeControl(w io.Writer, kind byte) error {
	b := [5]byte{kind}
	n, err := w.Write(b[:])
	if err == nil && n != len(b) {
		return io.ErrShortWrite
	}
	return err
}

func (m *MessageConn) control(kind byte) error {
	m.send.Lock()
	defer m.send.Unlock()
	return m.writeControlLocked(kind)
}

func (m *MessageConn) writeControlLocked(kind byte) error {
	if err := m.conn.SetWriteDeadline(time.Now().Add(m.cfg.Timeout)); err != nil {
		return err
	}
	return writeControl(m.conn, kind)
}

func (c *controls) finish(err error) {
	c.once.Do(func() { c.err = err; close(c.done) })
}

func (m *MessageConn) fail(err error) {
	if errors.Is(err, ErrMessage) {
		if c, ok := m.conn.(*tracked); ok {
			c.l.protocolErrors.Add(1)
		}
	}
	if m.ctrl != nil {
		m.ctrl.finish(err)
	}
	m.abort()
}

// Ping waits for one fixed PONG. Cancellation after starting closes the
// connection so a late reply cannot satisfy another probe.
func (m *MessageConn) Ping(ctx context.Context) error {
	c := m.ctrl
	if c == nil {
		return ErrPingDisabled
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-c.done:
		return c.err
	default:
	}
	c.mu.Lock()
	if c.writingPing || c.pending != nil || time.Since(c.sent) < pingInterval {
		c.mu.Unlock()
		return ErrPingBusy
	}
	c.writingPing = true
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, m.cfg.Timeout)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { m.fail(ctx.Err()) })
	defer stop()
	// A PONG received while queued behind a data write is unsolicited.
	m.send.Lock()
	c.mu.Lock()
	reply := make(chan struct{})
	c.pending = reply
	c.sent = time.Now()
	c.writingPing = false
	c.mu.Unlock()
	err := m.writeControlLocked(pingFrame)
	m.send.Unlock()
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		m.fail(err)
		return err
	}
	select {
	case <-reply:
		return nil
	case <-c.done:
		return c.err
	case <-ctx.Done():
		m.fail(ctx.Err())
		return ctx.Err()
	}
}

func (m *MessageConn) handleControl(kind byte) error {
	c := m.ctrl
	switch kind {
	case pingFrame:
		if time.Since(c.received) < pingInterval {
			return ErrMessage
		}
		c.received = time.Now()
		return m.control(pongFrame)
	case pongFrame:
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.pending == nil {
			return ErrMessage
		}
		close(c.pending)
		c.pending = nil
		return nil
	default:
		return ErrMessage
	}
}

// Exactly one reader owns framing in ping mode. Backpressure retains at most
// one complete payload and keeps it charged against the listener budget.
func (m *MessageConn) readLoop() {
	for {
		err := m.readNext()
		if err != nil {
			select {
			case <-m.ctrl.done:
				return
			default:
			}
			m.fail(err)
			return
		}
	}
}

func (m *MessageConn) readNext() error {
	if err := m.conn.SetReadDeadline(time.Now().Add(m.cfg.Timeout)); err != nil {
		return err
	}
	kind, n, err := readHeader(m.conn, m.cfg.MaxBytes)
	if err != nil {
		return err
	}
	if kind != dataFrame {
		return m.handleControl(kind)
	}
	if !m.reserve(n) {
		return ErrCapacity
	}
	defer m.release(n)
	p, err := readBody(m.conn, n)
	if err != nil {
		return err
	}
	var closed <-chan struct{}
	if c, ok := m.conn.(*tracked); ok {
		closed = c.closed
	}
	timer := time.NewTimer(m.cfg.Timeout)
	defer timer.Stop()
	select {
	case m.ctrl.inbox <- p:
		return nil
	case <-m.ctrl.done:
		return net.ErrClosed
	case <-closed:
		return net.ErrClosed
	case <-timer.C:
		return context.DeadlineExceeded
	}
}
