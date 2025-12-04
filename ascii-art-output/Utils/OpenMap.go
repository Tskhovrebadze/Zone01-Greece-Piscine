package utils

import (
	"os"
)

// Core struct, holds all information relative to the operation.
type asciiMap struct {
	ref          *os.File
	input        string
	content      map[rune][]string
	printContent string
	output       string
}
