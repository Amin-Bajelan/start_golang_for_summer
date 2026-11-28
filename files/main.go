package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	error1 := errors.New("can't create file")
	error2 := errors.New("can't write on this file")
	error3 := errors.New("can't delete this file")

	file, err := os.Create("./my_txt.txt")
	if err != nil {
		fmt.Errorf("your error is: %w", error1)
		fmt.Println(error1)
		return
	}

	_, err = file.WriteString("Hello from Golang!")
	if err != nil {
		fmt.Println(fmt.Errorf("%w: %w", error2, err))
		file.Close()
		return
	}

	for _, char := range  file.Read(){
		fmt.Printf("%c\n", char)
	}

	err = file.Close()
	if err != nil {
		fmt.Println("can't close file:", err)
		return
	}

	err = os.Remove("./my_txt.txt")
	if err != nil {
		fmt.Println(fmt.Errorf("%w: %w", error3, err))
		return
	}

	fmt.Println("All operations completed successfully!")
}
