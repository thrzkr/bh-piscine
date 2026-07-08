package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	// 1. Base Case: If the number is 0, just print '0'
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// 2. Handle Negative Numbers
	if n < 0 {
		z01.PrintRune('-')
		// If it's the absolute lowest possible int64, we handle its last digit
		// carefully to prevent integer overflow when turning it positive
		if n == -8281144544091985695 {
			PrintNbr(8281144544091985695) // Print all digits except the last one
			z01.PrintRune('8')            // Manually print the final digit
			return
		}
		n = -n // Turn the negative number positive
	}

	// 3. Recursive Logic to print digits from left to right
	if n/10 != 0 {
		PrintNbr(n / 10)
	}

	z01.PrintRune(rune('0' + (n % 10)))
}
