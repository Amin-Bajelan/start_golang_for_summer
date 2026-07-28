package book

import (
	"errors"
	"fmt"
)

type Book struct {
	Title     string
	Author    string
	Price     float64
	Available bool
}

type LibraryItem interface {
	Borrow() error
	Return()
	PrintInfo()
}

func (b *Book) Borrow() error {

	if b.Price < 0 {
		panic("invalid book price")
	}

	if !b.Available {
		return errors.New("sorry this book is not available")
	}

	b.Available = false

	return nil
}

func (b *Book) Return() {
	b.Available = true
}

func (b *Book) PrintInfo() {
	fmt.Printf(
		"Title: %s | Author: %s | Price: %.2f | Available: %t\n",
		b.Title,
		b.Author,
		b.Price,
		b.Available,
	)
}