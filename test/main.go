package main

import (
	"fmt"
)

// Structs

type Animal struct {
	ID     int
	Name   string
	Age    int
	Weight float64
}

type Dog struct {
	Animal
}

type Cat struct {
	Animal
}

type Bird struct {
	Animal
}

// Interfaces

type AnimalBehavior interface {
	Speak()
	Eat()
	ShowInfo()
	GetID() int
}


// Dog Methods

func (d *Dog) Speak() {
	fmt.Println(d.Name, "says: Woof")
}

func (d *Dog) Eat() {
	d.Weight += 1
	fmt.Println(d.Name, "has been fed.")
}

func (d *Dog) ShowInfo() {
	fmt.Printf("Dog -> ID:%d Name:%s Age:%d Weight:%.2f\n",
		d.ID, d.Name, d.Age, d.Weight)
}

func (d *Dog) GetID() int {
	return d.ID
}

// Cat Methods

func (c *Cat) Speak() {
	fmt.Println(c.Name, "says: Meow")
}

func (c *Cat) Eat() {
	c.Weight += 0.2
	fmt.Println(c.Name, "has been fed.")
}

func (c *Cat) ShowInfo() {
	fmt.Printf("Cat -> ID:%d Name:%s Age:%d Weight:%.2f\n",
		c.ID, c.Name, c.Age, c.Weight)
}

func (c *Cat) GetID() int {
	return c.ID
}

// Bird Methods

func (b *Bird) Speak() {
	fmt.Println(b.Name, "says: Tweet")
}

func (b *Bird) Eat() {
	b.Weight += 0.05
	fmt.Println(b.Name, "has been fed.")
}

func (b *Bird) ShowInfo() {
	fmt.Printf("Bird -> ID:%d Name:%s Age:%d Weight:%.2f\n",
		b.ID, b.Name, b.Age, b.Weight)
}

func (b *Bird) GetID() int {
	return b.ID
}

// Functions

func ShowAnimals(animals []AnimalBehavior) {

	for _, animal := range animals {
		animal.ShowInfo()
	}

}

func FeedAnimal(animals []AnimalBehavior, id int) {

	for _, animal := range animals {

		if animal.GetID() == id {
			animal.Eat()
			return
		}

	}

	fmt.Println("Animal not found.")
}

func SpeakAnimal(animals []AnimalBehavior, id int) {

	for _, animal := range animals {

		if animal.GetID() == id {
			animal.Speak()
			return
		}

	}

	fmt.Println("Animal not found.")
}

// Main

func main() {

	animals := []AnimalBehavior{

		&Dog{
			Animal{
				ID:     1,
				Name:   "Rocky",
				Age:    4,
				Weight: 20,
			},
		},

		&Cat{
			Animal{
				ID:     2,
				Name:   "Milo",
				Age:    2,
				Weight: 5,
			},
		},

		&Bird{
			Animal{
				ID:     3,
				Name:   "Rio",
				Age:    1,
				Weight: 0.5,
			},
		},
	}

	for {

		fmt.Println("\n===== Zoo Menu =====")
		fmt.Println("1. Show Animals")
		fmt.Println("2. Feed Animal")
		fmt.Println("3. Make Animal Speak")
		fmt.Println("4. Exit")

		var choice int
		fmt.Print("Select: ")
		fmt.Scan(&choice)

		switch choice {

		case 1:

			ShowAnimals(animals)

		case 2:

			var id int

			fmt.Print("Animal ID: ")

			fmt.Scan(&id)

			FeedAnimal(animals, id)

		case 3:

			var id int

			fmt.Print("Animal ID: ")

			fmt.Scan(&id)

			SpeakAnimal(animals, id)

		case 4:

			fmt.Println("Good Bye")

			return

		default:

			fmt.Println("Invalid option")

		}

	}

}