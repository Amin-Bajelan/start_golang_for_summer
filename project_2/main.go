package main

import(
	"fmt"
)

func main(){
	var score int

	fmt.Println("Please enter the score: ")
	fmt.Scan(&score)

	switch{
		case score>=90 && score<=100:
			 fmt.Println("A")
		case score>=80 && score<=89:
			fmt.Println("B")
		case score>=70 && score<=79:
			fmt.Println("C")	
		case score>=60 && score<=69:
			fmt.Println("D")
		case score<60 && score>=0:
			fmt.Println("F")
		case score<0:
			fmt.Println("The score can not be negative.")
		default:
			fmt.Println("This number is invalid.")	
	}

}