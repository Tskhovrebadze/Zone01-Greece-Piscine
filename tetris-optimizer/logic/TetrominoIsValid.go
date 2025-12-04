package logic

func TetrominoIsValid(Tetrominos [][]string) bool {
	for _, Tetromino := range Tetrominos {
		TetrominoConnections := 0
		HashtagsCount := 0
		for indexX, line := range Tetromino {
			for indexHorizontal, char := range line {
				HashtagConnections := 0
				if char != '#' && char != '.' {
					return false
				} else if char == '#' {
					HashtagsCount++
					if indexX > 0 && Tetromino[indexX-1][indexHorizontal] == '#' {
						HashtagConnections++
					}
					if indexX < len(Tetromino)-1 && Tetromino[indexX+1][indexHorizontal] == '#' {
						HashtagConnections++
					}
					if indexHorizontal > 0 && Tetromino[indexX][indexHorizontal-1] == '#' {
						HashtagConnections++
					}
					if indexHorizontal < len(line)-1 && Tetromino[indexX][indexHorizontal+1] == '#' {
						HashtagConnections++
					}
					if HashtagConnections == 0 {
						return false
					} else {
						TetrominoConnections += HashtagConnections
					}
				}
			}
		}
		if TetrominoConnections < 6 || HashtagsCount > 4 {
			return false
		}
	}

	return true
}
