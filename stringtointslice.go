package piscine

func StringToIntSlice(str string) []int {
	var mohresult []int
	for _, char := range str {
		mohresult = append(mohresult, int(char))
	}
	return mohresult
}
