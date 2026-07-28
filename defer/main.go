package main

import "fmt"

func Test() {
	defer func() {
		if r := recover(); r != nil{
			fmt.Println("recovered: ", r)
		}
	}()

	fmt.Println("1")

	panic("Error")

	fmt.Println("2")
}

func main() {
	fmt.Println("Start")

	Test()

	fmt.Println("End")
}