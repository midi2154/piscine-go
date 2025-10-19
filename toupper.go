package piscine

func ToUpper(s string) string {
	runes := []rune(s)
	for m, char := range runes {
		if char >= 'a' && char <= 'z' {
			runes[m] = char - 32
		}
	}
	return string(runes)
}
