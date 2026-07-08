package piscine

import (
	"fmt"
)

func SortIntegerTable(table []int) {
	for i := 0; i < len(table); i++ {
		for j := i + 1; j < len(table); j++ {
			if table[i] > table[j] {
				// Swap the values in place
				table[i], table[j] = table[j], table[i]
			}
		}
	}
}

func main() {
	s := []int{5, 4, 3, 2, 1, 0}
	SortIntegerTable(s)
	fmt.Println(s)
}
