package logic

import (
	"reflect"
	"testing"
)

func TestRemoveChar(t *testing.T) {
	tests := []struct {
		input    string
		index    int
		expected string
	}{
		{"hello", 1, "hllo"},
		{"world", 0, "orld"},
		{"world", 4, "worl"},
		{"test", 10, "test"}, // index out of range
		{"test", -1, "test"}, // negative index
	}

	for _, tt := range tests {
		got := removeChar(tt.input, tt.index)
		if got != tt.expected {
			t.Errorf("removeChar(%q, %d) = %q; want %q", tt.input, tt.index, got, tt.expected)
		}
	}
}

func TestCutEmptyLines(t *testing.T) {
	tests := []struct {
		name       string
		tetrominos [][]string
		want       [][]string
	}{
		{
			name: "Simple tetromino with empty lines and columns",
			tetrominos: [][]string{
				{
					"...",
					".#.",
					".#.",
					"...",
				},
			},
			want: [][]string{
				{
					"#",
					"#",
				},
			},
		},
		{
			name: "Tetromino with no empty lines",
			tetrominos: [][]string{
				{
					"##",
					"##",
				},
			},
			want: [][]string{
				{
					"##",
					"##",
				},
			},
		},
		{
			name: "Tetromino with empty top and side",
			tetrominos: [][]string{
				{
					"...",
					"..#",
					".##",
					"...",
				},
			},
			want: [][]string{
				{
					".#",
					"##",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CutEmptyLines(tt.tetrominos)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CutEmptyLines() = %v, want %v", got, tt.want)
			}
		})
	}
}
