package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log"
	"math/big"
	"net"
	"os"
	"time"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func save(name, typ string, b []byte) {
	check(os.WriteFile("certs/"+name, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: b}), 0600))
}
func main() {
	check(os.MkdirAll("certs", 0700))
	now := time.Now()
	caKey, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(e)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Lab CA"}, NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(1, 0, 0), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, e := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	check(e)
	save("ca.pem", "CERTIFICATE", der)
	for i, name := range []string{"server", "client"} {
		k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		check(e)
		t := &x509.Certificate{SerialNumber: big.NewInt(int64(i + 2)), Subject: pkix.Name{CommonName: name}, NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(0, 1, 0), KeyUsage: x509.KeyUsageDigitalSignature}
		if name == "server" {
			t.DNSNames = []string{"localhost"}
			t.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
			t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
		} else {
			t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
		}
		d, e := x509.CreateCertificate(rand.Reader, t, ca, &k.PublicKey, caKey)
		check(e)
		save(name+".pem", "CERTIFICATE", d)
		p, e := x509.MarshalPKCS8PrivateKey(k)
		check(e)
		save(name+".key", "PRIVATE KEY", p)
	}
}
