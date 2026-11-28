package main

import "fmt"

func main(){
	ch := make(chan string)

	ch <- "world"
	my_data := <- ch
	
	fmt.Println(my_data)
	fmt.Printf("%T", my_data)
}
