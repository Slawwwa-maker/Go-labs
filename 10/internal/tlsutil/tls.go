package tlsutil

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

func Config(server bool) (*tls.Config, error) {
	name := "client"
	if server {
		name = "server"
	}
	cert, e := tls.LoadX509KeyPair("certs/"+name+".pem", "certs/"+name+".key")
	if e != nil {
		return nil, e
	}
	b, e := os.ReadFile("certs/ca.pem")
	if e != nil {
		return nil, e
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(b) {
		return nil, fmt.Errorf("invalid CA")
	}
	c := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, RootCAs: pool, ServerName: "localhost"}
	if server {
		c.ClientCAs = pool
		c.ClientAuth = tls.RequireAndVerifyClientCert
	}
	return c, nil
}
