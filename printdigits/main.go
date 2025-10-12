package main

import "github.com/01-edu/z01"

func main() {
	for m := '0'; m <= '9'; m++ {
		z01.PrintRune(m)
	}
	z01.PrintRune('\n')
}
