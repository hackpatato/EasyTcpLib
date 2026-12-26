// Package demo shares the local certificate setup for the two tutorials.
package demo

import (
	"context"
	"crypto/x509"
	"errors"
	"os"
	"time"

	"github.com/hackpatato/EaysTcpLib"
)

// Dial trusts only the public certificate copied from the listening peer.
func Dial(address string, cfg eaystcp.MessageConfig) (*eaystcp.MessageConn, error) {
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
	return (eaystcp.Client{Roots: roots}).DialMessages(ctx, address, cfg)
}
