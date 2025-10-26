package piscine

func Compact(ptr *[]string) int {
	count := 0
	newSlice := []string{}

	for _, item := range *ptr {
		if item != "" {
			newSlice = append(newSlice, item)
			count++
		}
	}

	*ptr = newSlice
	return count
}
