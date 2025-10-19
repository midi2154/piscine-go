package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	newWord := true

	for m, ch := range runes {
		if isAlphanumeric(ch) {
			if newWord {
				if ch >= 'a' && ch <= 'z' {
					runes[m] = ch - 32
				}
				newWord = false
			} else {
				if ch >= 'A' && ch <= 'Z' {
					runes[m] = ch + 32
				}
			}
		} else {
			newWord = true
		}
	}

	return string(runes)
}

func isAlphanumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9')
}
