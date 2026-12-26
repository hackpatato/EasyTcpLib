// Package demo shares the local certificate setup for the two tutorials.
package demo

import (
	"context"
	"crypto/x509"
	"errors"
	"os"
	"time"

	"github.com/hackpatato/EasyTcpLib"
)

// Dial trusts only the public certificate copied from the listening peer.
func Dial(address string, cfg easytcp.MessageConfig) (*easytcp.MessageConn, error) {
	pem, err := os.ReadFile("cert.pem")
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, errors.New("invalid cert.pem")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return (easytcp.Client{Roots: roots}).DialMessages(ctx, address, cfg)
}
