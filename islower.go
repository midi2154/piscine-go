package piscine

func IsLower(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, mo := range s {
		if mo < 'a' || mo > 'z' {
			return false
		}
	}
	return true
}
