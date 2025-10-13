package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for s := '0'; s <= '9'; s++ {
		for b := '0'; b <= '9'; b++ {
			for c := '0'; c <= '9'; c++ {
				for d := '0'; d <= '9'; d++ {
					if (s == c && b >= d) || s > c {
						continue
					}
					z01.PrintRune(s)
					z01.PrintRune(b)
					z01.PrintRune(' ')
					z01.PrintRune(c)
					z01.PrintRune(d)

					if s != '9' || b != '8' || c != '9' || d != '9' {
						z01.PrintRune(',')
						z01.PrintRune(' ')
					}
				}
			}
		}
	}
	z01.PrintRune('\n')
}
