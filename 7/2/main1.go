package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	conn, err := net.DialTimeout(
		"tcp",
		"127.0.0.1:8081",
		5*time.Second,
	)
	if err != nil {
		fmt.Println("Не удалось подключиться к серверу:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Подключение к TCP-серверу установлено.")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите сообщение: ")
	message, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Ошибка ввода:", err)
		return
	}

	message = strings.TrimSpace(message)

	_, err = fmt.Fprintln(conn, message)
	if err != nil {
		fmt.Println("Ошибка отправки:", err)
		return
	}

	conn.SetReadDeadline(time.Now().Add(10 * time.Second))

	response, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		fmt.Println("Не удалось получить ответ:", err)
		return
	}

	fmt.Println("Ответ сервера:", strings.TrimSpace(response))
	fmt.Println("Соединение завершено.")
}
