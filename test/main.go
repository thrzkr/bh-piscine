package main

import (
	"github.com/01-edu/z01"
)

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return

	}
	if n < 0 {
		z01.PrintRune('-')
		if n == -9223372036854775808 {
			PrintNbr(-922337203685477580)
			z01.PrintRune('8')
			return
		}
		n = -n
	}
	if n >= 10 {
		PrintNbr(n / 10)
	}
	digit := n % 10
	z01.PrintRune(rune('0' + digit))
}

func main() {
	PrintNbr(-123)
	PrintNbr(0)
	PrintNbr(123)
	z01.PrintRune('\n')
}
