package main

import (
	"fmt"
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

	input := string(data)
	output := Hex(input)
	output = Bin(output)
	output = up(output)
	output = low(output)
	output = cap(output)
	output = upperN(output)
	output = vowel(output)
	output = punct(output)
	output = quotes(output)

	// 4. Write to output file
	err = os.WriteFile(outputFile, []byte(output), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("MAIN FILE DONE")
}
