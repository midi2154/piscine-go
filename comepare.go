package piscine

func Compare(a, b string) int {
	lenA, lenB := len(a), len(b)
	minLen := lenA
	if lenB < minLen {
		minLen = lenB
	}

	for i := 0; i < minLen; i++ {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}

	if lenA == lenB {
		return 0
	} else if lenA < lenB {
		return -1
	}
	return 1
}
