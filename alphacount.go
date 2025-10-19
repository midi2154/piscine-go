package piscine

func AlphaCount(s string) int {
	count := 0
	for _, mo := range s {
		if (mo >= 'a' && mo <= 'z') || (mo >= 'A' && mo <= 'Z') {
			count++
		}
	}
	return count
}
