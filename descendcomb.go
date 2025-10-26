package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	for c := '9'; c >= '0'; c-- {
		for m := '9'; m >= '0'; m-- {
			for u := '9'; u >= '0'; u-- {
				for s := '9'; s >= '0'; s-- {
					if (c == u && m == s) || (c < u) || (c == u && m < s) {
						continue
					}
					z01.PrintRune(c)
					z01.PrintRune(m)
					z01.PrintRune(' ')
					z01.PrintRune(u)
					z01.PrintRune(s)
					if b != '0' || m != '1' || u != '0' || s != '0' {
						z01.PrintRune(',')
						z01.PrintRune(' ')
					}
				}
			}
		}
	}
}
