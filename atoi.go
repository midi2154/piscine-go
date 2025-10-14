package piscine

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}

	sign := 1
	startIndex := 0

	if s[0] == '-' {
		sign = -1
		startIndex = 1
	} else if s[0] == '+' {
		startIndex = 1
	}

	result := 0
	for _, char := range s[startIndex:] {
		if char < '0' || char > '9' {
			return 0
		}
		result = result*10 + int(char-'0')
	}

	return result * sign
}
