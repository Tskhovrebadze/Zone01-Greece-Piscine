package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	var word string

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c == ' ' || c == '\n' || c == '\t' {
			if word != "" {
				result = append(result, word)
				word = ""
			}
		} else {
			word += string(c)
		}
	}

	if word != "" {
		result = append(result, word)
	}
	return result
}
