package piscine

func ToLower(s string) string {
	runes := []rune(s)
	for m, char := range runes {
		if char >= 'A' && char <= 'Z' {
			runes[m] = char + 32
		}
	}
	return string(runes)
}
