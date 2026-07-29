package main

import(
	"fmt"
	"encoding/json"
)

type User struct{
	Name string
	Age int
	IsStudent bool
}

type Product struct {
    ID       int     `json:"id"`
    Name     string  `json:"name"`
    Price    float64 `json:"price"`
    Secret   string  `json:"-"`
    Discount int     `json:"discount,omitempty"`
}

func main(){
	sample_1 := User{
		Name: "Amin",
		Age: 23,
		IsStudent: true,
	}

	data, err := json.Marshal(sample_1)

	if err != nil{
		fmt.Println(err)
		return
	}
	fmt.Println(data)
	fmt.Println(string(data))

	var sample_2 User
	err = json.Unmarshal(data, &sample_2)

	fmt.Println(sample_2)


	sample_3 := Product{
		ID: 1,
		Name: "Amin",
		Price: 7,
		Secret: "yes",
	}
	new_data, err := json.MarshalIndent(sample_3,"","")
	fmt.Println(string(new_data))
}