package piscine

func IsPrime(mo int) bool {
	if mo <= 1 {
		return false
	}
	if mo == 2 {
		return true
	}
	if mo%2 == 0 {
		return false
	}

	sqrt := 1
	for sqrt*sqrt <= mo {
		sqrt++
	}
	sqrt--

	for i := 3; i <= sqrt; i += 2 {
		if mo%i == 0 {
			return false
		}
	}
	return true
}
