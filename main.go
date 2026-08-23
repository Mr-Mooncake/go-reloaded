package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: go run . <input file> <output file>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("error reading input file:", err)
		os.Exit(1)
	}

	result, err := Process(string(data))
	if err != nil {
		fmt.Println("error processing text:", err)
		os.Exit(1)
	}

	if err := os.WriteFile(os.Args[2], []byte(result), 0644); err != nil {
		fmt.Println("error writing output file:", err)
		os.Exit(1)
	}
}
