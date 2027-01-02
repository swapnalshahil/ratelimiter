package main

import (
	"fmt"
	"sync"
)

func printMessage(num int) {
	fmt.Printf("worker %d completed\n", num)
}

func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var counter int
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			counter++
		}()
	}
	wg.Wait()
	fmt.Println("counter: ", counter)
}
