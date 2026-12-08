package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func read(p string) []byte     { b, e := os.ReadFile(p); check(e); return b }
func write(p string, b []byte) { check(os.WriteFile(p, b, 0600)) }
func main() {
	if len(os.Args) < 2 {
		log.Fatal("gen | sign | verify")
	}
	switch os.Args[1] {
	case "gen":
		k, e := rsa.GenerateKey(rand.Reader, 2048)
		check(e)
		write("private.pem", pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
		write("public.pem", pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&k.PublicKey)}))
	case "sign":
		b, _ := pem.Decode(read("private.pem"))
		if b == nil {
			log.Fatal("PEM")
		}
		k, e := x509.ParsePKCS1PrivateKey(b.Bytes)
		check(e)
		h := sha256.Sum256(read("message.txt"))
		sig, e := rsa.SignPSS(rand.Reader, k, crypto.SHA256, h[:], nil)
		check(e)
		write("signature.bin", sig)
	case "verify":
		b, _ := pem.Decode(read("public.pem"))
		if b == nil {
			log.Fatal("PEM")
		}
		k, e := x509.ParsePKCS1PublicKey(b.Bytes)
		check(e)
		h := sha256.Sum256(read("message.txt"))
		e = rsa.VerifyPSS(k, crypto.SHA256, h[:], read("signature.bin"), nil)
		if e != nil {
			log.Fatal("Подпись неверна")
		}
		fmt.Println("Подпись верна")
	default:
		log.Fatal("Неизвестная команда")
	}
}
