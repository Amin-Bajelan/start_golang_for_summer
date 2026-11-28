package main

import (
	"fmt"
	"sync"
)

func main() {

	my_name_1 := "Amin"
	my_name_2 := ""

	var wg sync.WaitGroup

	wg.Add(2)

	username_1, err_1 := createUsername(my_name_1, &wg)
	username_2, err_2 := createUsername(my_name_2, &wg)

	wg.Wait()
	fmt.Println(username_1, err_1)
	fmt.Println(username_2, err_2)

}