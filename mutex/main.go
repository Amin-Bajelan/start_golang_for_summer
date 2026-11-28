package main

import (
	"fmt"
	"sync"
)

var counter int

func do_job(wg *sync.WaitGroup, mu *sync.Mutex) {
	defer wg.Done()
	mu.Lock()
	for i := 0; i < 1000; i++ {
		
		counter++
		
	}
	mu.Unlock()
}

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go do_job(&wg)
	}

	wg.Wait()

	fmt.Println("Final Counter:", counter)
}