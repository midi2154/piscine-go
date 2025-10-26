package piscine

func Unmatch(m []int) int {
	counts := make(map[int]int)

	for _, num := range m {
		counts[num]++
	}

	for _, num := range m {
		if counts[num]%2 != 0 {
			return num
		}
	}

	return -1
}
