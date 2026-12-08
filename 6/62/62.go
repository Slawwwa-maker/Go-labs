package main

import "fmt"

func main() {
	ch := make(chan int)
	done := make(chan struct{})

	go func() {
		a, b := 0, 1
		for i := 0; i < 10; i++ {
			ch <- a
			a, b = b, a+b
		}
		close(ch)
	}()

	go func() {
		for v := range ch {
			fmt.Printf("получено: %d\n", v)
		}
		close(done)
	}()

	<-done

	v, ok := <-ch
	fmt.Printf("чтение из закрытого канала: значение=%d, ok=%v\n", v, ok)

}
