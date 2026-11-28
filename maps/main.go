package main

import "fmt"

func main(){

	// var first_map := make(map[string]int)

	// second_map := map[string]int{
	// 	"first": 1,
	// 	"second": 2,
	// 	"third": 3,
	// }

	var my_map map[string]bool = map[string]bool{
		"auth": true,
		"billing": true,
		"searching": false,
	}
	
	my_map["notifications"] = true

	for key, value := range my_map{
		if value == true{
			fmt.Printf("key: %s value: %t\n", key, value)
		}
	}


}