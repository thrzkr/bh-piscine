package main

import (
	"github.com/01-edu/z01"
)

func mainccc() {
	bd := 45
	if bd < 0 {
		if bd == -45 {
			z := "bru"
			for i := range z {
				z01.PrintRune(rune(z[i]))
			}

		}
		z01.PrintRune('h')
	} else if bd > 0 {
		z01.PrintRune('F')
	} else {
		z01.PrintRune('0')
	}
}
