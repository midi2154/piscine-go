package piscine

func IsAlpha(s string) bool {
	for _, mo := range s {
		if !(mo >= 'a' && mo <= 'z') &&
			!(mo >= 'A' && mo <= 'Z') &&
			!(mo >= '0' && mo <= '9') {
			return false
		}
	}
	return true
}
