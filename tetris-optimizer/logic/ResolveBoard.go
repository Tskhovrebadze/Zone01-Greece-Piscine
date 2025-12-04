package logic

type spaceIndex struct {
	X int
	Y int
}

type tetrominoBoard struct {
	board [][]string
	position   [][]spaceIndex
}

func getNewBoard(board [][]string) [][]string {
	newBoard := [][]string{}

	for _, row := range board {
		newRow := []string{}

		newRow = append(newRow, row...)

		newBoard = append(newBoard, newRow)
	}

	return newBoard
}

func Resolve(tetrominos [][]string, board [][]string) [][]string {
	boardSaves := []tetrominoBoard{}

	for i := 0; i < len(tetrominos); i++ {
		ifIsPlaced := false        // Check if we have placed tetrimo
		ifIsLastPlace := true        // Check if we are on last possible position of tetrimo
		isDuplicate := false // Check if we have duplicate position
		canPlaceTetromino := false // Check if we could put tetrimo
		Positions := [][]spaceIndex{}     // Positions of tetrimo we have tried

		for indexX := 0; indexX < len(board[0]) && !ifIsPlaced; indexX++ {
			for indexY := 0; indexY < len(board) && !ifIsPlaced; indexY++ {
				if CanPutTetromino(tetrominos[i], board, indexX, indexY) && !ifIsPlaced {
					canPlaceTetromino = true
					hasDuplicate := false

					if len(boardSaves) > 0 && len(boardSaves) == i+1 {
						for _, pos := range boardSaves[len(boardSaves)-1].position[len(boardSaves[len(boardSaves)-1].position)-1] {
							if pos.X == indexX && pos.Y == indexY {
								hasDuplicate = true
								isDuplicate = true
							}
						}
					}

					if len(boardSaves) > 0 {
						Positions = boardSaves[len(boardSaves)-1].position
					}

					if hasDuplicate {
						continue
					}

					if !isDuplicate {
						Positions = append(Positions, []spaceIndex{})
					}

					ifIsPlaced = true

					localBoard := getNewBoard(board)
					Positions[len(Positions)-1] = append(Positions[len(Positions)-1], spaceIndex{indexX, indexY})

					if !isDuplicate {
						ifIsLastPlace = false
						boardSaves = append(boardSaves, tetrominoBoard{localBoard, Positions})
					}

					board = PutTetromino(tetrominos[i], board, indexX, indexY, i)
				}
			}
		}

		if !canPlaceTetromino {
			ifIsLastPlace = false
		}

		if !ifIsPlaced {
			i-- // Go back in next cycle to current tetrimo

			// Make new board if we are out of space
			if len(boardSaves) <= 1 {
				i = -1 // Go back in next cycle to the first tetrimo

				boardSize := len(board) + 1
				board = make([][]string, boardSize)
				for i := range board {
					board[i] = make([]string, boardSize)
					for j := range board[i] {
						board[i][j] = "."
					}
				}

				boardSaves = []tetrominoBoard{}
			}

			if len(boardSaves) > 1 {
				i-- // Go back in next cycle to the previous tetrimo

				if ifIsLastPlace {
					{
						boardSaves = boardSaves[:len(boardSaves)-1]
						board = getNewBoard(boardSaves[len(boardSaves)-1].board)
					}
				} else {
					board = getNewBoard(boardSaves[len(boardSaves)-1].board)
				}
			}
		}
	}

	return board
}

func CanPutTetromino(tetromino []string, board [][]string, indexY int, indexX int) bool {
	for tertrominoY, line := range tetromino {
		for tetrominoX, char := range line {
			if char == '#' {
				if indexY+tertrominoY > len(board)-1 || indexX+tetrominoX > len(board)-1 {
					return false
				}
				if board[indexY+tertrominoY][indexX+tetrominoX] != "." {
					return false
				}
			}
		}
	}
	return true
}

func PutTetromino(tetromino []string, board [][]string, indexY int, indexX int, tetrominoIndex int) [][]string {
	for tetrominoY, line := range tetromino {
		for tetrominoX, char := range line {
			if char == '#' {
				startOfAlphabet := 65 + tetrominoIndex
				if startOfAlphabet > 90 {
					board[indexY+tetrominoY][indexX+tetrominoX] = "X"
				} else {
					board[indexY+tetrominoY][indexX+tetrominoX] = string(rune(startOfAlphabet))
				}

			}
		}
	}
	return board
}
