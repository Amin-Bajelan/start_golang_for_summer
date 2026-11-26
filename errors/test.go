package main

import (
    "errors"
    "fmt"
)

var errorName = errors.New("name is empty")

func createUsername(name string) (string, error) {
    if name == "" {
        myError := fmt.Errorf("your error is: %w", errorName)
        return "", myError
    }

    return name, nil
}