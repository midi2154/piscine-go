package piscine

func Rot14(s string) string {
	result := []rune(s)
	for m, c := range result {
		if c >= 'a' && c <= 'z' {
			result[m] = (c-'a'+14)%26 + 'a'
		} else if c >= 'A' && c <= 'Z' {
			result[m] = (c-'A'+14)%26 + 'A'
		}
	}
	return string(result)
}
