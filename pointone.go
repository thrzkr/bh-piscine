package piscine

import "github.com/01-edu/z01"

func main() {
	age := 30
	var page *int = &age

	z01.PrintRune(page)
	z01.PrintRune(*page)

	pCount := new(int)
	*pCount = 10
	z01.PrintRune(*pCount)
}
