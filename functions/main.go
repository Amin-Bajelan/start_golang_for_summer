package main

import (
	"fmt"
)

func calculate(num_1 int, num_2 int) (int, int, int, float64) {
	summation := num_1 + num_2
	subtract := num_1 - num_2
	multiple := num_1 * num_2
	divide := float64(num_1) / float64(num_2)

	return summation, subtract, multiple, divide
}

func summation(a int, b int)(sum int, subtract int){
	sum = a + b 
	subtract = a-b
	return
}

func main(){
	num_1 := 7
	num_2 := 10
	
	summation, subtract, multiple, divide := calculate(num_1, num_2)

	fmt.Printf("summation: %d subtract: %d multiple: %d divide: %g",summation,subtract,multiple,divide)
	sum, subtract := summation(num_1,num_2)

}