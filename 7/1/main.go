package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func handleClient(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()

	log.Printf("Подключен клиент: %s", conn.RemoteAddr())

	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')

		if len(message) > 0 {
			message = message[:len(message)-1]
			message = string([]rune(message))

			if len(message) > 0 && message[len(message)-1] == '\r' {
				message = message[:len(message)-1]
			}

			log.Printf("Сообщение от %s: %s",
				conn.RemoteAddr(), message)

			_, writeErr := fmt.Fprintf(
				conn,
				"Сервер получил сообщение: %s\n",
				message,
			)
			if writeErr != nil {
				log.Printf("Ошибка отправки: %v", writeErr)
				return
			}
		}

		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("Ошибка чтения: %v", err)
			}
			break
		}
	}

	log.Printf("Клиент отключен: %s", conn.RemoteAddr())
}

func main() {
	const address = ":8081"

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal("Не удалось запустить сервер:", err)
	}

	log.Printf("TCP-сервер запущен на порту 8081")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	var wg sync.WaitGroup
	var mu sync.Mutex
	connections := make(map[net.Conn]struct{})

	go func() {
		<-ctx.Done()

		log.Println("Остановка сервера...")

		listener.Close()

		mu.Lock()
		for conn := range connections {
			conn.Close()
		}
		mu.Unlock()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			if errors.Is(err, net.ErrClosed) {
				break
			}
			log.Println("Ошибка принятия подключения:", err)
			continue
		}

		mu.Lock()
		connections[conn] = struct{}{}
		mu.Unlock()

		wg.Add(1)

		go func(c net.Conn) {
			defer func() {
				mu.Lock()
				delete(connections, c)
				mu.Unlock()
			}()

			handleClient(c, &wg)
		}(conn)
	}

	wg.Wait()
	log.Println("Все подключения закрыты. Сервер остановлен.")
}
