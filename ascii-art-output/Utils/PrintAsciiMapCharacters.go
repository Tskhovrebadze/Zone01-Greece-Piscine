package utils

import (
	"fmt"
	"os"
)

// Prints the formated string stored inside the asciiMap.
func (m *asciiMap) PrintAsciiMapCharacters() error {
	if m.output != "" {
		file, err := os.Create(m.output)
		if err != nil {
			return fmt.Errorf("failed to create output file")
		}
		defer file.Close()

		_, err = file.WriteString(m.printContent)
		if err != nil {
			return fmt.Errorf("failed to write to file")
		}
		return nil
	}
	fmt.Print(m.printContent)
	return nil
}
