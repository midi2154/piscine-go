package main

import "github.com/01-edu/z01"

func main() {
	for m := 'z'; m >= 'a'; m-- {
		z01.PrintRune(m)
	}
	z01.PrintRune('\n') // Print the newline character
}
