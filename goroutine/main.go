package main

import (
	"fmt"
	// "time"
)

// func sayHello(worker string) {
// 	for i := 1; i <= 3; i++ {
// 		fmt.Printf("[%s] step %d\n", worker, i)
// 		time.Sleep(1000 * time.Millisecond)
// 	}
// }

// func printNumbers(name string){
// 	for i:=0 ; i<3 ;i++{
// 		fmt.Printf("the job: %s ste: %d \n", name, i)
// 		time.Sleep(150 * time.Millisecond)
// 	}
// }

// func computeSquare(n int, ch chan int) chan int {
//     ch <- n * n
//     return ch
// }

func generateNumbers(ch chan int) {
	for i := 1; i <= 4; i++ {
		ch <- i * 10
	}
	close(ch) 
}

func main() {

	// go sayHello("Worker-A")
	// go sayHello("Worker-B")


	// time.Sleep(5000 * time.Millisecond)
	// fmt.Println("main function is done")

	// go printNumbers("Task-1")
	// go printNumbers("Task-2")

	// time.Sleep(600 * time.Millisecond)
	// fmt.Println("main function is done")

	// ch := make(chan int, 1)

    // result := computeSquare(5, ch)

    // fmt.Println("The square is:", <-result)



	ch := make(chan int, 2) 

	go generateNumbers(ch)

	
	for num := range ch {
		fmt.Println("received:", num)
	}
	fmt.Println("channel closed and all values read")


	
}