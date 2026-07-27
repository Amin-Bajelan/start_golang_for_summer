package main
 
import (
	"fmt"
)

func main(){
	var num1 [5]int
	var num2 = [4]int{1,2,3,4}
	var num3 = [...]int{1,2,3,4,5,5,6,7,8}
	num4 := [4]int{1,2,3,4}
	num5 := [...]int{12,2,3,45}
	
	fmt.Println(num1)
	fmt.Println(num2)
	fmt.Println(num3)
	fmt.Println(num4)
	fmt.Println(num5)

	new_array := [...]int{1,2,45,6,7,893,3,5,6,78}

	for i:=0;i<len(new_array);i++{
		fmt.Printf("%d ",new_array[i])
	}
	fmt.Println()
	new_matrix := [3][3]int{{1,2,3},{4,5,6},{7,8,9}}
	fmt.Println(new_matrix)

}