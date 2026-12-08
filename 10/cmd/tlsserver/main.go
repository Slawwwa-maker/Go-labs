package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"log"
	"time"
	"userapi/internal/tlsutil"
)

func main() {
	cfg, e := tlsutil.Config(true)
	if e != nil {
		log.Fatal(e)
	}
	l, e := tls.Listen("tcp", "127.0.0.1:8443", cfg)
	if e != nil {
		log.Fatal(e)
	}
	defer l.Close()
	log.Println("TLS :8443")
	for {
		c, e := l.Accept()
		if e != nil {
			log.Fatal(e)
		}
		go func(c *tls.Conn) {
			defer c.Close()
			c.SetDeadline(time.Now().Add(30 * time.Second))
			if e := c.Handshake(); e != nil {
				log.Println(e)
				return
			}
			s := bufio.NewScanner(c)
			if s.Scan() {
				log.Println(s.Text())
				fmt.Fprintln(c, "Сообщение получено")
			}
		}(c.(*tls.Conn))
	}
}
