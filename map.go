package piscine

func Map(f func(int) bool, a []int) []bool {
	moh := make([]bool, len(a))
	for b, m := range a {
		moh[b] = f(m)
	}
	return moh
}
