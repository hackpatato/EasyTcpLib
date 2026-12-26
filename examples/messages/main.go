// Run once with -server and once without, from the demo directory.
package main

import (
	"context"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hackpatato/EasyTcpLib"
)

const address = "127.0.0.1:8443"

func main() {
	server := flag.Bool("server", false, "echo one message")
	flag.Parse()
	cfg := easytcp.MessageConfig{
		EnablePing: true,
		MaxBytes:   4096,
		Timeout:    10 * time.Second,
	}
	var err error
	if *server {
		err = serve(cfg)
	} else {
		err = call(cfg)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func serve(cfg easytcp.MessageConfig) error {
	l, err := easytcp.Listen(address, "cert.pem", "key.pem")
	if err != nil {
		return err
	}
	defer l.Close()
	c, err := l.AcceptMessages(cfg)
	if err != nil {
		return err
	}
	defer c.Close()
	msg, err := c.Receive()
	if err != nil {
		return err
	}
	return c.Send(msg)
}

func call(cfg easytcp.MessageConfig) error {
	pem, err := os.ReadFile("cert.pem")
	if err != nil {
		return err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return fmt.Errorf("invalid certificate")
	}
	client := easytcp.Client{Roots: roots}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := client.DialMessages(ctx, address, cfg)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Ping(ctx); err != nil {
		return err
	}
	if err := c.Send([]byte("Merhaba EasyTcp!")); err != nil {
		return err
	}
	reply, err := c.Receive()
	if err != nil {
		return err
	}
	fmt.Println(string(reply))
	return nil
}
