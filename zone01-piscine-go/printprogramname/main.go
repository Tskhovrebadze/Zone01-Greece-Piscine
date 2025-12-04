package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	RunePrint(os.Args[0])
}

func RunePrint(s string) {
	runes := []rune(s)
	lastSlash := -1
	for i := len(runes) - 1; i > 0; i-- {
		if runes[i] != '/' && runes[i] != '\\' {
			lastSlash = i
		} else {
			break
		}
	}

	for i := lastSlash; i < len(runes); i++ {
		z01.PrintRune(runes[i])
	}
	z01.PrintRune('\n')
}
