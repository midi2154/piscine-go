package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}

	totalLength := 0
	for m := 0; m < len(args); m++ {
		totalLength += len(args[m])
	}
	totalLength += len(args) - 1

	result := make([]byte, totalLength)

	index := 0
	for m, arg := range args {
		copy(result[index:], arg)
		index += len(arg)

		if m < len(args)-1 {
			result[index] = '\n'
			index++
		}
	}

	return string(result)
}
