package modify

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func ConvertNumbersAndSum(content string) string {
	// Regex to match hexadecimal numbers with (hex) marker
	hexRegex := regexp.MustCompile(`([0-9A-Fa-f]+)\s?\(hex\)`)
	content = hexRegex.ReplaceAllStringFunc(content, func(match string) string {
		// Extract the hex value
		parts := strings.Split(match, " (hex)")
		hexValue := parts[0]

		// Convert hex to decimal
		decimalValue, err := strconv.ParseInt(hexValue, 16, 64)
		if err != nil {
			return match // Return original if parsing fails
		}

		// Return the decimal value as a string
		return fmt.Sprintf("%d", decimalValue)
	})

	// Regex to match binary numbers with (bin) marker
	binRegex := regexp.MustCompile(`([01]+)\s?\(bin\)`)
	content = binRegex.ReplaceAllStringFunc(content, func(match string) string {
		// Extract the binary value
		parts := strings.Split(match, " (bin)")
		binValue := parts[0]

		// Convert binary to decimal
		decimalValue, err := strconv.ParseInt(binValue, 2, 64)
		if err != nil {
			return match // Return original if parsing fails
		}

		// Return the decimal value as a string
		return fmt.Sprintf("%d", decimalValue)
	})

	return content
}

// func main() {
// 	// Example input
// 	content := "I have to pack 5 outfits. Packed 1a (hex) just to be sure 1101 (bin)."
// 	result := ConvertNumbersAndSum(content)
// 	fmt.Println(result)
// }
