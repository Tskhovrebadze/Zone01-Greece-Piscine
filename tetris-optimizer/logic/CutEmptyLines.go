package logic


func CutEmptyLines(tetrominos [][]string) [][]string {
	cuttedTetrominos := [][]string{}

	
	for _, tetromino := range tetrominos {
		var newTetromino []string
		for _, line := range tetromino {
			hashTagCountX := 0
			for _, char := range line {
				if char == '#' {
					hashTagCountX++
				}
			}
			if hashTagCountX > 0 {
				newTetromino = append(newTetromino, line)
			}
		}
		cuttedTetrominos = append(cuttedTetrominos, newTetromino)
	}

	// Cut unused lines verticaly
	for i := range cuttedTetrominos {
		for j := len(cuttedTetrominos[i][0]) - 1; j >= 0; j-- {
			hashTagCountY := 0
			for k := range cuttedTetrominos[i] {
				if cuttedTetrominos[i][k][j] == '#' {
					hashTagCountY++
				}
			}
			if hashTagCountY == 0 {
				for l := range cuttedTetrominos[i] {
					cuttedTetrominos[i][l] = removeChar(cuttedTetrominos[i][l], j)
				}
			}
		}
	}

	return cuttedTetrominos
}

func removeChar(input string, index int) string {
	if index < 0 || index >= len(input) {
		return input
	}

	runes := []rune(input)
	runes = append(runes[:index], runes[index+1:]...)
	return string(runes)
}
