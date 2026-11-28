package main

import (
	"fmt"
	"sync"
	"time"
)

func processItem(item string, wg *sync.WaitGroup){
	defer wg.Done()

	fmt.Printf("Processing: %s\n", item)
	fmt.Printf("Done: %s\n", item)
}


func main(){

	var wg sync.WaitGroup

	wg.Add(1)

	processItem("Item-1", &wg)

	time.Sleep(1000 * time.Millisecond)

	wg.Wait()
}