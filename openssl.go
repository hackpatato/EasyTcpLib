package easytcp

/*
#cgo pkg-config: openssl
#include <openssl/ssl.h>
#include <openssl/err.h>
#include <stdlib.h>
#include <string.h>

static int no_password(char *buf, int size, int rw, void *u) { return 0; }

static SSL_CTX *server_ctx(const char *cert, const char *key) {
    SSL_CTX *ctx = SSL_CTX_new(TLS_server_method());
    if (!ctx) return NULL;
    SSL_CTX_set_default_passwd_cb(ctx, no_password);
    SSL_CTX_set_session_cache_mode(ctx, SSL_SESS_CACHE_OFF);
    if (!SSL_CTX_set_min_proto_version(ctx, TLS1_3_VERSION) ||
        !SSL_CTX_set_max_proto_version(ctx, TLS1_3_VERSION) ||
        !SSL_CTX_set1_groups_list(ctx, "SecP384r1MLKEM1024") ||
        !SSL_CTX_set_ciphersuites(ctx, "TLS_AES_256_GCM_SHA384") ||
        !SSL_CTX_set_num_tickets(ctx, 0) ||
        !SSL_CTX_use_certificate_chain_file(ctx, cert) ||
        !SSL_CTX_use_PrivateKey_file(ctx, key, SSL_FILETYPE_PEM) ||
        !SSL_CTX_check_private_key(ctx)) {
        SSL_CTX_free(ctx);
        return NULL;
    }
    return ctx;
}

static SSL *session(SSL_CTX *ctx) {
    SSL *s = SSL_new(ctx);
    if (!s) return NULL;
    BIO *in = BIO_new(BIO_s_mem()), *out = BIO_new(BIO_s_mem());
    if (!in || !out) {
        BIO_free(in); BIO_free(out); SSL_free(s);
        return NULL;
    }
    SSL_set_bio(s, in, out);
    SSL_set_accept_state(s);
    return s;
}

// SSL_get_error must run on the same OS thread as the operation.
static int step(SSL *s, void *buf, int len) {
    ERR_clear_error();
    int n = buf ? SSL_read(s, buf, len) : SSL_do_handshake(s);
    if (n > 0) return n;
    switch (SSL_get_error(s, n)) {
        case SSL_ERROR_WANT_READ: return 0;
        case SSL_ERROR_ZERO_RETURN: return -1;
        default: return -2;
    }
}

static int profile_ok(SSL *s) {
    const char *group = SSL_get0_group_name(s);
    return SSL_version(s) == TLS1_3_VERSION && group &&
        strcmp(group, "SecP384r1MLKEM1024") == 0 &&
        SSL_CIPHER_get_protocol_id(SSL_get_current_cipher(s)) == 0x1302;
}
*/
import "C"

import (
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"time"
	"unsafe"
)

var errTLS = errors.New("easytcp: TLS operation failed")

type serverContext struct{ ptr *C.SSL_CTX }

func loadContext(cert, key string) (*serverContext, error) {
	if strings.ContainsRune(cert, 0) || strings.ContainsRune(key, 0) {
		return nil, errors.New("easytcp: invalid file name")
	}
	a, b := C.CString(cert), C.CString(key)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(b))
	p := C.server_ctx(a, b)
	if p == nil {
		return nil, errors.New("easytcp: cannot configure TLS profile or load certificate/key")
	}
	return &serverContext{p}, nil
}
func (s *serverContext) free() { C.SSL_CTX_free(s.ptr) }

// All accesses to ssl are serialized. Never hold mu across network I/O.
type stream struct {
	net.Conn
	readMu, writeMu, mu sync.Mutex
	ssl                 *C.SSL
	pendingErr          error
	onClose             func()
	input               [16384]byte
}

func (s *serverContext) accept(raw net.Conn) (*stream, error) {
	c := &stream{Conn: raw, ssl: C.session(s.ptr)}
	if c.ssl == nil {
		raw.Close()
		return nil, errTLS
	}
	if _, err := c.receive(nil); err != nil {
		c.Close()
		return nil, err
	}
	if C.profile_ok(c.ssl) != 1 {
		c.Close()
		return nil, ErrProfile
	}
	return c, nil
}

