package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func factorial(n int) uint64 {
	result := uint64(1)
	for i := 2; i <= n; i++ {
		result *= uint64(i)
	}
	return result
}

func main() {
	start := time.Now()
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		for n := 5; n <= 20; n += 5 {
			time.Sleep(300 * time.Millisecond)
			fmt.Println("Факториал: ", factorial(n))
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 4; i++ {
			time.Sleep(250 * time.Millisecond)
			fmt.Println(" случайное число: ", rand.Intn(1000))
		}
	}()

	go func() {
		defer wg.Done()
		sum := 0
		for n := 1; n <= 5; n++ {
			sum += n
			time.Sleep(350 * time.Millisecond)
			fmt.Println("сумма ряда n", sum)
		}
	}()

	wg.Wait()
	fmt.Println("Все функции завершены за ", time.Since(start).Round(time.Millisecond))
}
