package main

import (
	"fmt"
	"sync"
)

func runCounter(useMutex bool, goroutines, iterations int) int {
	var (
		counter int
		mu      sync.Mutex
		wg      sync.WaitGroup
	)
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				if useMutex {
					mu.Lock()
				}
				counter++
				if useMutex {
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return counter
}

func main() {
	const goroutines, iterations = 100, 10_000
	expected := goroutines * iterations

	without := runCounter(false, goroutines, iterations)
	fmt.Printf("БЕЗ мьютекса: %d (ожидалось %d, потеряно %d)\n",
		without, expected, expected-without)

	with := runCounter(true, goroutines, iterations)
	fmt.Printf("С мьютексом:  %d (ожидалось %d)\n", with, expected)

}