func (c *stream) Close() error {
	c.mu.Lock()
	if c.ssl == nil {
		c.mu.Unlock()
		return net.ErrClosed
	}
	C.SSL_free(c.ssl)
	c.ssl = nil
	release := c.onClose
	c.onClose = nil
	c.mu.Unlock()

	err := c.Conn.Close()
	if release != nil {
		release()
	}
	return err
}

// drain copies pending ciphertext while the session is locked.
func (c *stream) drain() ([]byte, error) {
	b := C.SSL_get_wbio(c.ssl)
	n := int(C.BIO_ctrl_pending(b))
	if n == 0 {
		return nil, nil
	}
	out := make([]byte, n)
	if int(C.BIO_read(b, unsafe.Pointer(&out[0]), C.int(n))) != n {
		return nil, errTLS
	}
	return out, nil
}

func (c *stream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	c.readMu.Lock()
	defer c.readMu.Unlock()
	return c.receive(p)
}

// A nil buffer drives the handshake before the connection is published.
func (c *stream) receive(p []byte) (int, error) {
	var dst unsafe.Pointer
	if p != nil {
		dst = unsafe.Pointer(&p[0])
	}
	for {
		c.mu.Lock()
		if c.ssl == nil {
			c.mu.Unlock()
			return 0, net.ErrClosed
		}
		n := int(C.step(c.ssl, dst, C.int(min(len(p), 16384))))
		var out []byte
		var err error
		if p == nil && n >= 0 {
			out, err = c.drain()
		}
		c.mu.Unlock()
		if err != nil {
			return 0, err
		}
		if len(out) > 0 {
			if _, err = c.Conn.Write(out); err != nil {
				return 0, err
			}
		}
		switch {
		case n > 0:
			return n, nil
		case n == -1:
			return 0, io.EOF
		case n < 0:
			c.Close()
			return 0, errTLS
		}
		if c.pendingErr != nil {
			err = c.pendingErr
			c.pendingErr = nil
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			if e, ok := err.(net.Error); !ok || !e.Timeout() {
				c.Close()
			}
			return 0, err
		}
		// Pass a slice to cgo so its pointer check does not copy the 16 KiB array.
		input := c.input[:]
		count, e := c.Conn.Read(input)
		c.pendingErr = e
		if count > 0 {
			c.mu.Lock()
			if c.ssl == nil {
				c.mu.Unlock()
				return 0, net.ErrClosed
			}
			fed := C.BIO_write(C.SSL_get_rbio(c.ssl), unsafe.Pointer(&input[0]), C.int(count))
			c.mu.Unlock()
			if int(fed) != count {
				c.Close()
				return 0, errTLS
			}
		}
	}
}

func (c *stream) Write(p []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	total := 0
	for len(p) > 0 {
		c.mu.Lock()
		if c.ssl == nil {
			c.mu.Unlock()
			return total, net.ErrClosed
		}
		n := int(C.SSL_write(c.ssl, unsafe.Pointer(&p[0]), C.int(min(len(p), 16384))))
		out, err := c.drain()
		c.mu.Unlock()
		if err != nil || n <= 0 {
			c.Close()
			return total, errTLS
		}
		if _, err = c.Conn.Write(out); err != nil {
			c.Close()
			return total, err
		}
		total += n
		p = p[n:]
	}
	return total, nil
}

// notifyClose attempts a bounded TLS close_notify when no write is in flight.
// An active writer must instead be interrupted by closing the transport.
func (c *stream) notifyClose() {

	c.mu.Lock()
	if c.ssl == nil || C.SSL_shutdown(c.ssl) < 0 {
		c.mu.Unlock()
		return
	}
	out, err := c.drain()
	c.mu.Unlock()
	if err == nil && len(out) > 0 && c.Conn.SetWriteDeadline(time.Now().Add(250*time.Millisecond)) == nil {
		_, _ = c.Conn.Write(out)
	}
}

// OpenSSLVersion returns the runtime library version used by the server.
func OpenSSLVersion() string {
	return C.GoString(C.OpenSSL_version(C.OPENSSL_VERSION))
}
