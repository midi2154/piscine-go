package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		printNbrBaseRecursive(uint(-nbr), base)
	} else {
		printNbrBaseRecursive(uint(nbr), base)
	}
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	chars := make(map[rune]bool)
	for _, ch := range base {
		if ch == '+' || ch == '-' {
			return false
		}
		if chars[ch] {
			return false
		}
		chars[ch] = true
	}
	return true
}

func printNbrBaseRecursive(nbr uint, base string) {
	baseLen := uint(len(base))
	if nbr >= baseLen {
		printNbrBaseRecursive(nbr/baseLen, base)
	}
	z01.PrintRune(rune(base[nbr%baseLen]))
}
