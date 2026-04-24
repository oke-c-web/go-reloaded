package main

import (
	"fmt"
	"go-reloaded/transform"
	"os"
)

func main() {
	// 1. Validate arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// 2. Read input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
result := transformText(string(data))

	// 4. Write to output file
	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("MAIN FILE DONE")
}
