package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}
	var result []int
	for m := min; m < max; m++ {
		result = append(result, m)
	}
	return result
}
