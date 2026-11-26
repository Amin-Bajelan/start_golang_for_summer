package main

import (
	"fmt"
)

func my_function(my_number *int){
	*my_number += 1
}

func main(){
	// var a = 7
	// var my_pointer *int = &a
	// fmt.Println(my_pointer)
	// fmt.Println(*my_pointer)
	// a = 17
	// fmt.Println(my_pointer)
	// fmt.Println(*my_pointer)

	// type Person struct{
	// 	Name string
	// 	Age int
	// }

	// p1 := Person{Name: "amin", Age: 23 }

	// var my_pointer_1 *Person

	// my_pointer_1 = &p1
	// fmt.Println(*my_pointer_1)
	// fmt.Println(my_pointer_1)

	score := 50

	fmt.Println("score before function call: ", score)

	my_function(&score)

	fmt.Println("score after function call: ", score)


}