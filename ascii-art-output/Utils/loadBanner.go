package utils

import (
	"fmt"
	"os"
)

// Designated path of input file.
const Standard = "../Data/standard.txt"
const Shadow = "../Data/shadow.txt"
const Thinkertoy = "../Data/thinkertoy.txt"

func (m *asciiMap) LoadBanner(banner string) error {
	var err error
	switch banner {
	case "standard":
		m.ref, err = os.Open(Standard)
		if err != nil {
			return fmt.Errorf("could not open file")
		}
	case "shadow":
		m.ref, err = os.Open(Shadow)
		if err != nil {
			return fmt.Errorf("could not open file")
		}
	case "thinkertoy":
		m.ref, err = os.Open(Thinkertoy)
		if err != nil {
			return fmt.Errorf("could not open file")
		}
	default:
		m.ref, err = os.Open(Standard)
		if err != nil {
			return fmt.Errorf("could not open file")
		}
	}
	return nil

}
