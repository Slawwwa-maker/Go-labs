package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"os"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	read := func(p string) string { fmt.Print(p); s.Scan(); return s.Text() }
	mode := read("1 — шифрование, 2 — расшифрование: ")
	key, e := hex.DecodeString(read("Ключ (32, 48 или 64 hex-символа): "))
	if e != nil {
		log.Fatal(e)
	}
	b, e := aes.NewCipher(key)
	if e != nil {
		log.Fatal(e)
	}
	g, e := cipher.NewGCM(b)
	if e != nil {
		log.Fatal(e)
	}
	switch mode {
	case "1":
		p := read("Строка: ")
		n := make([]byte, g.NonceSize())
		if _, e = rand.Read(n); e != nil {
			log.Fatal(e)
		}
		fmt.Println(base64.StdEncoding.EncodeToString(g.Seal(n, n, []byte(p), nil)))
	case "2":
		v, e := base64.StdEncoding.DecodeString(read("Шифртекст Base64: "))
		if e != nil || len(v) < g.NonceSize() {
			log.Fatal("Некорректный шифртекст")
		}
		p, e := g.Open(nil, v[:g.NonceSize()], v[g.NonceSize():], nil)
		if e != nil {
			log.Fatal("Неверный ключ или поврежденные данные")
		}
		fmt.Println(string(p))
	default:
		log.Fatal("Неизвестный режим")
	}
}
