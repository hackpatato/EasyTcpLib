package easytcp

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/hackpatato/EasyTcpLib/internal/soakmem"
)

type soakPlan struct {
	load, rest time.Duration
	cycles     int
	batchSize  int // nonzero only for unpaced pipe diagnostics
}

func (p soakPlan) timeout() time.Duration {
	if p.batchSize > 0 {
		return 5 * time.Minute
	}
	return time.Duration(p.cycles)*(p.load+p.rest) + 30*time.Second
}

func newSoakPlan(load time.Duration, value string) (soakPlan, error) {
	p := soakPlan{load: load, cycles: 1}
	if value == "" {
		return p, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > 10 {
		return soakPlan{}, fmt.Errorf("EASYTCP_SOAK_CYCLES must be between 1 and 10")
	}
	p.cycles = n
	if n > 1 {
		p.rest = min(load/5, 10*time.Second)
	}
	// Leave headroom for the one-hour test certificate.
	if p.timeout() > 50*time.Minute {
		return soakPlan{}, fmt.Errorf("reduce cycle count or duration to fit within 50 minutes including timeout margin")
	}
	return p, nil
}

func TestSoakPlan(t *testing.T) {
	for _, tc := range []struct {
		value      string
		load, want time.Duration
	}{
		{"", time.Minute, 90 * time.Second},
		{"1", time.Minute, 90 * time.Second},
		{"3", 3 * time.Minute, 10 * time.Minute},
		{"3", 5 * time.Second, 48 * time.Second},
		{"0", time.Minute, 0},
		{"11", time.Minute, 0},
		{"abc", time.Minute, 0},
		{"2", 30 * time.Minute, 0},
	} {
		p, err := newSoakPlan(tc.load, tc.value)
		if (tc.want == 0) != (err != nil) || (err == nil && p.timeout() != tc.want) {
			t.Errorf("load=%s cycles=%q: plan=%+v error=%v", tc.load, tc.value, p, err)
		}
	}
}

// TestTCPSoak is opt-in and uses only a local, OS-assigned port.
func TestTCPSoak(t *testing.T) {
	value := os.Getenv("EASYTCP_SOAK")
	if value == "" {
		t.Skip("set EASYTCP_SOAK to a duration between 1s and 30m")
	}
	duration := soakDuration(t, value)
	plan, err := newSoakPlan(duration, os.Getenv("EASYTCP_SOAK_CYCLES"))
	if err != nil {
		t.Fatal(err)
	}
	l, client := loopbackListener(t, plan.timeout())
	runSoak(t, l, plan, func(ctx context.Context) (net.Conn, error) {
		return client.DialContext(ctx, l.Addr().String())
	})
}

func soakDuration(t *testing.T, value string) time.Duration {
	t.Helper()
	duration, err := time.ParseDuration(value)
	if err != nil || duration < time.Second || duration > 30*time.Minute {
		t.Fatal("soak duration must be between 1s and 30m")
	}
	return duration
}

// Exercise the same TLS, framing and resource checks without requiring sockets.
func TestPipeSoak(t *testing.T) {
	duration := 150 * time.Millisecond
	if value := os.Getenv("EASYTCP_PIPE_SOAK"); value != "" {
		duration = soakDuration(t, value)
	}
	plan, err := newSoakPlan(duration, os.Getenv("EASYTCP_SOAK_CYCLES"))
	if err != nil {
		t.Fatal(err)
	}
	runPipePlan(t, plan)
}

// Fixed session counts allow comparisons across separate allocator settings.
// This uses OS pipes only, without the TCP soak test's rate limiter.
func TestPipeAllocationBatches(t *testing.T) {
	if os.Getenv("EASYTCP_ALLOC_BATCHES") != "1" {
		t.Skip("set EASYTCP_ALLOC_BATCHES=1 for 10800 TLS sessions")
	}
	runPipePlan(t, soakPlan{batchSize: 1200, cycles: 9, rest: time.Second})
}

func runPipePlan(t *testing.T, plan soakPlan) {
	t.Helper()
	cert, key, client := identity(t, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		t.Fatal(err)
	}
	raw := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	l := (Server{}).start(raw, sc)
	defer l.Close()
	timer := time.AfterFunc(plan.timeout(), func() { l.Close() })
	defer timer.Stop()
	runSoak(t, l, plan, func(ctx context.Context) (net.Conn, error) {
		a, b := lifecyclePair(t)
		select {
		case raw.incoming <- a:
			return client.connect(ctx, b, "localhost")
		case <-ctx.Done():
			a.Close()
			b.Close()
			return nil, ctx.Err()
		}
	})
}

func sampleSoak(t *testing.T, l *Listener, phase string, cycle, sessions int) int {
	t.Helper()
	stat, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		t.Fatal(err)
	}
	var virtual, resident int64
	if _, err := fmt.Sscan(string(stat), &virtual, &resident); err != nil {
		t.Fatal(err)
	}
	fds, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	threads, err := os.ReadDir("/proc/self/task")
	if err != nil {
		t.Fatal(err)
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	used, mapped := soakmem.GlibcKiB()
	t.Logf("%s cycle=%d completed=%d rssKiB=%d heapKiB=%d goSysMinusReleasedKiB=%d glibcUsedKiB=%d glibcMappedKiB=%d fds=%d goroutines=%d threads=%d stats=%+v",
		phase, cycle, sessions, resident*int64(os.Getpagesize())/1024, mem.HeapAlloc/1024,
		(mem.Sys-mem.HeapReleased)/1024, used, mapped,
		len(fds), runtime.NumGoroutine(), len(threads), l.Stats())
	return len(fds)
}

func runSoak(t *testing.T, l *Listener, plan soakPlan, dial func(context.Context) (net.Conn, error)) {
	t.Helper()
	payload := bytes.Repeat([]byte("easy"), 8192)
	cfg := MessageConfig{MaxBytes: len(payload), Timeout: 5 * time.Second}
	session := func(sample bool, cycle, completed int) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		peer, err := dial(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer peer.(*tls.Conn).NetConn().Close()
		server, err := l.AcceptMessages(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		if sample {
			sampleSoak(t, l, "active", cycle, completed)
		}
		client := &MessageConn{conn: peer, cfg: cfg}
		done := make(chan error, 1)
		go func() {
			msg, err := server.Receive()
			if err == nil {
				err = server.Send(msg)
			}
			done <- err
		}()
		if err := client.Send(payload); err != nil {
			t.Fatal(err)
		}
		reply, err := client.Receive()
		if err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(reply, payload) {
			t.Fatal("incorrect echo")
		}
	}
	t.Logf("load=%s rest=%s cycles=%d batchSize=%d gomaxprocs=%d openssl=%s", plan.load, plan.rest, plan.cycles, plan.batchSize, runtime.GOMAXPROCS(0), OpenSSLVersion())
	session(false, 0, 0)
	runtime.GC()
	baseline := sampleSoak(t, l, "baseline", 0, 0)
	n := 0
	var ticker *time.Ticker
	if plan.batchSize == 0 {
		ticker = time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()
	}
	for cycle := 1; cycle <= plan.cycles; cycle++ {
		if ticker != nil {
			ticker.Reset(50 * time.Millisecond)
		}
		start := time.Now()
		next := start
		for {
			sample := plan.batchSize == 0 && !time.Now().Before(next)
			session(sample, cycle, n)
			n++
			if s := l.Stats(); s != (Stats{}) {
				t.Fatalf("after session %d: %+v", n, s)
			}
			if plan.batchSize > 0 {
				if n == cycle*plan.batchSize {
					break
				}
				continue
			}
			if sample {
				next = time.Now().Add(min(plan.load/10, 30*time.Second))
			}
			if time.Since(start) >= plan.load {
				break
			}
			<-ticker.C
		}
		if plan.rest > 0 {
			sampleSoak(t, l, "loadEnd", cycle, n)
			time.Sleep(plan.rest)
		}
		runtime.GC()
		after := sampleSoak(t, l, "idle", cycle, n)
		if after > baseline+2 {
			t.Fatalf("cycle %d: open descriptors grew from %d to %d", cycle, baseline, after)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := l.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	sampleSoak(t, l, "shutdown", plan.cycles, n)
}
