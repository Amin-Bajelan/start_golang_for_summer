package main

import (
	"fmt"
)

func main() {
	my_array := [...]int{1, 2, 4, 4, 56}
	my_slice := []int{7, 8, 9, 0, 10}
	for i := 0; i < len(my_array); i++ {
		my_slice = append(my_slice, my_array[i])
	}
	fmt.Println(my_slice)
	fmt.Printf("%T\n", my_array)
	fmt.Printf("%T\n\n", my_slice)

	my_array_1 := [3]int{1,2,3}
	my_slice_1 := []int{10,7,9}

	my_slice_1 = append(my_slice_1, my_array_1[:]...)

	my_slice_3 := []int{1,2,3,4,5,6}
	my_slice_4 := []int{7,8,9}
	
	copy(my_slice_4, my_slice_3)
	
	fmt.Println(my_slice_4)
}
