package modify

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// CustomTitleCase applies title casing to a word (capitalizes the first letter and makes the rest lowercase).
func CustomTitleCase(word string) string {
	if len(word) > 0 {
		// Capitalize the first letter and make the rest lowercase
		return string(unicode.ToUpper(rune(word[0]))) + strings.ToLower(word[1:])
	}
	return word
}

// ApplyCasing applies transformations based on (low, <number>), (up, <number>), and (cap, <number>).
func ApplyCasing(content string) string {
	// Regex to match (low, <number>), (up, <number>), (cap, <number>) or (low), (up), (cap)
	re := regexp.MustCompile(`\((low|up|cap)(?:,\s*(\d+))?\)`)

	// Keep looping until all matches are processed
	for {
		// Find the first match of the casing marker
		loc := re.FindStringIndex(content)
		if loc == nil {
			break // Exit the loop if no more matches are found
		}

		// Extract the marker (e.g., (low), (up), (cap, 3))
		marker := content[loc[0]:loc[1]]

		// Use the regex to capture the type of transformation and the optional number
		match := re.FindStringSubmatch(marker)
		markerType := match[1]
		number := 1 // Default to 1 if no number is provided
		if match[2] != "" {
			var err error
			number, err = strconv.Atoi(match[2])
			if err != nil {
				break // If there's an error parsing the number, stop processing
			}
		}

		// Get the part of the text before the marker
		beforeMarker := content[:loc[0]]
		words := strings.Fields(beforeMarker)

		// Apply the transformation to the specified number of words
		start := len(words) - number
		if start < 0 {
			start = 0 // Ensure we don't go out of bounds
		}

		// Apply the transformation based on the marker type
		for i := start; i < len(words); i++ {
			switch markerType {
			case "low":
				words[i] = strings.ToLower(words[i])
			case "up":
				words[i] = strings.ToUpper(words[i])
			case "cap":
				words[i] = CustomTitleCase(words[i]) // Use custom title case function
			}
		}

		// Rejoin the words before the marker and the rest of the content after the marker
		updatedText := strings.Join(words, " ") + content[loc[1]:]
		content = updatedText
	}

	return content
}
