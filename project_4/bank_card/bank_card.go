package bankcard

import (
	"errors"
	"fmt"
	"math"
)

// our struct
type BankAccount struct{
	Owner string
	Balance float64
}

// our interface
type IAccount interface {
	Deposit(amount float64)
	Withdraw(amount float64) error
	PrintInfo()
	Transfer(from *BankAccount,to *BankAccount, amount float64)
}


func (b *BankAccount)Deposit(amount float64){
	if math.Signbit(amount) {
		panic("invalid amount")
	}else{
		b.Balance += amount
	}
	
}


func (b *BankAccount)Withdraw(amount float64) error{
	if math.Signbit(amount) {
		panic("invalid amount")
	}else if amount > b.Balance{
		return errors.New("sorry but amount you want is more than your balance")
	}else{
		b.Balance -= amount
		return nil
	}
}

func (b *BankAccount)PrintInfo(){
	fmt.Printf("Account owner: %s And your account balance: %g", b.Owner, b.Balance)
}


func (b *BankAccount)Transfer(from *BankAccount, to *BankAccount, amount float64) (error){
	if math.Signbit(amount){
		panic("invalid amount")
	}else if amount > from.Balance{
		return errors.New("sorry your mount is more that your balance")
	}else{
		b.Balance -= amount
		from.Deposit(amount)
		return nil
	}


}