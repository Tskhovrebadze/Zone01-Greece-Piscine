package logic

import (
	"testing"
)

func TestTetrominoIsValid(t *testing.T) {
	tests := []struct {
		name       string
		tetrominos [][]string
		want       bool
	}{
		{
			name: "Valid square tetromino",
			tetrominos: [][]string{
				{
					"##",
					"##",
				},
			},
			want: true,
		},
		{
			name: "Valid line tetromino",
			tetrominos: [][]string{
				{
					"####",
				},
			},
			want: true,
		},
		{
			name: "Invalid tetromino with wrong characters",
			tetrominos: [][]string{
				{
					"##",
					"#A",
				},
			},
			want: false,
		},
		{
			name: "Invalid tetromino too many hashtags",
			tetrominos: [][]string{
				{
					"###",
					"##.",
				},
			},
			want: false,
		},
		{
			name: "Invalid tetromino disconnected",
			tetrominos: [][]string{
				{
					"#..",
					"...",
					"..#",
				},
			},
			want: false,
		},
		{
			name: "Valid Z shaped tetromino",
			tetrominos: [][]string{
				{
					"##.",
					".##",
				},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TetrominoIsValid(tt.tetrominos)
			if got != tt.want {
				t.Errorf("TetrominoIsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
