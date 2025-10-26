package piscine

func CollatzCountdown(start int) int {
	if start <= 0 {
		return -1
	}

	steps := 0
	num := start

	for num != 1 {
		if num%2 == 0 {
			num = num / 2
		} else {
			num = 3*num + 1
		}
		steps++
	}

	return steps
}
