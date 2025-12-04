package main

import "fmt"

func PrintCombN(n int) {
	if n <= 0 || n > 10 {
		return
	}
	generate(0, n, []int{})
}

func generate(start, n int, current []int) {
	if len(current) == n {
		for _, num := range current {
			fmt.Print(num)
		}
		fmt.Println()
		return
	}

	for i := start; i <= 9; i++ {
		current = append(current, i)
		generate(i+1, n, current)
		current = current[:len(current)-1]
	}
}

func main() {
	PrintCombN(2)
}
