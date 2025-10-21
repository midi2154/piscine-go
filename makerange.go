package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	size := max - min
	result := make([]int, size)

	for m := 0; m < size; m++ {
		result[m] = min + m
	}
	return result
}
