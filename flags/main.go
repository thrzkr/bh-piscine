package main

import (
	"os"

	"github.com/01-edu/z01"
)

func atoii(s string) int {
	sliceS := []rune(s)
	var n int
	for i := 0; i < len(sliceS); i++ {
		if sliceS[i] < '0' || sliceS[i] > '9' {
			return -1
		}
		n = n*10 + int(sliceS[i]-'0')
	}
	return n
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}
	isUpper := false
	startIndex := 0
	if args[0] == "--upper" {
		isUpper = true
		startIndex = 1
	}
	if startIndex == len(args) {
		return
	}
	for i := startIndex; i < len(args); i++ {
		val := atoii(args[i])
		if val > 26 || val < 1 {
			z01.PrintRune(' ')
		} else if isUpper {
			z01.PrintRune(rune(val + 64))
		} else {
			z01.PrintRune(rune(val + 96))
		}
	}
	z01.PrintRune('\n')
}
