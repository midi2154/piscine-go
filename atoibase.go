func AtoiBase(s string, base string) int {
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	for i := 0; i < len(s); i++ {
		char := s[i]
		digitValue := -1

		for j := 0; j < baseLen; j++ {
			if base[j] == char {
				digitValue = j
				break
			}
		}

		if digitValue == -1 {
			return 0
		}

		result = result*baseLen + digitValue
	}

	return result
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[byte]bool)
	for i := 0; i < len(base); i++ {
		char := base[i]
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
