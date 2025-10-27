package piscine

func ReverseMenuIndex(menu []string) []string {
	length := len(menu)
	reversed := make([]string, length)

	for m := 0; m < length; m++ {
		reversed[m] = menu[length-1-m]
	}

	return reversed
}
