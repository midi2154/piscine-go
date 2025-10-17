package piscine

func RecursiveFactorial(mo int) int {
	if mo < 0 || mo > 20 {
		return 0
	}
	if mo == 0 || mo == 1 {
		return 1
	}
	return mo * RecursiveFactorial(mo-1)
}
