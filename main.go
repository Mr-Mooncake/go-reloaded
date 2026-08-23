package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading input file:", err)
		return
	}

	text := string(data)

	text, err = sanitizeText(text)
	if err != nil {
		fmt.Println("Error sanitizing text:", err)
		return
	}

	text, err = convertHex(text)
	if err != nil {
		fmt.Println("Error converting hex:", err)
		return
	}

	text, err = convertBin(text)
	if err != nil {
		fmt.Println("Error converting bin:", err)
		return
	}

	text = fixPunctuation(text)

	text, err = convertCase(text)
	if err != nil {
		fmt.Println("Error applying case command:", err)
		return
	}

	text = fixPunctuation(text)
	text = fixApostrophes(text)
	text = fixArticles(text)

	err = os.WriteFile(outputFile, []byte(text), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
}
