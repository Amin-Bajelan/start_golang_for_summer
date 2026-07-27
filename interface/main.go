package main

import (
	"fmt"
)

type Dog struct{
	Animal
}
type Cat struct{
	Animal
}

type Animal struct{
	Id int
	Name string
	Age int
	Weight float64
}

type IAnimals interface{
	say_my_name()
	increase_weight()
	show_information()
}

func (d *Dog)say_my_name(){
	fmt.Println(d.Name)
}
func (c *Cat)say_my_name(){
	fmt.Println(c.Name)
}
func (d *Dog)increase_weight(){
	d.Weight ++
	fmt.Println(d.Weight)
}
func (c *Cat)increase_weight(){
	c.Weight ++
	fmt.Println(c.Weight)
}
func (d *Dog)show_information(){
	fmt.Println(d)
}
func (c *Cat)show_information(){
	fmt.Println(c)
}


func main(){
	my_dog := &Dog{Animal{Id: 1, Name: "my_pipy", Age: 12, Weight: 17}}
	my_cat := &Cat{Animal{Id: 2, Name: "my_pussy", Age: 7, Weight: 5}}

	my_slice := make([]IAnimals,0)
	my_slice = append(my_slice, my_dog)
	my_slice = append(my_slice, my_cat)

	for _,value := range my_slice{
		value.say_my_name()
		value.increase_weight()
		value.show_information()

	}


}