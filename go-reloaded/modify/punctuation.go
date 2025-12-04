package modify

import (
	"regexp"
)

// FormatPunctuation fixes the spacing and punctuation.
func FormatPunctuation(content string) string {
	// Step 1: Remove any spaces before punctuation marks or quotes
	reg1 := regexp.MustCompile(`\s+([.,!?:;"'\\])`)
	content = reg1.ReplaceAllString(content, "$1")

	// Step 2: Remove spaces between single quotes and the enclosed text
	reg2 := regexp.MustCompile(`'\s*(.*?)\s*'`)
	content = reg2.ReplaceAllString(content, "'$1'")

	// Step 3: Ensure there is a space after punctuation marks when followed by an alphanumeric character
	reg3 := regexp.MustCompile(`([.,!?:;])([[:alnum:]])`)
	content = reg3.ReplaceAllString(content, "$1 $2")

	// Step 4: Remove spaces between punctuation marks and quotes
	reg4 := regexp.MustCompile(`([.,!?:;])\s*(['"])`)
	content = reg4.ReplaceAllString(content, "$1$2")

	// Step 5: Remove extra spaces between words
	reg5 := regexp.MustCompile(`\s{2,}`)
	content = reg5.ReplaceAllString(content, " ")

	// Step 6: Remove spaces between two different punctuation marks
	reg6 := regexp.MustCompile(`([.,!?:;"'])\s+([.,!?:;"'])`)
	content = reg6.ReplaceAllString(content, "$1$2")

	// Step 7: Remove leading and trailing spaces
	reg7 := regexp.MustCompile(`^\s+|\s+$`)
	content = reg7.ReplaceAllString(content, "")

	// Step 8: Remove any spaces after an opening quote at the beginning of the sentence
	reg8 := regexp.MustCompile(`^(['"]) +`)
	content = reg8.ReplaceAllString(content, "$1")
	
	// Step 9: Ensure a space after colons if followed by a quote or a letter
	reg9 := regexp.MustCompile(`:\s*(['"]|[[:alpha:]])`)
	content = reg9.ReplaceAllString(content, ": $1")

	return content
}
