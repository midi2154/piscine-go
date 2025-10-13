package piscine

func DivMod(r int, b int, div *int, mod *int) {
	if b != 0 {
		*div = r / b
		*mod = r % b
	}
}
