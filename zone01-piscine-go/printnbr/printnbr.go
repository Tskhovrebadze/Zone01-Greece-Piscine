package piscine

import "github.com/01-edu/z01"

// func PrintNbr(n int) {
// 	if n < 0 {
// 		z01.PrintRune('-')
// 		n = -n
// 	}
// 	printDigit(n)
// }

// func printDigit(n int) {
// 	if n < 10 {
// 		digit := n % 10
// 		z01.PrintRune(rune(digit + '0'))
// 	} else {
// 		printDigit(n / 10)
// 		digit := n % 10
// 		z01.PrintRune(rune(digit + '0'))
// 	}
// }

func printN(n int) {
	i := '0'
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	for j := 1; j <= n%10; j++ {
		i++
	}
	for j := -1; j >= n%10; j-- {
		i++
	}
	if n/10 != 0 {
		printN(n / 10)
	}
	z01.PrintRune(i)
	return
}

func PrintNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
	}
	printN(n)
}
