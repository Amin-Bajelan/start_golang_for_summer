package main 

import (
	// "errors"
	"fmt"
)

// func divide(a, b int) (int, error) {
// 	if b == 0 {
// 		err := errors.New("division by zero is not allowed")
// 		return 0, err
// 	}
// 	return a / b, nil
// }

func check_file (){
	defer fmt.Println("file closed")
	fmt.Println("file opened")
	fmt.Println("file read")
}

func main(){
	// result, err := divide(10, 2)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// } else {
	// 	fmt.Println("Result:", result)
	// }	
	check_file()
}