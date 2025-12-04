package main

import (
	utils "ASCII-ART/Utils"
	"flag"
	"log"
)

// Designated path of input file.
const Standard = "../Data/standard.txt"
const Shadow = "../Data/shadow.txt"
const Thinkertoy = "../Data/thinkertoy.txt"

func main() {

	asciiMap := utils.InitializeMap()

	output := flag.String("output", "", "output banner")

	flag.Parse()

	flag := *output

	asciiMap.ParseInput(flag)

	err := asciiMap.ValidatePrintable()
	if err != nil {
		log.Fatal("Contains non-Printable characters")
	}

	// Create the map
	asciiMap.CreateMap()

	// Replace each character provided by the user to the corresponding ascii art representation
	asciiMap.FormatAsciiArt()

	// Print the map
	asciiMap.PrintAsciiMapCharacters()
}
