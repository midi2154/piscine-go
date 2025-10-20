package piscine

func AtoiBase(s string, base string) int {

	if !isValidBase(base) {
		return 0
	}

	for _, char := range s {
		if !containsChar(base, char) {
			return 0
		}
	}

	baseLen := len(base)
	result := 0
	power := 1

	for i := len(s) - 1; i >= 0; i-- {
		char := rune(s[i])
		digitValue := getDigitValue(base, char)
		result += digitValue * power
		power *= baseLen
	}

	return result
}

func isValidBase(base string) bool {

	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, char := range base {

		if char == '+' || char == '-' {
			return false
		}

		if seen[char] {
			return false
		}
		seen[char] = true
	}
	return true
}

func containsChar(base string, char rune) bool {
	for _, c := range base {
		if c == char {
			return true
		}
	}
	return false
}

func getDigitValue(base string, char rune) int {
	for i, c := range base {
		if c == char {
			return i
		}
	}
	return -1
}
