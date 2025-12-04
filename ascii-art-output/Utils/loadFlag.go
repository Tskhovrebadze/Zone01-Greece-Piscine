package utils

import "fmt"

func (m *asciiMap) loadFlag(output string) error {
	if output == "" {
		return fmt.Errorf("flag must have an argument")
	}
	m.output = output
	return nil
}
