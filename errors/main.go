package main

import "fmt"

func main() {

	my_name_1 := "Amin"
	my_name_2 := ""

	username_1, err_1 := createUsername(my_name_1)
	username_2, err_2 := createUsername(my_name_2)

	fmt.Println(username_1, err_1)
	fmt.Println(username_2, err_2)

}