package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	n = 4
	if n < 0 {
		z01.PrintRune(rune(n))
	}
}
