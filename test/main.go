package main

import (
    "fmt"
    "time"
)

func main() {
    ch := make(chan string)

    go func() {
        <-time.After(3 * time.Second)
        ch <- "Data received"
    }()

    select {
    case msg := <-ch:
        fmt.Println("its ok", msg)

    case <-time.After(2 * time.Second):
        fmt.Println("Timeout!")
    }
}