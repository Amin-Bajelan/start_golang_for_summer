package main

import (
	"fmt"
	"os"
)

func main() {

	file, err := os.Create()("notes.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer file.Close()

	_, err = file.WriteString("Program Finished")
	if err != nil {
		fmt.Println(err)
		return
	}

	data, err := os.ReadFile("notes.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(data))
}