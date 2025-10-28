package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}

	ascending := true
	descending := true

	for m := 1; m < len(a); m++ {
		result := f(a[m-1], a[m])

		if result > 0 {
			ascending = false
		}
		if result < 0 {
			descending = false
		}

		if !ascending && !descending {
			return false
		}
	}

	return ascending || descending
}
