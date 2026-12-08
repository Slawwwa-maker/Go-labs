package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type CalcResponse struct {
	Value float64
	Err   error
}

type CalcRequest struct {
	Op    string
	A, B  float64
	Reply chan CalcResponse
}

func compute(op string, a, b float64) CalcResponse {
	switch op {
	case "+":
		return CalcResponse{Value: a + b}
	case "-":
		return CalcResponse{Value: a - b}
	case "*":
		return CalcResponse{Value: a * b}
	case "/":
		if b == 0 {
			return CalcResponse{Err: errors.New("деление на ноль")}
		}
		return CalcResponse{Value: a / b}
	default:
		return CalcResponse{Err: fmt.Errorf("неизвестная операция %q", op)}
	}
}

func calcServer(requests <-chan CalcRequest) {
	var wg sync.WaitGroup
	for req := range requests {
		wg.Add(1)
		go func(r CalcRequest) {
			defer wg.Done()
			time.Sleep(time.Duration(50+rand.Intn(150)) * time.Millisecond)
			r.Reply <- compute(r.Op, r.A, r.B)
		}(req)
	}
	wg.Wait()
}

func main() {
	requests := make(chan CalcRequest)
	serverDone := make(chan struct{})

	go func() {
		calcServer(requests)
		close(serverDone)
	}()

	tasks := []struct {
		op   string
		a, b float64
	}{
		{"+", 10, 5}, {"-", 10, 5}, {"*", 10, 5}, {"/", 10, 5},
		{"/", 7, 0}, {"%", 3, 4}, {"*", 2.5, 4}, {"+", 0.1, 0.2},
	}

	var clients sync.WaitGroup
	for i, t := range tasks {
		clients.Add(1)
		go func(id int, op string, a, b float64) {
			defer clients.Done()
			reply := make(chan CalcResponse, 1)
			requests <- CalcRequest{Op: op, A: a, B: b, Reply: reply}
			resp := <-reply
			if resp.Err != nil {
				fmt.Printf("клиент %d: %g %s %g  ошибка: %v\n", id, a, op, b, resp.Err)
			} else {
				fmt.Printf("клиент %d: %g %s %g = %g\n", id, a, op, b, resp.Value)
			}
		}(i+1, t.op, t.a, t.b)
	}

	clients.Wait()
	close(requests)
	<-serverDone
	fmt.Println("сервер калькулятора остановлен")
}
