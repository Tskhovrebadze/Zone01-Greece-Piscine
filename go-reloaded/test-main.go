package main

import (
	"go-reloaded/modify" // Import the modify package to access its functions
	"testing"
)

// TestProcessText tests the processText function
func TestProcessText(t *testing.T) {
	// Test data
	inputContent := `it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.`
	expectedContent := `It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.`

	// Call the function being tested
	processed := processText(inputContent)

	// Check if the output matches the expected result
	if processed != expectedContent {
		t.Errorf("Expected:\n%s\nBut got:\n%s", expectedContent, processed)
	}
}

// TestConvertNumbersAndSum tests the ConvertNumbersAndSum function
func TestConvertNumbersAndSum(t *testing.T) {
	// Test data
	inputContent := `Simply add 42 (hex) and 10 (bin) and you will see the result is 68.`
	expectedContent := `Simply add 66 and 2 and you will see the result is 68.`

	// Call the function being tested (using modify package)
	processed := modify.ConvertNumbersAndSum(inputContent)

	// Check if the output matches the expected result
	if processed != expectedContent {
		t.Errorf("Expected:\n%s\nBut got:\n%s", expectedContent, processed)
	}
}

// TestConvertAToAn tests the ConvertAToAn function
func TestConvertAToAn(t *testing.T) {
	// Test data
	inputContent := `There is no greater agony than bearing a untold story inside you.`
	expectedContent := `There is no greater agony than bearing an untold story inside you.`

	// Call the function being tested (using modify package)
	processed := modify.ConvertAToAn(inputContent)

	// Check if the output matches the expected result
	if processed != expectedContent {
		t.Errorf("Expected:\n%s\nBut got:\n%s", expectedContent, processed)
	}
}

// TestFormatPunctuation tests the FormatPunctuation function
func TestFormatPunctuation(t *testing.T) {
	// Test data
	inputContent := `Punctuation tests are ... kinda boring ,what do you think ?`
	expectedContent := `Punctuation tests are... kinda boring, what do you think?`

	// Call the function being tested (using modify package)
	processed := modify.FormatPunctuation(inputContent)

	// Check if the output matches the expected result
	if processed != expectedContent {
		t.Errorf("Expected:\n%s\nBut got:\n%s", expectedContent, processed)
	}
}
