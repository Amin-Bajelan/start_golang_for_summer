package main

import(
	"fmt"
)

type People struct{
	name string
	age int
	email string
}

type Address struct {
    City string
    Country string
}

type Person struct {
    Name string
    Address Address
}

func main(){
	var s1 People
	s1.name = "Amin"
	s1.age = 23
	fmt.Println(s1)

	s2 := People{name: "Erfan", age: 25, email: "erfan@gmail.com"}
	fmt.Println(s2)

	user := struct {
		Name string
		Age int
	}{
		Name: "Ali",
		Age: 20,
	}

	fmt.Println(user)


	person := Person{
		Name: "Ali",
		Address: Address{
			City: "Tehran",
			Country: "Iran",
		},
	}
	fmt.Println(person)
}