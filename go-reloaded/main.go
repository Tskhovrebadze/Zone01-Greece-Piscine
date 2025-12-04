package main

import (
	"bufio"
	"fmt"
	"go-reloaded/modify" // Import the modify package
	"os"
)

func main() {
	// Check if the correct number of arguments are passed
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <input-file> <output-file>")
		os.Exit(1)
	}

	// Get input and output file paths from command-line arguments
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Open input file
	inputFileHandle, err := os.Open(inputFile)
	if err != nil {
		fmt.Println("Error opening input file:", err)
		os.Exit(1)
	}
	defer inputFileHandle.Close()

	// Open output file
	outputFileHandle, err := os.Create(outputFile)
	if err != nil {
		fmt.Println("Error creating output file:", err)
		os.Exit(1)
	}
	defer outputFileHandle.Close()

	// Read content from input file line by line
	scanner := bufio.NewScanner(inputFileHandle)
	for scanner.Scan() {
		line := scanner.Text()             // Get each line
		processedLine := processText(line) // Process each line individually

		// Write the processed line with a newline character
		_, err := outputFileHandle.WriteString(processedLine + "\n")
		if err != nil {
			fmt.Println("Error writing to output file:", err)
			os.Exit(1)
		}
	}

	// Check for errors while reading the file
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input file:", err)
		os.Exit(1)
	}

	// Inform the user that processing is complete
	fmt.Println("Good job Anny ❤️ ! File processed successfully:😋 ", outputFile)
}

// Function to process text
func processText(content string) string {
	// Convert numbers and handle arithmetic operations like (hex) and (bin)
	content = modify.ConvertNumbersAndSum(content)

	// Apply casing (e.g., capitalization and "up", "low")
	content = modify.ApplyCasing(content)

	// Fix punctuation formatting
	content = modify.FormatPunctuation(content)

	// Convert "a" to "an" as needed (if applicable)
	content = modify.ConvertAToAn(content)

	return content
}