package piscine

import "github.com/01-edu/z01"

func PrintNbr(f int) {
	if f < 0 {
		z01.PrintRune('-')
		if f == -9223372036854775808 {
			PrintNbr(922337203685477580)
			z01.PrintRune('8')
			return
		}
		f = -f
	}

	if f >= 10 {
		PrintNbr(f / 10)
	}
	z01.PrintRune('0' + rune(f%10))
}
