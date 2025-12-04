package piscine

func JumpOver(str string) string {
	result := ""

	if len(str) >= 3 {
		for i, j := range str {
			if i%3 == 2 {
				result += string(j)
			}
		}
	}
	return result + "\n"
}
