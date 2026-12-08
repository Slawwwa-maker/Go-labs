package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"time"
	"userapi/internal/tlsutil"
)

func main() {
	cfg, e := tlsutil.Config(false)
	if e != nil {
		log.Fatal(e)
	}
	s := bufio.NewScanner(os.Stdin)
	fmt.Print("Сообщение: ")
	if !s.Scan() {
		return
	}
	c, e := tls.Dial("tcp", "localhost:8443", cfg)
	if e != nil {
		log.Fatal(e)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(30 * time.Second))
	if _, e = fmt.Fprintln(c, s.Text()); e != nil {
		log.Fatal(e)
	}
	r, e := bufio.NewReader(c).ReadString('\n')
	if e != nil {
		log.Fatal(e)
	}
	fmt.Print(r)
}
