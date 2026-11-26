package main

import "fmt"

func countSlowRequests(my_array [5]int, ping int)(int, string){
	for i:=0; i < len(my_array); i++{
		if my_array[i] > ping{
			return i, "SLOW"
		}
	}
	return -1, "NOT SLOW"
}

func countSlow(values []int, threshold int) int{
	for i := 0; i < len(values); i++{
		if values[i] > threshold{
			return i
		}
	}
	return -1
}

func main(){
	// my_array := [4]int{200, 201, 400, 500}
	// fmt.Println(my_array[3])
	// my_array[2] = 404
	// fmt.Println(my_array[2])

	// my_array := [5]int{120, 450, 80, 620, 95}
	// index, status := countSlowRequests(my_array, 400)
	// fmt.Printf("Index: %d, Status: %s\n", index, status)

	// var my_slice []int = []int{1,2,3}
	// my_slice = append(my_slice, 4, 5, 6)
	// fmt.Println(my_slice)
	// fmt.Printf("len: %d, capacity: %d", len(my_slice), cap(my_slice))
	
	my_slice := []int{120, 450, 80, 620, 95, 510}
	index := countSlow(my_slice, 200)
	fmt.Printf("Index: %d\n", index)
}

