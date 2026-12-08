package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	nums := make(chan int)      
	toParity := make(chan int)  
	parity := make(chan string) 

	go func() {
		defer close(nums)
		defer close(toParity)
		for i := 0; i < 6; i++ {
			time.Sleep(time.Duration(100+rand.Intn(300)) * time.Millisecond)
			n := rand.Intn(100)
			nums <- n
			toParity <- n
		}
	}()

	go func() {
		defer close(parity)
		for n := range toParity {
			time.Sleep(time.Duration(50+rand.Intn(200)) * time.Millisecond)
			if n%2 == 0 {
				parity <- fmt.Sprintf("%d — чётное", n)
			} else {
				parity <- fmt.Sprintf("%d — нечётное", n)
			}
		}
	}()

	
	numsCh, parityCh := (<-chan int)(nums), (<-chan string)(parity)
	timeout := time.After(5 * time.Second)

	for numsCh != nil || parityCh != nil {
		select {
		case n, ok := <-numsCh:
			if !ok {
				fmt.Println("канал чисел закрыт")
				numsCh = nil 
				continue
			}
			fmt.Printf("[nums]   сгенерировано: %d\n", n)
		case msg, ok := <-parityCh:
			if !ok {
				fmt.Println("канал сообщений закрыт")
				parityCh = nil
				continue
			}
			fmt.Printf("[parity] %s\n", msg)
		case <-timeout:
			fmt.Println("таймаут select")
			return
		}
	}
	fmt.Println("select завершён: оба канала закрыты")
}
