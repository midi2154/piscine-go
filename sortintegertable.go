package piscine

func SortIntegerTable(table []int) {
	n := len(table)
	for w := 0; w < n-1; w++ {
		for j := 0; j < n-w-1; j++ {
			if table[j] > table[j+1] {
				table[j], table[j+1] = table[j+1], table[j]
			}
		}
	}
}
