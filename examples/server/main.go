package main

import (
	"io"
	"log"
	"net"
	"time"

	"github.com/hackpatato/EaysTcpLib"
)

func main() {
	l, err := eaystcp.Listen("127.0.0.1:8443", "cert.pem", "key.pem")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Print(err)
			return
		}
		go echo(conn)
	}
}

func echo(conn net.Conn) {
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return
	}
	// A peer disconnect ends only its own echo session.
	_, _ = io.Copy(conn, conn)
}
