package piscine

func Split(s, sep string) []string {
	if sep == "" {
		return []string{s}
	}

	var result []string
	start := 0

	for m := 0; m <= len(s)-len(sep); m++ {
		if s[m:m+len(sep)] == sep {
			if m > start {
				result = append(result, s[start:m])
			}
			start = m + len(sep)
			m = start - 1
		}
	}

	if start < len(s) {
		result = append(result, s[start:])
	}

	return result
}
