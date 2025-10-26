package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)

	start := 0
	for m := 0; m <= len(str); m++ {
		if m == len(str) || str[m] == ' ' {
			if m > start {
				item := str[start:m]
				summary[item]++
			}
			start = m + 1
		}
	}

	return summary
}
