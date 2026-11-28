package main

import (
	"errors"
	"fmt"
	"sync"
)

var errorName = errors.New("name is empty")

func createUsername(name string, wg *sync.WaitGroup) (string, error) {
    defer wg.Done()
    if name == "" {
        myError := fmt.Errorf("your error is: %w", errorName)
        return "", myError
    }

    return name, nil
}