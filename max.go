package piscine

func Max(a []int) int {
	if len(a) == 0 {
		return 0
	}

	max := a[0]
	for _, b := range a {
		if b > max {
			max = b
		}
	}
	return max
}
