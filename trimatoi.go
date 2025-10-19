package piscine

func TrimAtoi(s string) int {
	result := 0
	negative := false
	foundDigit := false

	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			result = result*10 + int(ch-'0')
			foundDigit = true
		} else if ch == '-' && !foundDigit {
			negative = true
		}
	}

	if !foundDigit {
		return 0
	}

	if negative {
		return -result
	}
	return result
}
