package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: go run . <input file> <output file>")
		os.Exit(1)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]

	data, err := os.ReadFile(inputPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Input file %q not found. Creating it with default sample content...\n", inputPath)
			defaultContent := []byte("hello (cap) world (up)")

			if createErr := os.WriteFile(inputPath, defaultContent, 0644); createErr != nil {
				fmt.Printf("error creating input file: %v\n", createErr)
				os.Exit(1)
			}
			data = defaultContent

		} else {
			fmt.Println("error reading input file:", err)
			os.Exit(1)
		}
	}

	result, err := Process(string(data))
	if err != nil {
		fmt.Println("error processing text:", err)
		os.Exit(1)
	}

	outputDir := filepath.Dir(outputPath)
	if outputDir != "." && outputDir != "" {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			fmt.Printf("error creating output directory %q: %v\n", outputDir, err)
			os.Exit(1)
		}
	}

	if err := os.WriteFile(outputPath, []byte(result), 0644); err != nil {
		fmt.Println("error writing output file:", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully processed %q -> %q\n", inputPath, outputPath)
}
