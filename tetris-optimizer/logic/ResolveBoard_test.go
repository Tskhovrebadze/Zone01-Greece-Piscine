package logic

import (
	"reflect"
	"testing"
)

func TestGetNewBoard(t *testing.T) {
	original := [][]string{
		{".", ".", "."},
		{".", ".", "."},
		{".", ".", "."},
	}

	copyBoard := getNewBoard(original)

	if !reflect.DeepEqual(original, copyBoard) {
		t.Errorf("getNewBoard failed: expected %v, got %v", original, copyBoard)
	}

	// Check if changing copyBoard does not affect original
	copyBoard[0][0] = "X"
	if original[0][0] != "." {
		t.Errorf("getNewBoard failed: modifying copy affects original")
	}
}

func TestCanPutTetromino(t *testing.T) {
	board := [][]string{
		{".", ".", "."},
		{".", ".", "."},
		{".", ".", "."},
	}

	tetromino := []string{
		"##",
		"##",
	}

	if !CanPutTetromino(tetromino, board, 0, 0) {
		t.Errorf("CanPutTetromino failed: expected to be able to place at (0,0)")
	}

	if CanPutTetromino(tetromino, board, 2, 2) {
		t.Errorf("CanPutTetromino failed: should not be able to place at (2,2)")
	}
}

func TestPutTetromino(t *testing.T) {
	board := [][]string{
		{".", ".", "."},
		{".", ".", "."},
		{".", ".", "."},
	}

	tetromino := []string{
		"##",
		"##",
	}

	expected := [][]string{
		{"A", "A", "."},
		{"A", "A", "."},
		{".", ".", "."},
	}

	result := PutTetromino(tetromino, board, 0, 0, 0)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("PutTetromino failed: expected %v, got %v", expected, result)
	}
}

func TestResolve(t *testing.T) {
	tetrominos := [][]string{
		{
			"##",
			"##",
		},
		{
			"##",
			"##",
		},
	}

	board := [][]string{
		{".", ".", ".", "."},
		{".", ".", ".", "."},
		{".", ".", ".", "."},
		{".", ".", ".", "."},
	}

	result := Resolve(tetrominos, board)

	// Check if both tetrominos were placed (should have only "A" and "B")
	counts := map[string]int{}
	for _, row := range result {
		for _, cell := range row {
			counts[cell]++
		}
	}

	if counts["A"] != 4 || counts["B"] != 4 {
		t.Errorf("Resolve failed: expected 4 'A' and 4 'B', got %v", counts)
	}
}
