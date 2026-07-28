package main

import (
	"fmt"
	"project_3/book"
)

func main() {

	defer fmt.Println("\nProgram Finished")

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("\nRecovered:", r)
		}
	}()

	fmt.Println("Program Started\n")

	books := []book.LibraryItem{
		&book.Book{
			Title:     "Batman",
			Author:    "Katsuhero",
			Price:     7,
			Available: true,
		},
		&book.Book{
			Title:     "Harry Potter",
			Author:    "J.K",
			Price:     10,
			Available: false,
		},
		&book.Book{
			Title:     "Wolf",
			Author:    "Amin",
			Price:     -5,
			Available: true,
		},
	}

	for _, value := range books {

		value.PrintInfo()

		err := value.Borrow()

		if err != nil {
			fmt.Println("Error:", err)
			fmt.Println()
			continue
		}

		fmt.Println("Borrowed Successfully")

		value.PrintInfo()

		fmt.Println()
	}
}