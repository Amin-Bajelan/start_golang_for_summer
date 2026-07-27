package main

import(
	"fmt"
)

func main(){

	for i:=0;i<=10;i++{
		fmt.Println(i)
	}
	fmt.Println("\n")
	var sum int

	for i:=0; i<=10; i++{
		sum += i
	}
	fmt.Printf("result of summation equal: %d\n\n", sum)

	// for {
	// 	fmt.Println("Hello wWrld")
	// }

	var i int
	for i<=10{
		fmt.Printf("your number is: %d\n", i)
		i++
	}

	for i:=0;i<=10;i++{
		if i%2==0{
			fmt.Printf("this is even number: %d\n",i)
		}else{
			fmt.Printf("this is odd number: %d\n", i)
		}
	}
	for i:=0;i<=10;i+=2{
		fmt.Printf("This is a even number: %d\n", i)
	}

	for i:=1;i<=10;i++{
		for j:=1;j<=10;j++{
			if j<=i{
				fmt.Print(" ")
			}else{
				fmt.Print("*")
			}
		}
		fmt.Print("\n")
	}

	my_slice := []int{9,4,78,9}
	for i,j:=range my_slice{
		fmt.Printf("index: %d and element: %d\n", i,j)
	}
}