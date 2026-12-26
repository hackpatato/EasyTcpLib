package eaystcp

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Server limits include connections waiting for Accept. Zero selects defaults.
type Server struct {
	MaxConnections   int           // default 256, including pending handshakes
	MaxHandshakes    int           // default 16
	HandshakeTimeout time.Duration // default 10 seconds
}

// Listen loads a PEM certificate chain and key and starts a TCP listener.
func Listen(address, certFile, keyFile string) (*Listener, error) {
	return (Server{}).Listen(address, certFile, keyFile)
}

func (s Server) Listen(address, certFile, keyFile string) (*Listener, error) {
	if s.MaxConnections < 0 || s.MaxHandshakes < 0 || s.HandshakeTimeout < 0 {
		return nil, errors.New("eaystcp: invalid server limits")
	}
	ctx, err := loadContext(certFile, keyFile)
	if err != nil {
		return nil, err
	}
	raw, err := net.Listen("tcp", address)
	if err != nil {
		ctx.free()
		return nil, err
	}
	return s.start(raw, ctx), nil
}

func (s Server) start(raw net.Listener, ctx *serverContext) *Listener {
	if s.MaxConnections == 0 {
		s.MaxConnections = 256
	}
	if s.MaxHandshakes == 0 {
		s.MaxHandshakes = 16
	}
	if s.HandshakeTimeout == 0 {
		s.HandshakeTimeout = handshakeTimeout
	}
	l := &Listener{
		raw:     raw,
		ready:   make(chan *stream),
		done:    make(chan struct{}),
		drained: make(chan struct{}),
		pending: make(map[net.Conn]bool),
		active:  make(map[*tracked]bool),
	}
	go l.serve(ctx, s)
	return l
}

// Listener hands off only verified TLS sessions.
type Listener struct {
	raw             net.Listener
	ready           chan *stream
	done            chan struct{}
	mu              sync.Mutex
	stopped         error
	pending         map[net.Conn]bool
	active          map[*tracked]bool
	drained         chan struct{}
	workersDone     bool
	messageBytes    atomic.Int64
	refused         atomic.Uint64
	handshakeErrors atomic.Uint64
	acceptTimeouts  atomic.Uint64
	protocolErrors  atomic.Uint64
}

var _ net.Listener = (*Listener)(nil)

func (l *Listener) Addr() net.Addr { return l.raw.Addr() }

func (l *Listener) serve(ctx *serverContext, s Server) {
	var workers sync.WaitGroup
	defer func() {
		workers.Wait()
		ctx.free()
		l.mu.Lock()
		l.workersDone = true
		l.checkDrained()
		l.mu.Unlock()
	}()
	for {
		raw, err := l.raw.Accept()
		if err != nil {
			l.stop(err)
			return
		}
		l.mu.Lock()
		if l.stopped != nil || len(l.pending) >= s.MaxHandshakes || len(l.active)+len(l.pending) >= s.MaxConnections {
			l.refused.Add(1)
			l.mu.Unlock()
			raw.Close()
			continue
		}
		l.pending[raw] = true
		l.mu.Unlock()
		workers.Add(1)
		go func() {
			defer workers.Done()
			delivered := false
			defer func() {
				if !delivered {
					l.mu.Lock()
					delete(l.pending, raw)
					l.mu.Unlock()
				}
			}()
			deadline := time.Now().Add(s.HandshakeTimeout)
			if raw.SetDeadline(deadline) != nil {
				raw.Close()
				return
			}
			c, err := ctx.accept(raw)
			if err != nil {
				l.handshakeErrors.Add(1)
				return
			}
			if raw.SetDeadline(time.Time{}) != nil {
				c.Close()
				return
			}
			timer := time.NewTimer(time.Until(deadline))
			defer timer.Stop()
			select {
			case l.ready <- c:
				delivered = true
				return
			case <-timer.C:
				l.acceptTimeouts.Add(1)
			case <-l.done:
			}
			c.Close()
		}()
	}
}

func (l *Listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ready:
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.pending, c.Conn)
		if l.stopped != nil {
			c.Close()
			l.checkDrained()
			return nil, l.stopped
		}
		t := &tracked{stream: c, l: l, closed: make(chan struct{})}
		c.onClose = t.release
		l.active[t] = true
		return t, nil
	case <-l.done:
		l.mu.Lock()
		defer l.mu.Unlock()
		return nil, l.stopped
	}
}

type tracked struct {
	*stream
	l      *Listener
	closed chan struct{}
}

func (t *tracked) Close() error {
	return t.close(true)
}

func (t *tracked) close(graceful bool) error {
	if graceful && t.writeMu.TryLock() {
		defer t.writeMu.Unlock()
		t.notifyClose()
	}
	return t.stream.Close()
}

// release runs once for both caller-initiated and internal transport closes.
func (t *tracked) release() {
	close(t.closed)
	t.l.mu.Lock()
	delete(t.l.active, t)
	t.l.checkDrained()
	t.l.mu.Unlock()
}

// Called under mu on worker exit and every subsequent removal. Once workers
// finish, no more sessions can be delivered or added to either map.
func (l *Listener) checkDrained() {
	if l.workersDone && len(l.pending) == 0 && len(l.active) == 0 {
		close(l.drained)
	}
}

func (l *Listener) stop(reason error) error {
	l.mu.Lock()
	if l.stopped != nil {
		l.mu.Unlock()
		return net.ErrClosed
	}
	l.stopped = reason
	close(l.done)
	for raw := range l.pending {
		raw.Close()
	}
	l.mu.Unlock()
	return l.raw.Close()
}

// Close stops acceptance and preserves connections already returned by Accept.
func (l *Listener) Close() error { return l.stop(net.ErrClosed) }

// Shutdown waits for handshake workers and accepted connections. If ctx
// expires it forces remaining connections closed and returns ctx.Err().
// A later call may wait for cleanup to finish.
func (l *Listener) Shutdown(ctx context.Context) error {
	l.Close()
	select {
	case <-l.drained:
		return nil
	case <-ctx.Done():
		l.mu.Lock()
		var remaining []*tracked
		for t := range l.active {
			remaining = append(remaining, t)
		}
		l.mu.Unlock()
		for _, t := range remaining {
			t.close(false)
		}
		return ctx.Err()
	}
}

// Stats contains current resource usage and cumulative failure counts.
// It never includes connection addresses, payloads or peer-supplied labels.
type Stats struct {
	Active, Pending                          int
	MessageBytes                             int64
	Refused, HandshakeErrors, ProtocolErrors uint64
	AcceptTimeouts                           uint64 // TLS completed, but Accept did not take the session in time
}

func (l *Listener) Stats() Stats {
	l.mu.Lock()
	defer l.mu.Unlock()
	return Stats{
		Active:          len(l.active),
		Pending:         len(l.pending),
		MessageBytes:    l.messageBytes.Load(),
		Refused:         l.refused.Load(),
		HandshakeErrors: l.handshakeErrors.Load(),
		ProtocolErrors:  l.protocolErrors.Load(),
		AcceptTimeouts:  l.acceptTimeouts.Load(),
	}
}
