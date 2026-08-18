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

	// Step 1: Sanitize malformed commands.
	text, err = sanitizeText(text)
	if err != nil {
		fmt.Println("Error sanitizing text:", err)
		return
	}

	// Step 2: Convert hexadecimal/Binary numbers.
	text = convertHex(text)
	text = convertBin(text)

	// Fix punctuation before case commands.
	text = fixPunctuation(text)

	// Apply case commands.
	text, err = convertCase(text)
	if err != nil {
		fmt.Println("Error applying case command:", err)
		return
	}

	// Step 5: Fix punctuation.
	text = fixPunctuation(text)

	// Step 6: Fix apostrophes.
	text = fixApostrophes(text)

	// Step 7: Fix articles.
	text = fixArticles(text)

	err = os.WriteFile(outputFile, []byte(text), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
}
