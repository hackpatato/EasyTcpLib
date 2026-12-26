package main

import (
	"context"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/hackpatato/EasyTcpLib"
)

func main() {
	cert, err := os.ReadFile("cert.pem")
	if err != nil {
		log.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(cert) {
		log.Fatal("invalid certificate")
	}
	client := easytcp.Client{Roots: roots}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := client.DialContext(ctx, "127.0.0.1:8443")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		log.Print(err)
		return
	}
	msg := []byte("Merhaba EasyTcp!")
	if _, err := conn.Write(msg); err != nil {
		log.Print(err)
		return
	}
	reply := make([]byte, len(msg))
	if _, err := io.ReadFull(conn, reply); err != nil {
		log.Print(err)
		return
	}
	fmt.Println(string(reply))
}
