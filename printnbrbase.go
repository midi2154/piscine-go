package piscine

import (
	"github.com/01-edu/z01"
)

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, ch := range base {
		if ch == '+' || ch == '-' || seen[ch] {
			return false
		}
		seen[ch] = true
	}
	return true
}

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr == -9223372036854775808 {
		z01.PrintRune('-')
		PrintNbrBase(9223372036854775807, base)
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		nbr = -nbr
	}

	baseLen := len(base)
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	var result []rune
	for nbr > 0 {
		result = append(result, rune(base[nbr%baseLen]))
		nbr = nbr / baseLen
	}

	for i := len(result) - 1; i >= 0; i-- {
		z01.PrintRune(result[i])
	}
}
