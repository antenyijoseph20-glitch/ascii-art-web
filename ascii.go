package main

import (
	"fmt"
	"os"
	"strings"
)

func GenerateASCII(text string, banner string) (string, error) {
	lines, err := LoadBanner(banner)

	if err != nil {
		fmt.Println("result:", err)

	}
	var result string

	for row := 0; row < 8; row++ {
		for _, ch := range text {
			art := GetCharacterArt(lines, ch)
			result += art[row]
		}
		result += "\n"
	}

	return result, err
}

func LoadBanner(path string) ([]string, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	return lines, nil
}

func GetCharacterArt(lines []string, char rune) []string {
	start := (int(char) - 32) * 9

	var art []string

	for i := 1; i <= 8; i++ {
		art = append(art, lines[start+i])
	}

	return art
}
