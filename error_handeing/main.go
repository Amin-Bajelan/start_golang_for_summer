package main

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	Balance float64
}

func (b *BankAccount) Withdraw(amount float64) error {

	if amount > b.Balance {
		return errors.New("insufficient balance")
	}

	b.Balance -= amount

	return nil
}

func main() {

	account := BankAccount{
		Balance: 1000,
	}

	err := account.Withdraw(300)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Balance:", account.Balance)
}