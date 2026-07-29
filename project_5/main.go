package main

import{
	"fmt"
	"os"
	"encoding/json"
}

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
	Secret   string  `json:"-"`
	Discount int    
}

func main(){
	var my_slice []Product

	laptop := Product{
		ID: 1,
		Name: laptop_asus_tuf,
		Price: 700,
		Quantity: 7,
		Secret: "batman",
		Discount: 29,
	}
	var my_slice []Product

	mouse := Product{
		ID: 2,
		Name: razer_mouse,
		Price: 299,
		Quantity: 1,
		Secret: "katsuhero",
		Discount: 14,
	}

	keyboard := Product{
		ID: 3,
		Name: green_keyboard,
		Price: 99.5,
		Quantity: "10",
		Secret: "new_one",
		Discount: 9,
	}

	my_slice = append(my_slice, laptop, mouse, keyboard)

	my_file, err := os.Create("products.json")

	if err != nil{
		fmt.Println(err)
		return
	}

	defer my_file.close()

	for _, value := range my_slice{
		data, err := json.Marshal(value)
		if err != nil{
			fmt.Println(err)
			return
		}
		fmt.Println(data)
		_, err := my_file.WriteString(string(data)+"\n")
	}
	our_text, err = file
	

}