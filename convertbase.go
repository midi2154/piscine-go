package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	if nbr == "" || baseFrom == "" || baseTo == "" {
		return ""
	}

	baseFromLen := len(baseFrom)
	baseToLen := len(baseTo)

	decimalValue := 0
	for m := 0; m < len(nbr); m++ {
		char := nbr[m]
		digitValue := 0
		for n := 0; n < baseFromLen; n++ {
			if baseFrom[n] == char {
				digitValue = n
				break
			}
		}
		decimalValue = decimalValue*baseFromLen + digitValue
	}

	if decimalValue == 0 {
		return string(baseTo[0])
	}

	result := ""
	for decimalValue > 0 {
		remainder := decimalValue % baseToLen
		result = string(baseTo[remainder]) + result
		decimalValue /= baseToLen
	}

	return result
}
