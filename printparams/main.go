package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	programPath := os.Args[0]
	for _, char := range programPath {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n')
}
