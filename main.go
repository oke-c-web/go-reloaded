package main

import (
	"fmt"
	"os"
)

func main() {
	// 1. Validate arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// 2. Read input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1)
	}

	input := string(data)
	output := Hex(input)
	output = Bin(output)
	output = up(output)
	output = low(output)
	output = cap(output)
	output = upperN(output)

	// 4. Write to output file
	err = os.WriteFile(outputFile, []byte(output), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		os.Exit(1)
	}
}
