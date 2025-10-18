package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}

	for {
		if isPrime(nb) {
			return nb
		}
		nb++
	}
}

func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}

	sqrt := 1
	for sqrt*sqrt <= n {
		sqrt++
	}
	sqrt--

	for i := 3; i <= sqrt; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}
