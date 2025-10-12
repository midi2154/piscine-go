package main

import "github.com/01-edu/z01"

func main() {
	for m := 'a'; m <= 'z'; m++ {
		z01.PrintRune(m)
	}
	z01.PrintRune('\n')
}
