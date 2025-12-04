package utils

import (
	"log"
	"os"
)

func (m *asciiMap) ParseInput(flag string) {

	var userInput string
	var userBanner string
	var output string

	if len(os.Args) > 4 {
		log.Fatal("\nUsage: go run . [OPTION] [STRING] [BANNER]\nExample: go run . --output=<fileName.txt> something standard")
	}

	if len(os.Args) < 2 {
		log.Fatal("We cant have less than 2 arguments")
	}

	if len(os.Args) == 2 {
		userInput = os.Args[1]
	}
	if len(os.Args) == 3 {
		userInput = os.Args[1]
		userBanner = os.Args[2]
	}

	if len(os.Args) == 4 {
		output = flag
		userInput = os.Args[2]
		userBanner = os.Args[3]
	}
	m.loadFlag(output)
	m.input = userInput
	m.LoadBanner(userBanner)

}
