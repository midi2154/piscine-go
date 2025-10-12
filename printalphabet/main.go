package main

import (
	"github.com/01-edu/z01"
)

func main() {
	// Loop through the alphabet from 'a' to 'z' and print each character
	for h := 'a'; h <= 'z'; h++ {
		z01.PrintRune(h)
	}
	// Print a newline at the end
	z01.PrintRune('\n')
}
