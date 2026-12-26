package easytcp

import (
	"context"
	"errors"
	"net"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestOpenSSLVersion(t *testing.T) {
	version := OpenSSLVersion()
	if version == "" {
		t.Fatal("missing OpenSSL runtime version")
	}
	t.Log(version)
}

// Exercise real descriptor allocation on Linux, where the test samples
// /proc/self/fd. Other platforms use the portable in-memory transport.
func lifecyclePair(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	if runtime.GOOS != "linux" {
		return net.Pipe()
	}
	ar, bw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	br, aw, err := os.Pipe()
	if err != nil {
		ar.Close()
		bw.Close()
		t.Fatal(err)
	}
	return pipeTransport{ar, aw}, pipeTransport{br, bw}
}

func TestConnectionLifecycle(t *testing.T) {
	checkLifecycle(t, 10, 4, 15*time.Second)
}

func TestExtendedLifecycle(t *testing.T) {
	if os.Getenv("EASYTCP_EXTENDED") != "1" {
		t.Skip("set EASYTCP_EXTENDED=1 for 1000 connections and cancellations")
	}
	if runtime.MemProfileRate != 1 {
		t.Fatal("extended lifecycle tracking requires -memprofilerate=1")
	}
	checkLifecycle(t, 100, 10, 4*time.Minute)
}

func checkLifecycle(t *testing.T, batchSize, samples int, timeout time.Duration) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{MaxConnections: 2}).start(raw, sc)
	defer l.Close()
	timer := time.AfterFunc(timeout, func() { l.Close() })
	defer timer.Stop()
	cycles := func() {
		for range batchSize {
			a, b := lifecyclePair(t)
			select {
			case raw.incoming <- a:
			case <-l.done:
				t.Fatal("listener stopped")
			}
			peer, err := client.connect(t.Context(), b, "localhost")
			if err != nil {
				t.Fatal(err)
			}
			cfg := MessageConfig{EnablePing: true, Timeout: time.Second, MaxBytes: 32}
			done := make(chan error, 1)
			go func() {
				m, err := (&MessageConn{conn: peer, cfg: cfg}).startControls(false)
				if err == nil {
					err = m.Ping(t.Context())
				}
				done <- err
			}()
			server, err := l.AcceptMessages(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			b.Close()
			if _, err := server.Receive(); err == nil {
				t.Fatal("unexpected data")
			}
			server.Close()
			a, b = lifecyclePair(t)
			ctx, cancel := context.WithCancel(t.Context())
			go func(raw net.Conn) { _, err := client.connect(ctx, raw, "localhost"); done <- err }(a)
			b.SetDeadline(time.Now().Add(time.Second))
			if _, err := b.Read(make([]byte, 1)); err != nil {
				cancel()
				t.Fatal(err)
			}
			cancel()
			if err := <-done; !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			b.Close()
		}
	}
	sample := func() (int, int, int64) {
		var timers int64 = -1
		if runtime.MemProfileRate == 1 {
			// A heap profile can lag by two GC cycles. Sample only after
			// the test's one-second control and cancellation deadlines.
			time.Sleep(1100 * time.Millisecond)
			for range 3 {
				runtime.GC()
			}
			timers = liveTimers(t)
		} else {
			runtime.GC()
		}
		fds, err := os.ReadDir("/proc/self/fd")
		count := -1
		if err == nil {
			count = len(fds)
		} else if runtime.GOOS == "linux" {
			t.Fatal(err)
		}
		if s := l.Stats(); s.Active != 0 || s.Pending != 0 || s.MessageBytes != 0 {
			t.Fatal(s)
		}
		return runtime.NumGoroutine(), count, timers
	}
	cycles()
	g0, f0, t0 := sample()
	t.Logf("baseline goroutines=%d, descriptors=%d, timer objects=%d (-1 means unavailable)", g0, f0, t0)
	for range samples - 1 {
		cycles()
		g, f, n := sample()
		t.Logf("goroutines=%d, descriptors=%d, timer objects=%d", g, f, n)
		if g > g0+3 || f > f0+2 || n > t0+3 {
			t.Fatal("resource growth", g0, f0, t0, g, f, n)
		}
	}
	if err := l.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// Count retained Go timer allocations with full sampling enabled. Include
// stopped timers that are still reachable, not only active deadlines.
func liveTimers(t *testing.T) int64 {
	t.Helper()
	n, _ := runtime.MemProfile(nil, true)
	records := make([]runtime.MemProfileRecord, n+128)
	n, ok := runtime.MemProfile(records, true)
	if !ok {
		t.Fatal("heap profile grew while collecting timers")
	}
	var live int64
	found := false
	for i := range records[:n] {
		r := &records[i]
		frames := runtime.CallersFrames(r.Stack())
		for {
			frame, more := frames.Next()
			if frame.Function == "time.newTimer" || frame.Function == "runtime.newTimer" {
				found = true
				live += r.InUseObjects()
				break
			}
			if !more {
				break
			}
		}
	}
	if !found {
		t.Fatal("timer allocations not visible in heap profile")
	}
	return live
}

// A failed TLS stream closes its own transport, even if the application has
// not yet called Close. The listener must immediately release that slot.
func TestTerminalErrorReleasesSlot(t *testing.T) {
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{MaxConnections: 1}).start(raw, sc)
	defer l.Close()
	timer := time.AfterFunc(5*time.Second, func() { l.Close() })
	defer timer.Stop()
	for _, op := range []string{"read", "write"} {
		transport := raw.dial(t)
		if _, err := client.connect(t.Context(), transport, "localhost"); err != nil {
			t.Fatal(err)
		}
		c, err := l.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.SetReadDeadline(time.Now().Add(-time.Second))
		if _, err := c.Read(make([]byte, 1)); !isTimeout(err) || l.Stats().Active != 1 {
			t.Fatalf("recoverable timeout: %v, %+v", err, l.Stats())
		}
		c.SetReadDeadline(time.Time{})
		transport.Close()
		if op == "read" {
			_, err = c.Read(make([]byte, 1))
		} else {
			_, err = c.Write([]byte("sample"))
		}
		if err == nil || l.Stats().Active != 0 {
			t.Fatalf("%s: %v, %+v", op, err, l.Stats())
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := l.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}
