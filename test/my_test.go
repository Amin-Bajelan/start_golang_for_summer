package main

import "fmt"

func sayHello() {
    fmt.Println("Hello from goroutine!")
}

func my_test() {
    go sayHello()
    fmt.Println("Hello from main!")
}

