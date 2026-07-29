package main

import (
	"fmt"
	"project_4/bank_card"
)

func main(){

	defer func(){
		if r := recover(); r != nil{
			fmt.Println("recovered: ", r)
		}
	}()

	var my_slice []bankcard.IAccount

	sample_1 := &bankcard.BankAccount{Owner: "Amin", Balance: 7777}
	sample_2 := &bankcard.BankAccount{Owner: "katsuhero", Balance: 10000000000}

	my_slice = append(my_slice, sample_1, sample_2)

	var deposit_amount, withdraw_amount float64
	for _, value := range my_slice{
		fmt.Println("Please enter the amount of deposit: ")
		fmt.Scan(&deposit_amount)
		value.Deposit(deposit_amount)
		fmt.Println("Please enter the amount of withdraw: ")
		fmt.Scan(&withdraw_amount)
		value.Withdraw(withdraw_amount)
		value.PrintInfo()
	}


}