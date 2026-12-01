package main

import (
	"errors"
	"fmt"
)

var (
	ErrorValidation = errors.New("Error Validation!")
	ErrorRequired   = errors.New("Error Required!")
)

func getByID(id string) error {
	if id == "" {
		return ErrorValidation
	}
	if id != "putra" {
		return ErrorRequired
	}

	return nil
}

func main() {
	err := getByID("")

	if errors.Is(err, ErrorValidation) {
		fmt.Println("validation error:", err)
	} else if errors.Is(err, ErrorRequired) {
		fmt.Println("required error:", err)
	} else {
		fmt.Println("sukses")
	}
}
