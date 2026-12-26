// Direct, two-peer terminal chat. Only the listening peer needs key.pem.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/hackpatato/EaysTcpLib"
	"github.com/hackpatato/EaysTcpLib/examples/internal/demo"
)

const maxLine = 4096

func main() {
	listen := flag.Bool("listen", false, "accept one peer instead of dialing")
	addr := flag.String("addr", "127.0.0.1:8444", "address to listen on or dial")
	flag.Parse()
	c, err := connect(*addr, *listen)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected / Bağlandı · /quit")
	// Either direction can finish first, even while stdin is blocked.
	done := make(chan error, 2)
	go func() { done <- sendLines(os.Stdin, c.Send) }()
	go func() { done <- receiveLines(os.Stdout, c.Receive) }()
	err = <-done
	c.Close()
	if err != nil {
		log.Fatal(err)
	}
}

func connect(address string, listen bool) (*eaystcp.MessageConn, error) {
	cfg := eaystcp.MessageConfig{MaxBytes: maxLine, Timeout: 5 * time.Minute}
	if !listen {
		return demo.Dial(address, cfg)
	}
	l, err := eaystcp.Listen(address, "cert.pem", "key.pem")
	if err != nil {
		return nil, err
	}
	defer l.Close() // The accepted connection stays open.
	fmt.Println("Listening / Dinleniyor", l.Addr())
	return l.AcceptMessages(cfg)
}

func sendLines(r io.Reader, send func([]byte) error) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case line == "/quit":
			return send(nil)
		case line == "":
			continue
		case len(line) > maxLine:
			fmt.Fprintln(os.Stderr, "Line too long / Satır çok uzun")
			continue
		}
		if err := send([]byte(line)); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return send(nil) // An empty data message signals the end of this chat.
}

func receiveLines(w io.Writer, receive func() ([]byte, error)) error {
	for {
		msg, err := receive()
		if err != nil {
			return err
		}
		if len(msg) == 0 {
			return nil
		}
		// Quote control characters before displaying remote input.
		if _, err := fmt.Fprintf(w, "← %q\n", msg); err != nil {
			return err
		}
	}
}
