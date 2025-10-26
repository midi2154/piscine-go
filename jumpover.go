package piscine

func JumpOver(str string) string {
	mohresult := ""
	for i, char := range str {
		if (i+1)%3 == 0 {
			mohresult += string(char)
		}
	}
	if len(mohresult) == 0 {
		return "\n"
	}
	return mohresult + "\n"
}
