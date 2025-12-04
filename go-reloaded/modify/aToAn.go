package modify

import (
	"regexp"
	"strings"
)

// ConvertAToAn changes instances of "a" to "an" when the following word starts with a vowel or 'h'.
func ConvertAToAn(content string) string {

	// Handle the case where "A" starts the sentence and is followed by a vowel or "h"
	reStart := regexp.MustCompile(`(?i)^\b(a)\s+([aeiouhH]\S*)`)
	content = reStart.ReplaceAllStringFunc(content, func(match string) string {
		// Ensure "A" is replaced with "An" at the beginning of the sentence with capitalization.
		return strings.Replace(match, "A", "An", 1)
	})

	// Regular expression to match "a" followed by a space and a vowel or "h"
	re := regexp.MustCompile(`\b(a)\s+([aeiouhH]\S*)`)

	// Replace "a" with "an" when followed by a vowel or "h"
	content = re.ReplaceAllString(content, "an $2")

	// Return the modified content
	return content
}
