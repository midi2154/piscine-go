package piscine

func AtoiBase(s string, base string) int {
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	charIndex := make(map[rune]int, baseLen)
	for i, ch := range base {
		charIndex[ch] = i
	}

	result := 0
	for _, ch := range s {
		val, ok := charIndex[ch]
		if !ok {
			return 0
		}
		result = result*baseLen + val
	}
	return result
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	chars := make(map[rune]bool)
	for _, ch := range base {
		if ch == '+' || ch == '-' {
			return false
		}
		if chars[ch] {
			return false
		}
		chars[ch] = true
	}
	return true
}
