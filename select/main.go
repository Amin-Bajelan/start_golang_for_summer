package main

import (
	"time"
	"fmt"
)

func server_1(ch1 chan string){
	time.Sleep(3 * time.Second)
	ch1 <- "message from server 1"
}

func server_2(ch2 chan string){
	time.Sleep(6 * time.Second)
	ch2 <- "message from server 2"
}	

func main(){
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)
	
	go server_1(ch1)
	go server_2(ch2)
	time.Sleep(4 * time.Second)
	select{
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		default:
			fmt.Println("no message received")	
	}
}
