package main

func SortIntegerTable(table []int) {
	for i := 0; len(table) > i; i++ {
		for j := i + 1; len(table) > j; j++ {
			if table[i] > table[j] {
				table[i], table[j] = table[j], table[i]
			}
		}
	}
}
