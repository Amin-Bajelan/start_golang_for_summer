package main

import "fmt"

func main() {
	var name1 string = "Mohammad Amin Bajelan"
	var name2 = "Katsuhero"
	name3 := "Erfan"
	var (
		name4 = "Mohammad Amin Bajelan"
		age1  = 23
	)
	name5, age2 := "Erfan", 25
	fmt.Print("Hello world\n")

	fmt.Println(name1)
	fmt.Println(name2)
	fmt.Println(name3)
	fmt.Println(name4, age1)
	fmt.Print(name5, age2, "\n\n")

	var num int = 777
	var pi_1 float32 = 3.14159265359
	var pi_2 float64 = 3.14159265359
	var message string = "Hello World Welcome to golang Amin"
	var flag bool = true

	fmt.Println(num)
	fmt.Println(pi_1)
	fmt.Println(pi_2)
	fmt.Println(message)
	fmt.Print(flag, "\n\n")

	my_name := "Mohammad Amin Bajelan"
	my_age := 23
	my_height := 194.7
	my_feel := true

	fmt.Printf("Hi this's %s i'm %d years old and my height %g my feeling is %t ...", my_name, my_age, my_height, my_feel)

	var new_name string
	var new_age int

	fmt.Print("\n\nPlease enter your name & your age: ")
	fmt.Scan(&new_name, &new_age)

	fmt.Printf("\nmy name is: %s and i'm %d", new_name, new_age)

}
