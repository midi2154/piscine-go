package piscine

func Swap(a *int, b *int) {
	moh := *a
	*a = *b
	*b = moh
}
