package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == -9223372036854775808 {
			PrintNbrBase(-(nbr / len(base)), base)
			z01.PrintRune(rune(base[-(nbr % len(base))]))
			return
		}
		nbr = -nbr
	}

	baseLen := len(base)
	digits := []int{}

	for nbr > 0 {
		remainder := nbr % baseLen
		digits = append([]int{remainder}, digits...)
		nbr = nbr / baseLen
	}

	for _, digit := range digits {
		z01.PrintRune(rune(base[digit]))
	}
}

func isValidBase1(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		if seen[char] {
			return false
		}
		seen[char] = true
	}
	return true
}
