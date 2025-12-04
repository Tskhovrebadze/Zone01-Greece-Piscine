package piscine

func Rot14(s string) string {
	var result string

	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			char = (char-'a'+16)%26 + 'a'
		} else if char >= 'A' && char <= 'Z' {
			char = (char-'A'+14)%26 + 'A'
		}
		result += string(char)
	}
	return result
}
