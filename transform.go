package main

import "fmt"

func Transform(text string, banner string) (string, error) {
	val, err := GenerateASCII(text, banner)
	if err != nil {
		return "", fmt.Errorf(err.Error())
	}
	return val, nil
}
