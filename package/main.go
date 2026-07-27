package main

import (
	"fmt"

	"package/calculator"
)

func main() {

	value1 := calculator.Add(10, 5)
	value2 := calculator.Multiply(10, 5)

	fmt.Println("Add:", value1)
	fmt.Println("Multiply:", value2)

}