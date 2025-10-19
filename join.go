package piscine

func Join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}

	result := strs[0]

	for m := 1; m < len(strs); m++ {
		result += sep + strs[m]
	}

	return result
}
