package main

import (
	"bufio"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"os"
	"strings"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	read := func(p string) string { fmt.Print(p); s.Scan(); return s.Text() }
	alg := read("MD5 / SHA-256 / SHA-512: ")
	data := []byte(read("Строка: "))
	var h string
	switch strings.ToUpper(alg) {
	case "MD5":
		h = fmt.Sprintf("%x", md5.Sum(data))
	case "SHA-256":
		h = fmt.Sprintf("%x", sha256.Sum256(data))
	case "SHA-512":
		h = fmt.Sprintf("%x", sha512.Sum512(data))
	default:
		fmt.Println("Неизвестный алгоритм")
		return
	}
	expected := read("Хэш для проверки (Enter — только вычислить): ")
	fmt.Println("Хэш:", h)
	if expected != "" {
		fmt.Println("Совпадает:", strings.EqualFold(strings.TrimSpace(expected), h))
	}
}
