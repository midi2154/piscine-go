package piscine

func Abort(a, b, c, d, e int) int {
	values := []int{a, b, c, d, e}
	for m := 0; m < len(values); m++ {
		for j := m + 1; j < len(values); j++ {
			if values[m] > values[j] {
				values[m], values[j] = values[j], values[m]
			}
		}
	}
	return values[2]
}
