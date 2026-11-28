package main

import "fmt"

const user = "Amin"

const (
	user_1 = iota + 1
	user_2
	user_3
	user_4
)

const bytesPerMB = 1 << 20

func main(){
	// var name string 
	// var number int
	// var is_true bool

	// var num_1 int8 = 127
	// var num_2 int16 = 32767


	// fmt.Printf("my name: %s my number: %d my value: %t\n", name, number, is_true)
	// fmt.Println(user)
	// fmt.Println(num_1)
	// fmt.Println(num_2)

	// fmt.Printf("user_1: %d user_2: %d user_3: %d user_4: %d\n", user_1,user_2,user_3,user_4)

	// sum := 5
	// count := 2
	// var avg float64 = float64(sum) / float64(count)
	// fmt.Println(avg)	

	// var a byte = 200
	// fmt.Println(a)
	// a += 100
	// fmt.Println(a)
	totalBytes := 5 * bytesPerMB
	downloadedBytes := 2 * bytesPerMB

	var percent float64
	if totalBytes > 0 {
		percent = (float64(downloadedBytes) / float64(totalBytes)) * 100
	}else{
		percent = (float64(downloadedBytes) / 0.0) * 100
	}
	fmt.Println(percent)
}