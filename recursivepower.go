package piscine

func RecursivePower(mo int, power int) int {
	if power < 0 {
		return 0
	}
	if power == 0 {
		return 1
	}
	return mo * RecursivePower(mo, power-1)
}
