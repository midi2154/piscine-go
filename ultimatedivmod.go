package piscine

func UltimateDivMod(a *int, b *int) {
	if *b != 0 {
		quotient := *a / *b
		remainder := *a % *b

		*a = quotient
		*b = remainder
	}
}
