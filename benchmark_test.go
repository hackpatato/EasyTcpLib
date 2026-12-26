package eaystcp

import (
	"crypto/tls"
	"io"
	"net"
	"testing"
	"time"
)

func benchmarkSetup(b *testing.B) (*serverContext, Client) {
	cert, key, client := identity(b, time.Now().Add(time.Hour))
	sc, err := loadContext(cert, key)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(sc.free)
	return sc, client
}

func benchmarkPair(b *testing.B, sc *serverContext, client Client) (*stream, net.Conn) {
	a, c := net.Pipe()
	var server *stream
	ready := make(chan error, 1)
	go func() { var err error; server, err = sc.accept(a); ready <- err }()
	peer, err := client.connect(b.Context(), c, "localhost")
	e := <-ready
	if err != nil || e != nil {
		b.Fatal(err, e)
	}
	return server, peer
}

func BenchmarkHandshake(b *testing.B) {
	sc, client := benchmarkSetup(b)
	b.ReportAllocs()
	for b.Loop() {
		server, _ := benchmarkPair(b, sc, client)
		server.Close()
	}
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "connections/s")
}

func BenchmarkTransfer(b *testing.B) {
	sc, client := benchmarkSetup(b)
	server, peer := benchmarkPair(b, sc, client)
	benchmarkTransfer(b, server, peer)
}

func benchmarkTCPPair(b *testing.B, l *Listener, client Client) (net.Conn, net.Conn) {
	b.Helper()
	peer, err := client.DialContext(b.Context(), l.Addr().String())
	if err != nil {
		b.Fatal(err)
	}
	server, err := l.Accept()
	if err != nil {
		peer.Close()
		b.Fatal(err)
	}
	return server, peer
}

// Include TCP setup, TLS negotiation, Accept and closing both endpoints.
func BenchmarkTCPConnectClose(b *testing.B) {
	l, client := loopbackListener(b, time.Minute)
	b.ReportAllocs()
	for b.Loop() {
		server, peer := benchmarkTCPPair(b, l, client)
		peerErr := peer.Close()
		serverErr := server.Close()
		if peerErr != nil || serverErr != nil {
			b.Fatal(peerErr, serverErr)
		}
	}
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "connections/s")
}

// BenchmarkConnectionPhases times successive client-visible intervals on TCP.
// Server handshake work can overlap the dial and client handshake.
func BenchmarkConnectionPhases(b *testing.B) {
	l, client := loopbackListener(b, time.Minute)
	address := l.Addr().String()
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		b.Fatal(err)
	}
	var dial, handshake, accept, closeBoth time.Duration
	for b.Loop() {
		start := time.Now()
		raw, err := new(net.Dialer).DialContext(b.Context(), "tcp", address)
		if err != nil {
			b.Fatal(err)
		}
		connected := time.Now()
		peer, err := client.connect(b.Context(), raw, host)
		if err != nil {
			b.Fatal(err)
		}
		verified := time.Now()
		server, err := l.Accept()
		if err != nil {
			peer.Close()
			b.Fatal(err)
		}
		accepted := time.Now()
		peerErr := peer.Close()
		serverErr := server.Close()
		if peerErr != nil || serverErr != nil {
			b.Fatal(peerErr, serverErr)
		}
		closeBoth += time.Since(accepted)
		dial += connected.Sub(start)
		handshake += verified.Sub(connected)
		accept += accepted.Sub(verified)
	}
	b.ReportMetric(float64(dial)/float64(b.N), "dial-ns/op")
	b.ReportMetric(float64(handshake)/float64(b.N), "tls-ns/op")
	b.ReportMetric(float64(accept)/float64(b.N), "accept-ns/op")
	b.ReportMetric(float64(closeBoth)/float64(b.N), "close-ns/op")
}

func BenchmarkTCPTransfer(b *testing.B) {
	l, client := loopbackListener(b, time.Minute)
	server, peer := benchmarkTCPPair(b, l, client)
	benchmarkTransfer(b, server, peer)
}

func benchmarkTransfer(b *testing.B, server, peer net.Conn) {
	defer server.Close()
	defer peer.Close()
	deadline := time.Now().Add(time.Minute)
	if err := server.SetDeadline(deadline); err != nil {
		b.Fatal(err)
	}
	if err := peer.SetDeadline(deadline); err != nil {
		b.Fatal(err)
	}
	s := peer.(*tls.Conn).ConnectionState()
	b.Log(tls.VersionName(s.Version), s.CurveID, tls.CipherSuiteName(s.CipherSuite))
	p := make([]byte, 32<<10)
	type result struct {
		bytes int64
		err   error
	}
	done := make(chan result, 1)
	go func() {
		n, err := io.Copy(io.Discard, server)
		done <- result{n, err}
	}()
	b.SetBytes(int64(len(p)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := peer.Write(p); err != nil {
			b.Fatal(err)
		}
	}
	if err := peer.Close(); err != nil {
		b.Fatal(err)
	}
	got := <-done
	if got.err != nil {
		b.Fatal(got.err)
	}
	if want := int64(b.N) * int64(len(p)); got.bytes != want {
		b.Fatalf("received %d bytes, want %d", got.bytes, want)
	}
}
