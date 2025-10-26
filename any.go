package piscine

func Any(f func(string) bool, a []string) bool {
	for _, g := range a {
		if f(g) {
			return true
		}
	}
	return false
}
