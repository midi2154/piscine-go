package piscine

func UltimateDivMod(a *int, b *int) {
	quotient := *a
	remainder := *b

	*a = quotient / remainder
	*b = quotient % remainder
}
