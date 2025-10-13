package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n > 10 {
		return
	}

	var digits [10]rune
	for i := range digits[:n] {
		digits[i] = '0' + rune(i)
	}

	printComb(digits[:n], n)

	z01.PrintRune('\n')
}

func printComb(digits []rune, n int) {
	printDigits(digits)

	if digits[0] == '9'+1-rune(n) {
		return
	}

	for i := n - 1; i >= 0; i-- {
		if digits[i] < '9'+rune(i+1-n) {
			digits[i]++
			for j := i + 1; j < n; j++ {
				digits[j] = digits[j-1] + 1
			}
			printComb(digits, n)
			break
		}
	}
}

func printDigits(digits []rune) {
	for _, d := range digits {
		z01.PrintRune(d)
	}

	if digits[0] != '9'+1-rune(len(digits)) {
		z01.PrintRune(',')
		z01.PrintRune(' ')
	}
}
